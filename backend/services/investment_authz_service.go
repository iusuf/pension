package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/casbin/casbin/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InvestmentAuthzService handles ABAC enforcement for investment operations
type InvestmentAuthzService struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

// NewInvestmentAuthzService creates a new authorization service
func NewInvestmentAuthzService(enforcer *casbin.Enforcer) *InvestmentAuthzService {
	return &InvestmentAuthzService{
		db:       database.DB,
		enforcer: enforcer,
	}
}

// ==========================================
// REQUEST/RESPONSE TYPES
// ==========================================

// AuthzRequest contains all context for an authorization check
type AuthzRequest struct {
	UserID         uuid.UUID  `json:"user_id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	Resource       string     `json:"resource"` // e.g., "investment:create", "investment:rate"
	Action         string     `json:"action"`   // e.g., "create", "update", "delete"
	Amount         float64    `json:"amount"`
	InstrumentType string     `json:"instrument_type"`
	FundType       string     `json:"fund_type"`
	FundID         *uuid.UUID `json:"fund_id,omitempty"`
	RateID         *uuid.UUID `json:"rate_id,omitempty"`
	InvestmentID   *uuid.UUID `json:"investment_id,omitempty"`

	// Asset-level context (for asset restrictions/concentration)
	IssuerID       *uuid.UUID `json:"issuer_id,omitempty"`
	IssuerName     string     `json:"issuer_name,omitempty"`
	IssuerCode     string     `json:"issuer_code,omitempty"`
	SectorCode     string     `json:"sector_code,omitempty"`
	AssetClassCode string     `json:"asset_class_code,omitempty"`

	RequestTime time.Time `json:"request_time"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
}

// AuthzResult contains the authorization decision
type AuthzResult struct {
	Allowed          bool             `json:"allowed"`
	RequiresApproval bool             `json:"requires_approval"`
	ApprovalLevel    int              `json:"approval_level,omitempty"`
	ApprovalRole     string           `json:"approval_role,omitempty"`
	Reason           string           `json:"reason,omitempty"`
	RulesEvaluated   []RuleEvaluation `json:"rules_evaluated,omitempty"`
	EvaluationTimeMs int              `json:"evaluation_time_ms"`
}

// RuleEvaluation tracks which rules were checked
type RuleEvaluation struct {
	RuleID   string `json:"rule_id"`
	RuleType string `json:"rule_type"` // TIMING, PERMISSION, USER_LIMIT, APPROVAL_THRESHOLD
	Passed   bool   `json:"passed"`
	Reason   string `json:"reason,omitempty"`
}

// ==========================================
// MAIN AUTHORIZATION CHECK
// ==========================================

// CheckPermission performs comprehensive authorization check
func (s *InvestmentAuthzService) CheckPermission(req AuthzRequest) (*AuthzResult, error) {
	startTime := time.Now()
	result := &AuthzResult{
		Allowed:        true,
		RulesEvaluated: []RuleEvaluation{},
	}

	// 1. Check basic Casbin RBAC (if enforcer available)
	if s.enforcer != nil {
		allowed, err := s.enforcer.Enforce(req.UserID.String(), req.TenantID.String(), req.Resource, req.Action)
		if err != nil {
			result.RulesEvaluated = append(result.RulesEvaluated, RuleEvaluation{
				RuleType: "CASBIN", Passed: false, Reason: err.Error(),
			})
		} else if !allowed {
			result.Allowed = false
			result.Reason = "Access denied by base policy"
			result.RulesEvaluated = append(result.RulesEvaluated, RuleEvaluation{
				RuleType: "CASBIN", Passed: false, Reason: "Role not authorized",
			})
			s.logAccess(req, result, time.Since(startTime))
			return result, nil
		} else {
			result.RulesEvaluated = append(result.RulesEvaluated, RuleEvaluation{
				RuleType: "CASBIN", Passed: true,
			})
		}
	}

	// 2. Check timing rules
	timingResult := s.checkTimingRules(req)
	result.RulesEvaluated = append(result.RulesEvaluated, timingResult)
	if !timingResult.Passed {
		result.Allowed = false
		result.Reason = timingResult.Reason
		s.logAccess(req, result, time.Since(startTime))
		return result, nil
	}

	// 3. Check user-specific limits
	userLimitResult := s.checkUserLimits(req)
	result.RulesEvaluated = append(result.RulesEvaluated, userLimitResult)
	if !userLimitResult.Passed {
		result.Allowed = false
		result.Reason = userLimitResult.Reason
		s.logAccess(req, result, time.Since(startTime))
		return result, nil
	}

	// 4. Check role-based permissions (ABAC)
	permResult := s.checkPermissions(req)
	result.RulesEvaluated = append(result.RulesEvaluated, permResult)
	if !permResult.Passed {
		result.Allowed = false
		result.Reason = permResult.Reason
		s.logAccess(req, result, time.Since(startTime))
		return result, nil
	}

	// 5. Check asset-level restrictions (per-issuer, per-asset-class, blocks)
	assetResult := s.checkAssetRestrictions(req)
	result.RulesEvaluated = append(result.RulesEvaluated, assetResult)
	if !assetResult.Passed {
		result.Allowed = false
		result.Reason = assetResult.Reason
		s.logAccess(req, result, time.Since(startTime))
		return result, nil
	}

	// 6. Check concentration limits (portfolio %)
	concentrationResult := s.checkConcentrationLimits(req)
	result.RulesEvaluated = append(result.RulesEvaluated, concentrationResult)
	if !concentrationResult.Passed {
		result.Allowed = false
		result.Reason = concentrationResult.Reason
		s.logAccess(req, result, time.Since(startTime))
		return result, nil
	}

	// 7. Check approval thresholds
	approvalResult := s.checkApprovalThreshold(req)
	result.RulesEvaluated = append(result.RulesEvaluated, approvalResult)
	if approvalResult.RuleType == "APPROVAL_REQUIRED" {
		result.RequiresApproval = true
		// Parse approval level from reason
		parts := strings.Split(approvalResult.Reason, "|")
		if len(parts) >= 2 {
			fmt.Sscanf(parts[0], "%d", &result.ApprovalLevel)
			result.ApprovalRole = parts[1]
		}
	}

	result.EvaluationTimeMs = int(time.Since(startTime).Milliseconds())
	s.logAccess(req, result, time.Since(startTime))
	return result, nil
}

// ==========================================
// TIMING RULES VALIDATION
// ==========================================

func (s *InvestmentAuthzService) checkTimingRules(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "TIMING", Passed: true}

	// Map resource to operation type
	operationType := s.mapResourceToOperationType(req.Resource, req.Action)
	if operationType == "" {
		return result // No timing rule for this operation
	}

	var rule models.InvestmentOperationRule
	err := s.db.Where("tenant_id = ? AND operation_type = ?", req.TenantID, operationType).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime).
		First(&rule).Error

	if err != nil {
		// No rule found = allowed
		return result
	}

	result.RuleID = rule.ID.String()

	// Parse timezone
	loc, err := time.LoadLocation(rule.Timezone)
	if err != nil {
		loc = time.UTC
	}
	localTime := req.RequestTime.In(loc)

	// Check day of week
	dayOfWeek := localTime.Weekday()
	if !s.isDayAllowed(rule.AllowedDays, dayOfWeek) {
		result.Passed = false
		result.Reason = fmt.Sprintf("Operation not allowed on %s", dayOfWeek.String())
		return result
	}

	// Check time of day
	currentTimeStr := localTime.Format("15:04:05")
	if currentTimeStr < rule.StartTime || currentTimeStr > rule.EndTime {
		result.Passed = false
		result.Reason = fmt.Sprintf("Operation only allowed between %s and %s (current: %s)",
			rule.StartTime, rule.EndTime, currentTimeStr)
		return result
	}

	// Check holidays
	if rule.ExcludeHolidays {
		if s.isHoliday(rule.CalendarCode, localTime) {
			result.Passed = false
			result.Reason = "Operation not allowed on holidays"
			return result
		}
	}

	// Check lead time
	if rule.MinLeadTimeHours > 0 && req.Resource == "investment:rate" {
		// For rate changes, check if effective date is sufficient lead time away
		// This would be checked with additional context
	}

	return result
}

func (s *InvestmentAuthzService) isDayAllowed(allowedDays string, day time.Weekday) bool {
	switch strings.ToUpper(allowedDays) {
	case "ALL":
		return true
	case "MON-FRI":
		return day >= time.Monday && day <= time.Friday
	case "MON-SAT":
		return day >= time.Monday && day <= time.Saturday
	case "SAT-SUN", "WEEKEND":
		return day == time.Saturday || day == time.Sunday
	default:
		// Parse custom format like "MON,TUE,WED"
		days := strings.Split(strings.ToUpper(allowedDays), ",")
		dayStr := day.String()[:3]
		for _, d := range days {
			if strings.TrimSpace(d) == strings.ToUpper(dayStr) {
				return true
			}
		}
		return false
	}
}

func (s *InvestmentAuthzService) isHoliday(calendarCode string, date time.Time) bool {
	var count int64
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	s.db.Model(&models.BusinessCalendar{}).
		Where("calendar_code = ? AND date = ?", calendarCode, dateOnly).
		Count(&count)

	return count > 0
}

func (s *InvestmentAuthzService) mapResourceToOperationType(resource, action string) string {
	switch resource {
	case "investment:rate":
		return "RATE_CHANGE"
	case "investment:create":
		return "NEW_INVESTMENT"
	case "investment:terminate":
		return "TERMINATION"
	case "investment:reinvest":
		return "REINVESTMENT"
	default:
		return ""
	}
}

// ==========================================
// USER LIMITS VALIDATION
// ==========================================

func (s *InvestmentAuthzService) checkUserLimits(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "USER_LIMIT", Passed: true}

	var userLimit models.InvestmentUserLimit
	err := s.db.Where("tenant_id = ? AND user_id = ?", req.TenantID, req.UserID).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime).
		First(&userLimit).Error

	if err != nil {
		// No user-specific limits = check passed
		return result
	}

	result.RuleID = userLimit.ID.String()

	// Check max transaction amount
	if userLimit.MaxTransactionAmount != nil && req.Amount > *userLimit.MaxTransactionAmount {
		result.Passed = false
		result.Reason = fmt.Sprintf("Amount %.2f exceeds your transaction limit of %.2f",
			req.Amount, *userLimit.MaxTransactionAmount)
		return result
	}

	// Check daily limit
	if userLimit.MaxDailyAmount != nil {
		todayTotal := s.getUserDailyTotal(req.UserID, req.TenantID, req.RequestTime)
		if todayTotal+req.Amount > *userLimit.MaxDailyAmount {
			result.Passed = false
			result.Reason = fmt.Sprintf("Would exceed daily limit of %.2f (today's total: %.2f)",
				*userLimit.MaxDailyAmount, todayTotal)
			return result
		}
	}

	// Check rate change permission
	if req.Resource == "investment:rate" && !userLimit.CanChangeRates {
		result.Passed = false
		result.Reason = "You are not authorized to change rates"
		return result
	}

	// Check early termination permission
	if req.Resource == "investment:terminate" && !userLimit.CanTerminateEarly {
		result.Passed = false
		result.Reason = "You are not authorized to terminate investments early"
		return result
	}

	// Check restricted instruments
	if len(userLimit.RestrictedInstrumentTypes) > 0 && req.InstrumentType != "" {
		var restricted []string
		json.Unmarshal(userLimit.RestrictedInstrumentTypes, &restricted)
		for _, r := range restricted {
			if strings.EqualFold(r, req.InstrumentType) {
				result.Passed = false
				result.Reason = fmt.Sprintf("You are not authorized to transact in %s instruments", r)
				return result
			}
		}
	}

	// Check allowed instruments (if specified, only these are allowed)
	if len(userLimit.AllowedInstrumentTypes) > 0 && req.InstrumentType != "" {
		var allowed []string
		json.Unmarshal(userLimit.AllowedInstrumentTypes, &allowed)
		found := false
		for _, a := range allowed {
			if strings.EqualFold(a, req.InstrumentType) {
				found = true
				break
			}
		}
		if !found {
			result.Passed = false
			result.Reason = fmt.Sprintf("You are only authorized to transact in: %v", allowed)
			return result
		}
	}

	// Check time restrictions
	if userLimit.AllowedOperationHoursStart != nil && userLimit.AllowedOperationHoursEnd != nil {
		currentTime := req.RequestTime.Format("15:04:05")
		if currentTime < *userLimit.AllowedOperationHoursStart || currentTime > *userLimit.AllowedOperationHoursEnd {
			result.Passed = false
			result.Reason = fmt.Sprintf("Your operation hours are %s to %s",
				*userLimit.AllowedOperationHoursStart, *userLimit.AllowedOperationHoursEnd)
			return result
		}
	}

	return result
}

func (s *InvestmentAuthzService) getUserDailyTotal(userID, tenantID uuid.UUID, date time.Time) float64 {
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())

	var dailyTotal models.InvestmentDailyTotal
	err := s.db.Where("tenant_id = ? AND user_id = ? AND date = ?", tenantID, userID, dateOnly).
		First(&dailyTotal).Error

	if err != nil {
		return 0
	}
	return dailyTotal.TotalAmount
}

// UpdateDailyTotal updates the user's daily transaction total
func (s *InvestmentAuthzService) UpdateDailyTotal(userID, tenantID uuid.UUID, amount float64, operationType string) error {
	dateOnly := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)

	var dailyTotal models.InvestmentDailyTotal
	err := s.db.Where("tenant_id = ? AND user_id = ? AND date = ?", tenantID, userID, dateOnly).
		First(&dailyTotal).Error

	if err == gorm.ErrRecordNotFound {
		dailyTotal = models.InvestmentDailyTotal{
			TenantID: tenantID,
			UserID:   userID,
			Date:     dateOnly,
		}
		s.db.Create(&dailyTotal)
	}

	updates := map[string]interface{}{
		"total_amount":      gorm.Expr("total_amount + ?", amount),
		"transaction_count": gorm.Expr("transaction_count + 1"),
		"updated_at":        time.Now(),
	}

	switch operationType {
	case "NEW_INVESTMENT":
		updates["investment_created"] = gorm.Expr("investment_created + ?", amount)
	case "TERMINATION":
		updates["investment_terminated"] = gorm.Expr("investment_terminated + ?", amount)
	case "RATE_CHANGE":
		updates["rate_changes_count"] = gorm.Expr("rate_changes_count + 1")
	}

	return s.db.Model(&dailyTotal).Updates(updates).Error
}

// ==========================================
// PERMISSION VALIDATION (ABAC)
// ==========================================

func (s *InvestmentAuthzService) checkPermissions(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "PERMISSION", Passed: true}

	var permission models.InvestmentPermission
	err := s.db.Where("tenant_id = ? AND resource = ? AND action = ?", req.TenantID, req.Resource, req.Action).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime).
		First(&permission).Error

	if err != nil {
		// No specific permission = defer to user limits
		return result
	}

	result.RuleID = permission.ID.String()

	// Check max amount per transaction
	if permission.MaxAmountPerTransaction != nil && req.Amount > *permission.MaxAmountPerTransaction {
		result.Passed = false
		result.Reason = fmt.Sprintf("Amount %.2f exceeds maximum per transaction of %.2f",
			req.Amount, *permission.MaxAmountPerTransaction)
		return result
	}

	// Check time restrictions
	if permission.AllowedHoursStart != nil && permission.AllowedHoursEnd != nil {
		currentTime := req.RequestTime.Format("15:04:05")
		if currentTime < *permission.AllowedHoursStart || currentTime > *permission.AllowedHoursEnd {
			result.Passed = false
			result.Reason = fmt.Sprintf("Operation only allowed between %s and %s",
				*permission.AllowedHoursStart, *permission.AllowedHoursEnd)
			return result
		}
	}

	// Check day restrictions
	if permission.AllowedDays != "" && permission.AllowedDays != "ALL" {
		if !s.isDayAllowed(permission.AllowedDays, req.RequestTime.Weekday()) {
			result.Passed = false
			result.Reason = fmt.Sprintf("Operation not allowed on %s", req.RequestTime.Weekday().String())
			return result
		}
	}

	return result
}

// ==========================================
// ASSET-LEVEL RESTRICTIONS
// ==========================================

func (s *InvestmentAuthzService) checkAssetRestrictions(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "ASSET_RESTRICTION", Passed: true}

	// Skip if no asset context provided
	if req.IssuerID == nil && req.IssuerName == "" && req.SectorCode == "" && req.AssetClassCode == "" {
		return result
	}

	// Build query for matching restrictions
	query := s.db.Model(&models.AssetLevelRestriction{}).
		Where("tenant_id = ?", req.TenantID).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime)

	// Check user-specific, role-specific, or org-wide restrictions
	query = query.Where(`
		(scope_type = 'ORGANIZATION') OR
		(scope_type = 'USER' AND user_id = ?) OR
		(scope_type = 'ROLE')
	`, req.UserID)

	// Match on asset type
	if req.InstrumentType != "" {
		query = query.Where("asset_type = ? OR asset_type = ''", req.InstrumentType)
	}

	// Match on issuer
	if req.IssuerID != nil {
		query = query.Where("issuer_id = ? OR issuer_id IS NULL", req.IssuerID)
	}
	if req.IssuerName != "" {
		query = query.Where("issuer_name = ? OR issuer_name = ''", req.IssuerName)
	}

	// Match on sector
	if req.SectorCode != "" {
		query = query.Where("sector_code = ? OR sector_code = ''", req.SectorCode)
	}

	var restrictions []models.AssetLevelRestriction
	query.Find(&restrictions)

	for _, restriction := range restrictions {
		result.RuleID = restriction.ID.String()

		// Check BLOCK restriction
		if restriction.RestrictionType == "BLOCK" || restriction.IsBlocked {
			result.Passed = false
			result.Reason = fmt.Sprintf("Investment blocked: %s", restriction.BlockReason)
			if restriction.BlockReason == "" {
				result.Reason = fmt.Sprintf("You are not permitted to invest in %s (%s)",
					restriction.IssuerName, restriction.AssetType)
			}
			return result
		}

		// Check LIMIT restriction
		if restriction.RestrictionType == "LIMIT" {
			// Check max single transaction
			if restriction.MaxSingleTransaction != nil && req.Amount > *restriction.MaxSingleTransaction {
				result.Passed = false
				result.Reason = fmt.Sprintf("Amount %.2f exceeds max single transaction of %.2f for %s",
					req.Amount, *restriction.MaxSingleTransaction, restriction.IssuerName)
				return result
			}

			// Check max exposure (total position)
			if restriction.MaxExposure != nil && req.Amount > 0 {
				currentExposure := s.getCurrentExposure(req.TenantID, req.UserID, restriction)
				if currentExposure+req.Amount > *restriction.MaxExposure {
					result.Passed = false
					result.Reason = fmt.Sprintf("Would exceed max exposure of %.2f for %s (current: %.2f)",
						*restriction.MaxExposure, restriction.IssuerName, currentExposure)
					return result
				}
			}

			// Check max portfolio percentage
			if restriction.MaxPercentOfPortfolio != nil {
				portfolioTotal := s.getPortfolioTotal(req.TenantID, req.UserID, req.FundID)
				if portfolioTotal > 0 {
					newExposure := s.getCurrentExposure(req.TenantID, req.UserID, restriction) + req.Amount
					pct := (newExposure / portfolioTotal) * 100
					if pct > *restriction.MaxPercentOfPortfolio {
						result.Passed = false
						result.Reason = fmt.Sprintf("Would exceed %.2f%% portfolio limit for %s (would be %.2f%%)",
							*restriction.MaxPercentOfPortfolio, restriction.IssuerName, pct)
						return result
					}
				}
			}
		}

		// Check REQUIRE_APPROVAL restriction
		if restriction.RestrictionType == "REQUIRE_APPROVAL" {
			if restriction.RequiresApprovalAbove != nil && req.Amount > *restriction.RequiresApprovalAbove {
				// Mark as requiring approval rather than blocking
				result.RuleType = "ASSET_APPROVAL_REQUIRED"
				result.Reason = fmt.Sprintf("1|%s", restriction.ApprovalRole)
			}
		}
	}

	return result
}

func (s *InvestmentAuthzService) getCurrentExposure(tenantID, userID uuid.UUID, restriction models.AssetLevelRestriction) float64 {
	var total float64
	query := s.db.Model(&models.Investment{}).
		Where("tenant_id = ? AND status = 'ACTIVE'", tenantID)

	if restriction.ScopeType == "USER" {
		// Would need created_by field on Investment
	}

	if restriction.IssuerID != nil {
		// Would need issuer_id field on Investment
	}

	query.Select("COALESCE(SUM(current_principal), 0)").Scan(&total)
	return total
}

func (s *InvestmentAuthzService) getPortfolioTotal(tenantID, userID uuid.UUID, fundID *uuid.UUID) float64 {
	var total float64
	query := s.db.Model(&models.Investment{}).
		Where("tenant_id = ? AND status = 'ACTIVE'", tenantID)

	if fundID != nil {
		query = query.Where("fund_id = ?", fundID)
	}

	query.Select("COALESCE(SUM(current_principal), 0)").Scan(&total)
	return total
}

// ==========================================
// CONCENTRATION LIMITS
// ==========================================

func (s *InvestmentAuthzService) checkConcentrationLimits(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "CONCENTRATION", Passed: true}

	// Skip if no issuer/sector context
	if req.IssuerCode == "" && req.SectorCode == "" && req.AssetClassCode == "" {
		return result
	}

	// Find applicable concentration limits
	query := s.db.Model(&models.ConcentrationLimit{}).
		Where("tenant_id = ?", req.TenantID).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime)

	// Scope matching
	query = query.Where(`
		(scope_type = 'ORGANIZATION') OR
		(scope_type = 'USER' AND user_id = ?) OR
		(scope_type = 'FUND' AND fund_id = ?)
	`, req.UserID, req.FundID)

	var limits []models.ConcentrationLimit
	query.Find(&limits)

	for _, limit := range limits {
		result.RuleID = limit.ID.String()

		var currentExposure, portfolioTotal float64
		portfolioTotal = s.getPortfolioTotal(req.TenantID, req.UserID, req.FundID)

		if portfolioTotal == 0 {
			continue // Can't check percentage of empty portfolio
		}

		switch limit.LimitType {
		case "SINGLE_ISSUER":
			if req.IssuerCode != "" {
				currentExposure = s.getIssuerExposure(req.TenantID, req.UserID, req.FundID, req.IssuerCode)
			}
		case "SECTOR":
			if req.SectorCode != "" {
				currentExposure = s.getSectorExposure(req.TenantID, req.UserID, req.FundID, req.SectorCode)
			}
		case "ASSET_CLASS":
			if req.AssetClassCode != "" {
				currentExposure = s.getAssetClassExposure(req.TenantID, req.UserID, req.FundID, req.AssetClassCode)
			}
		}

		// Calculate new percentage after this transaction
		newExposure := currentExposure + req.Amount
		newPercentage := (newExposure / portfolioTotal) * 100

		// Check against limit
		if newPercentage > limit.MaxPercentage {
			result.Passed = false
			result.Reason = fmt.Sprintf("Would exceed %s concentration limit of %.2f%% (would be %.2f%%)",
				limit.LimitType, limit.MaxPercentage, newPercentage)
			return result
		}

		// Check absolute cap if set
		if limit.MaxAbsoluteAmount != nil && newExposure > *limit.MaxAbsoluteAmount {
			result.Passed = false
			result.Reason = fmt.Sprintf("Would exceed absolute cap of %.2f for %s (would be %.2f)",
				*limit.MaxAbsoluteAmount, limit.LimitType, newExposure)
			return result
		}

		// Warning threshold (doesn't block, just logs)
		if limit.WarningThresholdPercent != nil && newPercentage > *limit.WarningThresholdPercent {
			// Could trigger alert here
		}
	}

	return result
}

func (s *InvestmentAuthzService) getIssuerExposure(tenantID, userID uuid.UUID, fundID *uuid.UUID, issuerCode string) float64 {
	var exposure models.IssuerExposure
	query := s.db.Where("tenant_id = ? AND issuer_code = ?", tenantID, issuerCode)

	if fundID != nil {
		query = query.Where("fund_id = ?", fundID)
	} else {
		query = query.Where("scope_type = 'ORGANIZATION'")
	}

	if err := query.First(&exposure).Error; err != nil {
		return 0
	}
	return exposure.TotalExposure
}

func (s *InvestmentAuthzService) getSectorExposure(tenantID, userID uuid.UUID, fundID *uuid.UUID, sectorCode string) float64 {
	var exposure models.SectorExposure
	query := s.db.Where("tenant_id = ? AND sector_code = ?", tenantID, sectorCode)

	if fundID != nil {
		query = query.Where("fund_id = ?", fundID)
	} else {
		query = query.Where("scope_type = 'ORGANIZATION'")
	}

	if err := query.First(&exposure).Error; err != nil {
		return 0
	}
	return exposure.TotalExposure
}

func (s *InvestmentAuthzService) getAssetClassExposure(tenantID, userID uuid.UUID, fundID *uuid.UUID, assetClassCode string) float64 {
	var exposure models.AssetClassExposure
	query := s.db.Where("tenant_id = ? AND asset_class_code = ?", tenantID, assetClassCode)

	if fundID != nil {
		query = query.Where("fund_id = ?", fundID)
	} else {
		query = query.Where("scope_type = 'ORGANIZATION'")
	}

	if err := query.First(&exposure).Error; err != nil {
		return 0
	}
	return exposure.TotalExposure
}

// ==========================================
// APPROVAL THRESHOLD CHECK
// ==========================================

func (s *InvestmentAuthzService) checkApprovalThreshold(req AuthzRequest) RuleEvaluation {
	result := RuleEvaluation{RuleType: "APPROVAL_THRESHOLD", Passed: true}

	operationType := s.mapResourceToOperationType(req.Resource, req.Action)
	if operationType == "" {
		return result
	}

	var threshold models.ApprovalLevelThreshold
	err := s.db.Where("tenant_id = ? AND operation_type = ?", req.TenantID, operationType).
		Where("min_amount <= ?", req.Amount).
		Where("max_amount IS NULL OR max_amount >= ?", req.Amount).
		Where("effective_from <= ?", req.RequestTime).
		Where("effective_to IS NULL OR effective_to > ?", req.RequestTime).
		Order("level DESC").
		First(&threshold).Error

	if err != nil {
		// No threshold = no approval needed
		return result
	}

	result.RuleID = threshold.ID.String()
	result.RuleType = "APPROVAL_REQUIRED"
	result.Reason = fmt.Sprintf("%d|%s", threshold.Level, threshold.ApproverRole)
	// Note: We're encoding level|role in reason for the caller to parse

	return result
}

// ==========================================
// ACCESS LOGGING
// ==========================================

func (s *InvestmentAuthzService) logAccess(req AuthzRequest, result *AuthzResult, duration time.Duration) {
	rulesJSON, _ := json.Marshal(result.RulesEvaluated)

	log := models.InvestmentAccessLog{
		TenantID:         req.TenantID,
		UserID:           req.UserID,
		Resource:         req.Resource,
		Action:           req.Action,
		Amount:           &req.Amount,
		InvestmentID:     req.InvestmentID,
		RateID:           req.RateID,
		InstrumentType:   req.InstrumentType,
		FundType:         req.FundType,
		Allowed:          result.Allowed,
		RequiresApproval: result.RequiresApproval,
		DenialReason:     result.Reason,
		RulesEvaluated:   rulesJSON,
		IPAddress:        req.IPAddress,
		UserAgent:        req.UserAgent,
		RequestTimestamp: req.RequestTime,
		EvaluationTimeMs: int(duration.Milliseconds()),
	}

	// Async insert to not block the request
	go s.db.Create(&log)
}

// ==========================================
// RATE CHANGE APPROVAL WORKFLOW
// ==========================================

// CreateRateChangeApproval creates a new approval request
func (s *InvestmentAuthzService) CreateRateChangeApproval(
	tenantID, rateID, requestedByID uuid.UUID,
	oldValue *float64,
	newValue float64,
	effectiveFrom time.Time,
	changeReason string,
) (*models.RateChangeApproval, error) {

	// Calculate impact
	var affectedCount int64
	var totalPrincipal float64

	s.db.Model(&models.Investment{}).
		Where("tenant_id = ? AND rate_id = ? AND status = 'ACTIVE'", tenantID, rateID).
		Count(&affectedCount)

	s.db.Model(&models.Investment{}).
		Where("tenant_id = ? AND rate_id = ? AND status = 'ACTIVE'", tenantID, rateID).
		Select("COALESCE(SUM(current_principal), 0)").
		Scan(&totalPrincipal)

	// Determine approval level
	var threshold models.ApprovalLevelThreshold
	err := s.db.Where("tenant_id = ? AND operation_type = 'RATE_CHANGE'", tenantID).
		Where("min_amount <= ?", totalPrincipal).
		Where("max_amount IS NULL OR max_amount >= ?", totalPrincipal).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to > ?", time.Now()).
		Order("level DESC").
		First(&threshold).Error

	approvalLevel := 1
	expiresAt := time.Now().Add(72 * time.Hour)

	if err == nil {
		approvalLevel = threshold.Level
		expiresAt = time.Now().Add(time.Duration(threshold.AutoRejectAfterHours) * time.Hour)
	}

	approval := models.RateChangeApproval{
		TenantID:               tenantID,
		RateID:                 rateID,
		OldValue:               oldValue,
		NewValue:               newValue,
		EffectiveFrom:          effectiveFrom,
		ChangeReason:           changeReason,
		AffectedInvestments:    int(affectedCount),
		TotalPrincipalAffected: totalPrincipal,
		Status:                 "PENDING",
		ApprovalLevelRequired:  approvalLevel,
		RequestedByID:          requestedByID,
		ExpiresAt:              &expiresAt,
	}

	if err := s.db.Create(&approval).Error; err != nil {
		return nil, err
	}

	return &approval, nil
}

// ApproveRateChange processes an approval
func (s *InvestmentAuthzService) ApproveRateChange(
	approvalID, approverID uuid.UUID,
	approverRole string,
	notes string,
) (*models.RateChangeApproval, error) {

	var approval models.RateChangeApproval
	if err := s.db.First(&approval, approvalID).Error; err != nil {
		return nil, err
	}

	if approval.Status != "PENDING" {
		return nil, fmt.Errorf("approval is no longer pending")
	}

	// Add approval record
	var approvals []map[string]interface{}
	json.Unmarshal(approval.Approvals, &approvals)

	approvals = append(approvals, map[string]interface{}{
		"approver_id": approverID,
		"role":        approverRole,
		"approved_at": time.Now(),
		"level":       approval.CurrentApprovalLevel + 1,
		"notes":       notes,
	})

	approvalsJSON, _ := json.Marshal(approvals)
	approval.Approvals = approvalsJSON
	approval.CurrentApprovalLevel++

	// Check if all levels approved
	if approval.CurrentApprovalLevel >= approval.ApprovalLevelRequired {
		approval.Status = "APPROVED"
		// Note: The actual rate version creation should be triggered by the caller
	}

	return &approval, s.db.Save(&approval).Error
}

// RejectRateChange rejects an approval
func (s *InvestmentAuthzService) RejectRateChange(
	approvalID, rejectorID uuid.UUID,
	reason string,
) (*models.RateChangeApproval, error) {

	var approval models.RateChangeApproval
	if err := s.db.First(&approval, approvalID).Error; err != nil {
		return nil, err
	}

	if approval.Status != "PENDING" {
		return nil, fmt.Errorf("approval is no longer pending")
	}

	now := time.Now()
	approval.Status = "REJECTED"
	approval.RejectedByID = &rejectorID
	approval.RejectedAt = &now
	approval.RejectionReason = reason

	return &approval, s.db.Save(&approval).Error
}
