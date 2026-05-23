package services

import (
	"errors"
	"fmt"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ComplianceCheckResult represents the outcome of a compliance check
type ComplianceCheckResult struct {
	Passed         bool                        `json:"passed"`
	Violations     []ComplianceViolationDetail `json:"violations"`
	Warnings       []string                    `json:"warnings"`
	CurrentWeight  float64                     `json:"current_weight"`
	ProposedWeight float64                     `json:"proposed_weight"`
	Limit          float64                     `json:"limit"`
}

// ComplianceViolationDetail provides details about a specific violation
type ComplianceViolationDetail struct {
	AssetClassName string  `json:"asset_class_name"`
	FundTypeName   string  `json:"fund_type_name"`
	Scope          string  `json:"scope"`
	CurrentWeight  float64 `json:"current_weight"`
	LimitPercent   float64 `json:"limit_percent"`
	ExcessPercent  float64 `json:"excess_percent"`
	Description    string  `json:"description"`
}

// PensionComplianceService handles compliance checking for pension funds
type PensionComplianceService struct{}

// NewPensionComplianceService creates a new compliance service instance
func NewPensionComplianceService() *PensionComplianceService {
	return &PensionComplianceService{}
}

// CheckPreTradeCompliance validates a proposed trade against investment limits
func (s *PensionComplianceService) CheckPreTradeCompliance(
	fundID uuid.UUID,
	instrumentID uuid.UUID,
	proposedAmount float64,
) (*ComplianceCheckResult, error) {
	result := &ComplianceCheckResult{
		Passed:     true,
		Violations: []ComplianceViolationDetail{},
		Warnings:   []string{},
	}

	// 1. Get fundamental details
	var fund models.PensionFund
	if err := database.DB.Preload("FundType").First(&fund, fundID).Error; err != nil {
		return nil, errors.New("fund not found")
	}

	var instrument models.PensionInstrument
	if err := database.DB.Preload("AssetClass").Preload("IssuerEntity").First(&instrument, instrumentID).Error; err != nil {
		return nil, errors.New("instrument not found")
	}

	// 2. Fetch all applicable limits for this Fund Type (Tenant Aware)
	var limits []models.PensionInvestmentLimit
	database.DB.Preload("AssetClass").
		Where("(fund_type_id = ? OR fund_type_id IS NULL) AND tenant_id = ?", fund.FundTypeID, fund.TenantID).
		Find(&limits)

	// 3. Pre-calculate Portfolio Totals (Grouped by Asset Class, Issuer, Issue)
	// In a real high-frequency system, this would be cached.
	var holdings []models.PensionPortfolioHolding
	database.DB.Preload("Instrument.IssuerEntity").Where("fund_id = ?", fundID).Find(&holdings)

	// Add proposed trade to a virtual portfolio for checking
	virtualHoldings := append(holdings, models.PensionPortfolioHolding{
		FundID:       fundID,
		InstrumentID: instrumentID,
		Instrument:   instrument,
		MarketValue:  proposedAmount, // Using cost as proxy for market value at purchase
	})

	totalNav := fund.NavBalance + proposedAmount
	if totalNav <= 0 {
		return result, nil // Safety
	}

	// 4. Iterate ALL limits and check
	for _, limit := range limits {
		// Filter relevant holdings for this limit
		var relevantValue float64

		// 4.1 Filter by Asset Class (Top Level Filter)
		if limit.AssetClassID != instrument.AssetClassID {
			// Optimization: If limit is for Equity and we are buying Bond, we can skip ONLY IF limit is purely specific to Equity
			// But GLOBAL limits usually apply to specific asset classes.
			// Let's strictly check: Does this limit apply to the Asset Class of the instrument we are buying?
			// If not, we don't need to check if the purchase violates it...
			// UNLESS existing portfolio already violates it (Pre-trade check usually only validaties impact of NEW trade).
			// Let's assume we check limits relevant to THIS instrument's asset class.
			// However, standard is to check ALL limits to ensure "No New Violation".
			// But sticking to relevant limits for the *trade* is faster.
			if limit.AssetClassID != instrument.AssetClassID {
				continue
			}
		}

		// 4.2 Aggregate Value based on Scope
		for _, h := range virtualHoldings {
			included := false

			// Must match Asset Class of Limit first
			if h.Instrument.AssetClassID != limit.AssetClassID {
				continue
			}

			switch limit.Scope {
			case "GLOBAL_ASSET_CLASS":
				included = true

			case "PER_ISSUER":
				// Check Issuer ID or Name match
				if h.Instrument.IssuerEntityID != nil && instrument.IssuerEntityID != nil {
					if *h.Instrument.IssuerEntityID == *instrument.IssuerEntityID {
						included = true
					}
				} else if h.Instrument.Issuer == instrument.Issuer {
					included = true
				}

			case "PER_ISSUE":
				if h.InstrumentID == instrument.ID {
					included = true
				}

				// TODO: Add SECTOR and RATING checks if models support
			}

			if included {
				relevantValue += h.MarketValue
			}
		}

		// 4.3 Check Limit
		newWeight := (relevantValue / totalNav) * 100

		if newWeight > limit.MaxPercent {
			result.Passed = false
			result.Violations = append(result.Violations, ComplianceViolationDetail{
				AssetClassName: instrument.AssetClass.Name,
				FundTypeName:   fund.FundType.Name,
				Scope:          limit.Scope,
				CurrentWeight:  newWeight - (proposedAmount/totalNav)*100, // Approx
				LimitPercent:   limit.MaxPercent,
				ExcessPercent:  newWeight - limit.MaxPercent,
				Description:    fmt.Sprintf("%s (Limit: %.1f%%)", limit.Description, limit.MaxPercent),
			})
		}
	}

	return result, nil
}

// CalculateTotalVariableIncome sums all holdings in variable income asset classes
func (s *PensionComplianceService) CalculateTotalVariableIncome(fundID uuid.UUID, additionalAmount float64) float64 {
	var total float64
	database.DB.Model(&models.PensionPortfolioHolding{}).
		Where("fund_id = ?", fundID).
		Joins("JOIN pension_instruments ON pension_instruments.id = pension_portfolio_holdings.instrument_id").
		Joins("JOIN pension_asset_classes ON pension_asset_classes.id = pension_instruments.asset_class_id").
		Where("pension_asset_classes.is_variable_income = true").
		Select("COALESCE(SUM(market_value), 0)").
		Scan(&total)

	return total + additionalAmount
}

// RunDailyComplianceScan checks all funds for limit breaches
func (s *PensionComplianceService) RunDailyComplianceScan(tenantID uuid.UUID) ([]models.PensionLimitViolation, error) {
	var violations []models.PensionLimitViolation

	// Get all active funds for this tenant
	var funds []models.PensionFund
	query := database.DB.Preload("FundType")
	if tenantID != uuid.Nil {
		query = query.Where("tenant_id = ?", tenantID)
	}

	if err := query.Find(&funds).Error; err != nil {
		return nil, err
	}

	for _, fund := range funds {
		fundViolations := s.checkFundCompliance(fund)
		violations = append(violations, fundViolations...)
	}

	return violations, nil
}

// checkFundCompliance validates a single fund against all its limits
func (s *PensionComplianceService) checkFundCompliance(fund models.PensionFund) []models.PensionLimitViolation {
	var violations []models.PensionLimitViolation

	if fund.NavBalance <= 0 {
		return violations
	}

	// 1. Get all holdings for the fund
	var holdings []models.PensionPortfolioHolding
	database.DB.Preload("Instrument.IssuerEntity").Where("fund_id = ?", fund.ID).Find(&holdings)

	// 2. Get applicable limits from DB (Zero Hardcoding)
	// Includes limits specific to this fund type AND global limits (where fund_type_id is null)
	var limits []models.PensionInvestmentLimit
	database.DB.Preload("AssetClass").
		Where("(fund_type_id = ? OR fund_type_id IS NULL) AND tenant_id = ?", fund.FundTypeID, fund.TenantID).
		Find(&limits)

	// 3. Process GLOBAL_ASSET_CLASS limits
	for _, limit := range limits {
		if limit.Scope == "GLOBAL_ASSET_CLASS" {
			var assetValue float64
			for _, h := range holdings {
				if h.Instrument.AssetClassID == limit.AssetClassID {
					assetValue += h.MarketValue
				}
			}
			s.recordViolation(&violations, fund, limit, assetValue, nil, nil)
		}
	}

	// 4. Process PER_ISSUER limits
	// Logic: Group by Issuer then check against limit for that Asset Class
	issuerGroups := make(map[uuid.UUID]map[uuid.UUID]float64) // IssuerID -> AssetClassID -> Value

	for _, h := range holdings {
		if h.Instrument.IssuerEntityID != nil {
			iid := *h.Instrument.IssuerEntityID
			if _, exists := issuerGroups[iid]; !exists {
				issuerGroups[iid] = make(map[uuid.UUID]float64)
			}
			issuerGroups[iid][h.Instrument.AssetClassID] += h.MarketValue
		}
	}

	for _, limit := range limits {
		if limit.Scope == "PER_ISSUER" {
			for issuerID, acMap := range issuerGroups {
				val := acMap[limit.AssetClassID]
				if val > 0 {
					s.recordViolation(&violations, fund, limit, val, &issuerID, nil)
				}
			}
		}
	}

	// 5. Process PER_ISSUE limits
	for _, limit := range limits {
		if limit.Scope == "PER_ISSUE" {
			for _, h := range holdings {
				if h.Instrument.AssetClassID == limit.AssetClassID {
					s.recordViolation(&violations, fund, limit, h.MarketValue, nil, &h.InstrumentID)
				}
			}
		}
	}

	return violations
}

func (s *PensionComplianceService) recordViolation(
	violations *[]models.PensionLimitViolation,
	fund models.PensionFund,
	limit models.PensionInvestmentLimit,
	currentValue float64,
	issuerID *uuid.UUID,
	instrumentID *uuid.UUID,
) {
	weight := (currentValue / fund.NavBalance) * 100
	if weight > limit.MaxPercent {
		// Prepare violation record
		violation := models.PensionLimitViolation{
			TenantID:      fund.TenantID,
			FundID:        fund.ID,
			LimitID:       &limit.ID,
			AssetClassID:  &limit.AssetClassID,
			ViolationDate: time.Now(),
			ViolationType: "MARKET_APPRECIATION", // Default, can be refined based on delta
			Status:        "OPEN",
		}

		// Check if an OPEN violation already exists for this specific limit on this fund
		var existing models.PensionLimitViolation
		err := database.DB.Where("fund_id = ? AND limit_id = ? AND status = 'OPEN'", fund.ID, limit.ID).First(&existing).Error

		if err == gorm.ErrRecordNotFound {
			database.DB.Create(&violation)
			*violations = append(*violations, violation)
		} else if err == nil {
			// If it exists, we still append it to results so UI knows it's still failing
			*violations = append(*violations, existing)
		}
	}
}

// GetFundComplianceStatus returns the current compliance status of a fund
func (s *PensionComplianceService) GetFundComplianceStatus(fundID uuid.UUID) (string, int) {
	var openViolations int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id = ? AND status = 'OPEN'", fundID).
		Count(&openViolations)

	if openViolations == 0 {
		return "COMPLIANT", 0
	} else if openViolations <= 2 {
		return "REBALANCING_REQUIRED", int(openViolations)
	}
	return "NON_COMPLIANT", int(openViolations)
}

// UserAuthCheckResult represents the result of a user authorization limit check
type UserAuthCheckResult struct {
	Passed           bool       `json:"passed"`
	ExceededLimitID  *uuid.UUID `json:"exceeded_limit_id,omitempty"`
	LimitType        string     `json:"limit_type,omitempty"`
	MaxAllowed       float64    `json:"max_allowed"`
	RequestedAmount  float64    `json:"requested_amount"`
	RequiresApproval bool       `json:"requires_approval"`
	Message          string     `json:"message"`
}

// CheckUserAuthorizationLimit validates a proposed trade against user-specific limits
func (s *PensionComplianceService) CheckUserAuthorizationLimit(
	tenantID uuid.UUID,
	userID uuid.UUID,
	fundID *uuid.UUID,
	assetClassID *uuid.UUID,
	proposedAmount float64,
) (*UserAuthCheckResult, error) {
	result := &UserAuthCheckResult{
		Passed:          true,
		RequestedAmount: proposedAmount,
	}

	db := database.DB

	// 1. Get all active limits for this user
	var limits []models.PensionUserAuthorizationLimit
	query := db.Preload("LimitType").
		Where("tenant_id = ? AND user_id = ? AND is_active = ?", tenantID, userID, true).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to >= ?", time.Now())

	if err := query.Find(&limits).Error; err != nil {
		return nil, err
	}

	if len(limits) == 0 {
		// No limits defined = everything allowed
		return result, nil
	}

	// 2. Check each applicable limit
	for _, limit := range limits {
		// Filter by fund/asset class if specified in limit
		if limit.FundID != nil && fundID != nil && *limit.FundID != *fundID {
			continue
		}
		if limit.AssetClassID != nil && assetClassID != nil && *limit.AssetClassID != *assetClassID {
			continue
		}

		// Check based on limit type
		switch limit.LimitType.Code {
		case models.PensionLimitSingleTrade:
			if proposedAmount > limit.MaxAmount {
				result.Passed = false
				result.ExceededLimitID = &limit.ID
				result.LimitType = models.PensionLimitSingleTrade
				result.MaxAllowed = limit.MaxAmount
				result.RequiresApproval = limit.RequiresApproval
				result.Message = fmt.Sprintf("Single trade exceeds limit of %.2f", limit.MaxAmount)
				return result, nil
			}

		case models.PensionLimitDailyTotal:
			// Calculate today's total trades for this user
			var dailyTotal float64
			today := time.Now().Truncate(24 * time.Hour)
			db.Model(&models.PensionTradeInstruction{}).
				Where("tenant_id = ? AND authorized_by = ? AND created_at >= ?", tenantID, userID, today).
				Select("COALESCE(SUM(amount), 0)").
				Joins("JOIN pension_instruction_lines ON pension_instruction_lines.instruction_id = pension_trade_instructions.id").
				Scan(&dailyTotal)

			if dailyTotal+proposedAmount > limit.MaxAmount {
				result.Passed = false
				result.ExceededLimitID = &limit.ID
				result.LimitType = models.PensionLimitDailyTotal
				result.MaxAllowed = limit.MaxAmount
				result.RequiresApproval = limit.RequiresApproval
				result.Message = fmt.Sprintf("Daily total (%.2f + %.2f) exceeds limit of %.2f", dailyTotal, proposedAmount, limit.MaxAmount)
				return result, nil
			}

		case models.PensionLimitMonthlyTotal:
			// Calculate this month's total trades for this user
			var monthlyTotal float64
			now := time.Now()
			monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			db.Model(&models.PensionTradeInstruction{}).
				Where("tenant_id = ? AND authorized_by = ? AND created_at >= ?", tenantID, userID, monthStart).
				Select("COALESCE(SUM(amount), 0)").
				Joins("JOIN pension_instruction_lines ON pension_instruction_lines.instruction_id = pension_trade_instructions.id").
				Scan(&monthlyTotal)

			if monthlyTotal+proposedAmount > limit.MaxAmount {
				result.Passed = false
				result.ExceededLimitID = &limit.ID
				result.LimitType = models.PensionLimitMonthlyTotal
				result.MaxAllowed = limit.MaxAmount
				result.RequiresApproval = limit.RequiresApproval
				result.Message = fmt.Sprintf("Monthly total (%.2f + %.2f) exceeds limit of %.2f", monthlyTotal, proposedAmount, limit.MaxAmount)
				return result, nil
			}
		}
	}

	return result, nil
}
