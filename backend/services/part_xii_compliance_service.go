package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PartXIIComplianceService validates investments against PRA 2014 Part XII
type PartXIIComplianceService struct {
	regConfig      *RegConfigService
	opaIntegration *PensionOPAIntegration
}

// NewPartXIIComplianceService creates a new instance
func NewPartXIIComplianceService() *PartXIIComplianceService {
	return &PartXIIComplianceService{
		regConfig:      GetRegConfigService(),
		opaIntegration: NewPensionOPAIntegration(),
	}
}

// InvestmentCheckInput represents input for compliance check
type InvestmentCheckInput struct {
	CheckType string `json:"check_type"`

	// Section 85: Objectives
	IsRated        bool    `json:"is_rated,omitempty"`
	IssuerType     string  `json:"issuer_type,omitempty"`
	ExpectedReturn float64 `json:"expected_return,omitempty"`

	// Section 86: Categories
	Category           string `json:"category,omitempty"`
	IsListed           bool   `json:"is_listed,omitempty"`
	ExchangeRegistered bool   `json:"exchange_registered,omitempty"`
	RequiresListing    bool   `json:"requires_listing,omitempty"`

	// Section 87: Offshore
	FundType          string  `json:"fund_type,omitempty"`
	OffshorePct       float64 `json:"offshore_pct,omitempty"`
	CBNForexCompliant bool    `json:"cbn_forex_compliant,omitempty"`

	// Section 88: Related Party
	IsPFAShare         bool `json:"is_pfa_share,omitempty"`
	IsPFCShare         bool `json:"is_pfc_share,omitempty"`
	IsShareholderShare bool `json:"is_shareholder_share,omitempty"`

	// Section 89: Sale Restrictions
	BuyerType   string `json:"buyer_type,omitempty"`
	IsArmLength bool   `json:"is_arm_length,omitempty"`

	// Section 89(2): Mortgage
	Purpose        string  `json:"purpose,omitempty"`
	EquityPct      float64 `json:"equity_pct,omitempty"`
	PenComApproved bool    `json:"pencom_approved,omitempty"`

	// Section 90: Rating
	Rating     string `json:"rating,omitempty"`
	AssetClass string `json:"asset_class,omitempty"`

	// Section 90: Due Diligence
	ResearchCompleted  bool `json:"research_completed,omitempty"`
	RiskAssessmentDone bool `json:"risk_assessment_done,omitempty"`
	SECRatingUtilized  bool `json:"sec_rating_utilized,omitempty"`
}

// CheckResult represents the result of a compliance check
type CheckResult struct {
	IsCompliant bool     `json:"is_compliant"`
	CheckType   string   `json:"check_type"`
	SectionRef  string   `json:"section_ref"`
	Violations  []string `json:"violations,omitempty"`
}

// ValidateInvestment runs all relevant checks for an investment
func (s *PartXIIComplianceService) ValidateInvestment(ctx context.Context, tenantID, fundID uuid.UUID, instrument *models.PensionInstrument, trade *models.PensionTradeInstruction) (*models.PensionInvestmentCheck, error) {
	db := database.GetDB()

	var allViolations []string
	isCompliant := true

	// Get fund type for limit checks
	var fund models.PensionFund
	if err := db.Preload("FundType").Where("id = ?", fundID).First(&fund).Error; err != nil {
		return nil, fmt.Errorf("fund not found: %w", err)
	}
	fundTypeCode := fund.FundType.Code

	// 1. Check investment category (Section 86)
	categoryCheck := s.checkInvestmentCategory(instrument)
	if !categoryCheck.IsCompliant {
		isCompliant = false
		allViolations = append(allViolations, categoryCheck.Violations...)
	}

	// 2. Check related party restrictions (Section 88)
	relatedPartyCheck, err := s.checkRelatedParty(tenantID, instrument)
	if err == nil && !relatedPartyCheck.IsCompliant {
		isCompliant = false
		allViolations = append(allViolations, relatedPartyCheck.Violations...)
	}

	// 3. Check offshore limits if foreign investment (Section 87)
	if instrument.Currency != "NGN" {
		offshoreCheck := s.checkOffshoreInvestment(tenantID, fundTypeCode, instrument)
		if !offshoreCheck.IsCompliant {
			isCompliant = false
			allViolations = append(allViolations, offshoreCheck.Violations...)
		}
	}

	// 4. Check rating requirements (Section 90)
	ratingCheck := s.checkRatingRequirements(instrument)
	if !ratingCheck.IsCompliant {
		isCompliant = false
		allViolations = append(allViolations, ratingCheck.Violations...)
	}

	// 5. Check Regulation 2025 Limits (Instruments & Portfolio Limits)
	portfolioStats, err := s.getPortfolioStats(fundID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio stats: %w", err)
	}

	txWeight := 0.0
	if trade != nil && fund.NavBalance > 0 {
		for _, line := range trade.Lines {
			if line.InstrumentID == instrument.ID {
				// Use Amount if set (Market Value), otherwise Quantity * PriceLimit
				val := line.Amount
				if val == 0 {
					val = line.Quantity * line.PriceLimit
				}
				txWeight = (val / fund.NavBalance) * 100
				break
			}
		}
	}

	reg2025Check, err := s.opaIntegration.ValidateReg2025Compliance(ctx, tenantID, fundTypeCode, instrument, portfolioStats, txWeight)
	if err != nil {
		return nil, fmt.Errorf("opa validation failed: %w", err)
	}

	if !reg2025Check.IsCompliant {
		isCompliant = false
		for _, d := range reg2025Check.Decisions {
			if !d.Allowed {
				for _, v := range d.Violations {
					allViolations = append(allViolations, fmt.Sprintf("[Reg 2025] %s: %s", v.RuleCode, v.Message))
				}
			}
		}
	}

	// Create compliance check record
	violationsJSON, _ := json.Marshal(allViolations)
	check := &models.PensionInvestmentCheck{
		ID:               uuid.New(),
		TenantID:         tenantID,
		FundID:           fundID,
		CheckType:        "FULL_INVESTMENT_VALIDATION",
		PolicyFile:       "pra_part_xii.rego",
		SectionRef:       "Sections 85-91",
		InstrumentID:     &instrument.ID,
		InstrumentSymbol: instrument.Symbol,
		Category:         instrument.PrimaryAssetClassType,
		MarketValue:      0, // Filled by trade if available
		IsCompliant:      isCompliant,
		Violations:       string(violationsJSON),
		CheckedAt:        time.Now(),
		CheckedBy:        "SYSTEM",
	}

	if trade != nil {
		check.TradeID = &trade.ID
		// MarketValue is calculated separately from instruction lines
	}

	if err := db.Create(check).Error; err != nil {
		return nil, fmt.Errorf("failed to save check: %w", err)
	}

	return check, nil
}

// checkInvestmentCategory validates Section 86
func (s *PartXIIComplianceService) checkInvestmentCategory(instrument *models.PensionInstrument) CheckResult {
	permissibleCategories := map[string]bool{
		"FGN_SECURITIES": true, "CBN_SECURITIES": true, "STATE_SECURITIES": true,
		"LOCAL_GOVT_SECURITIES": true, "CORPORATE_BONDS": true, "DEBENTURES": true,
		"PREFERENCE_SHARES": true, "ORDINARY_SHARES": true, "BANK_DEPOSITS": true,
		"BANK_SECURITIES": true, "CLOSED_END_FUNDS": true, "HYBRID_FUNDS": true,
		"OPEN_END_FUNDS": true, "SPECIALIST_FUNDS": true, "REAL_ESTATE": true,
		"INFRASTRUCTURE": true, "PRIVATE_EQUITY": true, "ETF": true,
		"SUKUK": true, "REIT": true, "DEBT": true, "EQUITY": true,
	}

	result := CheckResult{
		CheckType:  "investment_category",
		SectionRef: "Section 86",
	}

	if permissibleCategories[instrument.PrimaryAssetClassType] {
		result.IsCompliant = true
	} else {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Category '%s' not in permissible list (Section 86)", instrument.PrimaryAssetClassType))
	}

	return result
}

// checkRelatedParty validates Section 88-89
func (s *PartXIIComplianceService) checkRelatedParty(tenantID uuid.UUID, instrument *models.PensionInstrument) (CheckResult, error) {
	db := database.GetDB()

	result := CheckResult{
		CheckType:   "related_party",
		SectionRef:  "Sections 88-89",
		IsCompliant: true,
	}

	// Check if instrument issuer is in restricted parties list
	var restricted models.PensionRestrictedParty
	err := db.Where("tenant_id = ? AND entity_name = ? AND is_active = ?",
		tenantID, instrument.Name, true).First(&restricted).Error

	if err == nil {
		// Found in restricted list
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Issuer '%s' is a restricted party (%s) - %s",
				instrument.Name, restricted.PartyType, restricted.SectionRef))
	}

	return result, nil
}

// checkOffshoreInvestment validates Section 87
func (s *PartXIIComplianceService) checkOffshoreInvestment(tenantID uuid.UUID, fundType string, instrument *models.PensionInstrument) CheckResult {
	result := CheckResult{
		CheckType:   "offshore_investment",
		SectionRef:  "Section 87",
		IsCompliant: true,
	}

	// Get configurable limit from database
	maxPct := s.regConfig.GetOffshoreLimitForFund(tenantID, fundType)

	if maxPct == 0 && instrument.Currency != "NGN" {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Fund %s does not allow offshore investments", fundType))
	}

	return result
}

// checkRatingRequirements validates Section 90
func (s *PartXIIComplianceService) checkRatingRequirements(instrument *models.PensionInstrument) CheckResult {
	minRatings := map[string]int{
		"CORPORATE_BONDS":  10, // BBB-
		"BANK_DEPOSITS":    7,  // A-
		"COMMERCIAL_PAPER": 5,  // A1 equivalent
		"INFRASTRUCTURE":   9,  // BBB
	}

	ratingOrder := map[string]int{
		"AAA": 1, "AA+": 2, "AA": 3, "AA-": 4,
		"A+": 5, "A": 6, "A-": 7,
		"BBB+": 8, "BBB": 9, "BBB-": 10,
		"BB+": 11, "BB": 12, "BB-": 13,
		"B+": 14, "B": 15, "B-": 16,
	}

	result := CheckResult{
		CheckType:   "risk_rating",
		SectionRef:  "Section 90",
		IsCompliant: true,
	}

	minRequired, requiresRating := minRatings[instrument.PrimaryAssetClassType]
	if !requiresRating {
		return result // No rating required for this asset class
	}

	// Get latest rating
	if len(instrument.Ratings) == 0 {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("%s requires a credit rating", instrument.PrimaryAssetClassType))
		return result
	}

	currentRating := instrument.Ratings[0].RatingGrade
	currentOrder, exists := ratingOrder[currentRating]
	if !exists {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Unknown rating grade: %s", currentRating))
		return result
	}

	if currentOrder > minRequired {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Rating %s below minimum for %s", currentRating, instrument.PrimaryAssetClassType))
	}

	return result
}

// CheckMortgageEquityEligibility validates Section 89(2) withdrawal
func (s *PartXIIComplianceService) CheckMortgageEquityEligibility(tenantID, contributorID uuid.UUID, rsaBalance, requestedAmount float64) CheckResult {
	result := CheckResult{
		CheckType:   "mortgage_equity",
		SectionRef:  "Section 89(2)",
		IsCompliant: true,
	}

	// Get configurable limit from database
	maxEquityPct := s.regConfig.GetConfigFloat(tenantID, models.ConfigMortgageEquityMaxPct)

	equityPct := (requestedAmount / rsaBalance) * 100

	if equityPct > maxEquityPct {
		result.IsCompliant = false
		result.Violations = append(result.Violations,
			fmt.Sprintf("Requested equity %.2f%% exceeds %.0f%% of RSA limit", equityPct, maxEquityPct))
	}

	return result
}

// AssessPenalty calculates Section 91 penalty for non-compliance
func (s *PartXIIComplianceService) AssessPenalty(ctx context.Context, tenantID, pfaID uuid.UUID, violation *models.PensionInvestmentCheck, profitOrLoss float64) (*models.PensionInvestmentPenalty, error) {
	db := database.GetDB()

	// Calculate days in violation
	daysInViolation := int(time.Since(violation.CheckedAt).Hours() / 24)
	if daysInViolation < 1 {
		daysInViolation = 1
	}

	// Get configurable penalty from database
	dailyPenalty := s.regConfig.GetConfigFloat(tenantID, models.ConfigDailyPenaltyAmount)
	totalPenalty := float64(daysInViolation) * dailyPenalty

	penalty := &models.PensionInvestmentPenalty{
		ID:               uuid.New(),
		TenantID:         tenantID,
		PFAID:            pfaID,
		ViolationType:    "NON_COMPLIANCE",
		ViolationDate:    violation.CheckedAt,
		DetectedDate:     time.Now(),
		SectionRef:       "Section 91",
		ViolationDetails: violation.Violations,
		InstrumentID:     violation.InstrumentID,
		InstrumentSymbol: violation.InstrumentSymbol,
		InvestmentAmount: violation.MarketValue,
		DaysInViolation:  daysInViolation,
		DailyPenalty:     dailyPenalty,
		TotalPenalty:     totalPenalty,
		Status:           "PENDING",
	}

	// Add profit forfeiture or loss recovery
	if profitOrLoss > 0 {
		penalty.InvestmentProfit = profitOrLoss
		penalty.ProfitForfeited = false // Needs to be set to true after forfeiture
	} else if profitOrLoss < 0 {
		penalty.InvestmentLoss = -profitOrLoss
		penalty.LossRecovered = false
		penalty.RecoveryAmount = -profitOrLoss
	}

	if err := db.Create(penalty).Error; err != nil {
		return nil, fmt.Errorf("failed to create penalty: %w", err)
	}

	return penalty, nil
}

// RecordDueDiligence records Section 90(2) compliance
func (s *PartXIIComplianceService) RecordDueDiligence(dd *models.PensionDueDiligence) error {
	db := database.GetDB()

	// Check if all requirements are met
	dd.IsApproved = dd.ResearchCompleted && dd.RiskAssessmentDone && dd.SECRatingUtilized
	if dd.IsApproved {
		now := time.Now()
		dd.ApprovalDate = &now
	}

	return db.Save(dd).Error
}

// getPortfolioStats calculates portfolio composition for OPA limits
func (s *PartXIIComplianceService) getPortfolioStats(fundID uuid.UUID) (map[string]interface{}, error) {
	db := database.GetDB()
	var holdings []models.PensionPortfolioHolding
	if err := db.Preload("Instrument").Where("fund_id = ?", fundID).Find(&holdings).Error; err != nil {
		return nil, err
	}

	totalNAV := 0.0
	for _, h := range holdings {
		totalNAV += h.MarketValue
	}

	assetClassMap := make(map[string]float64)
	var holdingsList []map[string]interface{}

	if totalNAV > 0 {
		for _, h := range holdings {
			ac := h.Instrument.PrimaryAssetClassType
			assetClassMap[ac] += h.MarketValue

			holdingsList = append(holdingsList, map[string]interface{}{
				"asset_class":      ac,
				"weight_percent":   (h.MarketValue / totalNAV) * 100,
				"issue_percentage": 0, // Placeholder, requires Issue Size
			})
		}
	}

	weights := make(map[string]float64)
	for k, v := range assetClassMap {
		if totalNAV > 0 {
			weights[k] = (v / totalNAV) * 100
		}
	}

	return map[string]interface{}{
		"asset_class_weights": weights,
		"holdings":            holdingsList,
	}, nil
}
