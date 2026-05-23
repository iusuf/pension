package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ==========================================
// OPERATION TIMING RULES (Zero Hardcoding)
// ==========================================

// InvestmentOperationRule defines when operations are allowed per tenant
// Example: No rate changes before 11am on weekdays
type InvestmentOperationRule struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	RuleCode      string    `gorm:"size:50;not null" json:"rule_code"`      // RATE_CHANGE_HOURS, INVESTMENT_CUTOFF
	OperationType string    `gorm:"size:30;not null" json:"operation_type"` // RATE_CHANGE, NEW_INVESTMENT, TERMINATION
	Description   string    `gorm:"type:text" json:"description"`

	// Time restrictions
	AllowedDays string `gorm:"size:20;default:'MON-FRI'" json:"allowed_days"` // MON-FRI, MON-SAT, ALL
	StartTime   string `gorm:"size:8;not null" json:"start_time"`             // "09:00:00"
	EndTime     string `gorm:"size:8;not null" json:"end_time"`               // "16:00:00"
	Timezone    string `gorm:"size:50;default:'Africa/Lagos'" json:"timezone"`

	// Holiday handling
	ExcludeHolidays bool   `gorm:"default:true" json:"exclude_holidays"`
	CalendarCode    string `gorm:"size:20;default:'NGN'" json:"calendar_code"`

	// Lead time
	MinLeadTimeHours int `gorm:"default:0" json:"min_lead_time_hours"` // e.g., 24 hours notice

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	// Approval
	ApprovalRef string     `gorm:"size:100" json:"approval_ref"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ==========================================
// ABAC PERMISSIONS (Zero Hardcoding)
// ==========================================

// InvestmentPermission defines ABAC policies for investment operations
type InvestmentPermission struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Subject (role or user)
	SubjectType string `gorm:"size:10;not null" json:"subject_type"` // ROLE, USER
	SubjectID   string `gorm:"size:100;not null" json:"subject_id"`  // Role name or User UUID

	// Resource/Action
	Resource string `gorm:"size:100;not null;index" json:"resource"` // investment:rate, investment:create
	Action   string `gorm:"size:20;not null" json:"action"`          // view, create, update, delete, approve

	// Amount limits (ABAC)
	MaxAmount               *float64 `gorm:"type:numeric(18,2)" json:"max_amount"`
	MaxAmountPerDay         *float64 `gorm:"type:numeric(18,2)" json:"max_amount_per_day"`
	MaxAmountPerTransaction *float64 `gorm:"type:numeric(18,2)" json:"max_amount_per_transaction"`

	// Approval thresholds
	ApprovalRequiredAbove *float64 `gorm:"type:numeric(18,2)" json:"approval_required_above"`
	ApprovalRole          string   `gorm:"size:50" json:"approval_role"`

	// Time restrictions
	AllowedHoursStart *string `gorm:"size:8" json:"allowed_hours_start"`
	AllowedHoursEnd   *string `gorm:"size:8" json:"allowed_hours_end"`
	AllowedDays       string  `gorm:"size:20;default:'ALL'" json:"allowed_days"`

	// Conditions (CEL expression)
	ConditionExpression string `gorm:"type:text" json:"condition_expression"`

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	// Meta
	Description string     `gorm:"type:text" json:"description"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ==========================================
// USER-SPECIFIC LIMITS (Zero Hardcoding)
// ==========================================

// InvestmentUserLimit defines individual user limits (overrides role limits)
type InvestmentUserLimit struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Transaction limits
	MaxTransactionAmount      *float64 `gorm:"type:numeric(18,2)" json:"max_transaction_amount"`
	MaxDailyAmount            *float64 `gorm:"type:numeric(18,2)" json:"max_daily_amount"`
	MaxWeeklyAmount           *float64 `gorm:"type:numeric(18,2)" json:"max_weekly_amount"`
	MaxMonthlyAmount          *float64 `gorm:"type:numeric(18,2)" json:"max_monthly_amount"`
	MaxSingleInvestmentAmount *float64 `gorm:"type:numeric(18,2)" json:"max_single_investment_amount"`

	// Specific permissions
	CanChangeRates         bool `gorm:"default:false" json:"can_change_rates"`
	CanTerminateEarly      bool `gorm:"default:false" json:"can_terminate_early"`
	CanRolloverInvestments bool `gorm:"default:false" json:"can_rollover_investments"`
	CanOverridePenalties   bool `gorm:"default:false" json:"can_override_penalties"`

	// Approval authority
	CanApproveUpTo        *float64 `gorm:"type:numeric(18,2)" json:"can_approve_up_to"`
	CanApproveRateChanges bool     `gorm:"default:false" json:"can_approve_rate_changes"`

	// Restrictions (JSON arrays)
	AllowedInstrumentTypes    datatypes.JSON `gorm:"type:jsonb" json:"allowed_instrument_types"`    // Empty = all allowed
	RestrictedInstrumentTypes datatypes.JSON `gorm:"type:jsonb" json:"restricted_instrument_types"` // Explicit denials
	AllowedFundTypes          datatypes.JSON `gorm:"type:jsonb" json:"allowed_fund_types"`
	RestrictedFundTypes       datatypes.JSON `gorm:"type:jsonb" json:"restricted_fund_types"`

	// Time restrictions
	AllowedOperationHoursStart *string `gorm:"size:8" json:"allowed_operation_hours_start"`
	AllowedOperationHoursEnd   *string `gorm:"size:8" json:"allowed_operation_hours_end"`

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	// Meta
	Reason       string     `gorm:"type:text" json:"reason"`
	ApprovedByID *uuid.UUID `gorm:"type:uuid" json:"approved_by_id"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ==========================================
// APPROVAL LEVEL THRESHOLDS (Zero Hardcoding)
// ==========================================

// ApprovalLevelThreshold defines multi-level approval requirements by amount
type ApprovalLevelThreshold struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	OperationType string    `gorm:"size:50;not null" json:"operation_type"` // RATE_CHANGE, INVESTMENT_CREATE, TERMINATION

	// Threshold level
	Level     int      `gorm:"not null" json:"level"` // 1, 2, 3...
	MinAmount float64  `gorm:"type:numeric(18,2);not null" json:"min_amount"`
	MaxAmount *float64 `gorm:"type:numeric(18,2)" json:"max_amount"` // NULL = unlimited

	// Required approver
	ApproverRoleID *uuid.UUID `gorm:"type:uuid" json:"approver_role_id"`
	ApproverRole   string     `gorm:"size:50;not null" json:"approver_role"` // 'senior_investment_officer'
	MinApprovers   int        `gorm:"default:1" json:"min_approvers"`        // Number of approvers needed

	// SLA
	MaxApprovalTimeHours int `gorm:"default:24" json:"max_approval_time_hours"`
	AutoRejectAfterHours int `gorm:"default:72" json:"auto_reject_after_hours"`

	// Escalation
	EscalateToRole     string `gorm:"size:50" json:"escalate_to_role"`
	EscalateAfterHours int    `gorm:"default:24" json:"escalate_after_hours"`

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	CreatedAt time.Time `json:"created_at"`
}

// ==========================================
// RATE CHANGE APPROVAL WORKFLOW
// ==========================================

// RateChangeApproval tracks approval workflow for rate changes
type RateChangeApproval struct {
	ID                uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	RateID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"rate_id"`
	ProposedVersionID *uuid.UUID `gorm:"type:uuid" json:"proposed_version_id"` // Created after approval

	// Change details
	OldValue              *float64  `gorm:"type:numeric(10,8)" json:"old_value"`
	NewValue              float64   `gorm:"type:numeric(10,8);not null" json:"new_value"`
	EffectiveFrom         time.Time `gorm:"not null" json:"effective_from"`
	ChangeReason          string    `gorm:"type:text;not null" json:"change_reason"`
	SupportingDocumentURL string    `gorm:"type:text" json:"supporting_document_url"`

	// Impact analysis
	AffectedInvestments    int            `gorm:"default:0" json:"affected_investments"`
	TotalPrincipalAffected float64        `gorm:"type:numeric(18,2);default:0" json:"total_principal_affected"`
	ImpactDetails          datatypes.JSON `gorm:"type:jsonb" json:"impact_details"`

	// Approval workflow
	Status                string `gorm:"size:20;default:'PENDING';index" json:"status"` // PENDING, APPROVED, REJECTED, EXPIRED
	ApprovalLevelRequired int    `gorm:"default:1" json:"approval_level_required"`
	CurrentApprovalLevel  int    `gorm:"default:0" json:"current_approval_level"`

	// Requestor
	RequestedByID uuid.UUID `gorm:"type:uuid;not null" json:"requested_by_id"`
	RequestedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"requested_at"`

	// Approvers
	Approvals datatypes.JSON `gorm:"type:jsonb;default:'[]'" json:"approvals"` // [{approver_id, role, approved_at, level, notes}]

	// Rejection
	RejectedByID    *uuid.UUID `gorm:"type:uuid" json:"rejected_by_id"`
	RejectedAt      *time.Time `json:"rejected_at"`
	RejectionReason string     `gorm:"type:text" json:"rejection_reason"`

	// Expiry
	ExpiresAt *time.Time `json:"expires_at"`

	// Temporal workflow
	WorkflowID string `gorm:"size:100" json:"workflow_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// AUDIT LOG (Zero Hardcoding)
// ==========================================

// InvestmentAccessLog records all authorization decisions for audit
type InvestmentAccessLog struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`

	// Request details
	Resource       string     `gorm:"size:100;not null;index" json:"resource"`
	Action         string     `gorm:"size:20;not null" json:"action"`
	Amount         *float64   `gorm:"type:numeric(18,2)" json:"amount"`
	InvestmentID   *uuid.UUID `gorm:"type:uuid" json:"investment_id"`
	RateID         *uuid.UUID `gorm:"type:uuid" json:"rate_id"`
	InstrumentType string     `gorm:"size:50" json:"instrument_type"`
	FundType       string     `gorm:"size:50" json:"fund_type"`

	// Decision
	Allowed          bool   `gorm:"not null" json:"allowed"`
	RequiresApproval bool   `gorm:"default:false" json:"requires_approval"`
	DenialReason     string `gorm:"type:text" json:"denial_reason"`

	// Rules evaluated
	RulesEvaluated    datatypes.JSON `gorm:"type:jsonb" json:"rules_evaluated"` // [{rule_id, rule_type, result}]
	TimingRuleApplied *uuid.UUID     `gorm:"type:uuid" json:"timing_rule_applied"`
	PermissionApplied *uuid.UUID     `gorm:"type:uuid" json:"permission_applied"`
	UserLimitApplied  *uuid.UUID     `gorm:"type:uuid" json:"user_limit_applied"`

	// Context
	IPAddress        string    `gorm:"size:50" json:"ip_address"`
	UserAgent        string    `gorm:"type:text" json:"user_agent"`
	RequestTimestamp time.Time `gorm:"not null;index" json:"request_timestamp"`

	// Performance
	EvaluationTimeMs int `gorm:"default:0" json:"evaluation_time_ms"`

	CreatedAt time.Time `json:"created_at"`
}

// ==========================================
// TRANSACTION DAILY TOTALS (for limit checking)
// ==========================================

// InvestmentDailyTotal tracks daily transaction totals per user
type InvestmentDailyTotal struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Date     time.Time `gorm:"type:date;not null;index" json:"date"`

	// Totals
	TotalAmount      float64 `gorm:"type:numeric(18,2);default:0" json:"total_amount"`
	TransactionCount int     `gorm:"default:0" json:"transaction_count"`

	// By operation
	InvestmentCreated    float64 `gorm:"type:numeric(18,2);default:0" json:"investment_created"`
	InvestmentTerminated float64 `gorm:"type:numeric(18,2);default:0" json:"investment_terminated"`
	RateChangesCount     int     `gorm:"default:0" json:"rate_changes_count"`

	UpdatedAt time.Time `json:"updated_at"`
}

// Table constraints
func (InvestmentDailyTotal) TableName() string {
	return "investment_daily_totals"
}

// ==========================================
// ASSET-LEVEL RESTRICTIONS (Zero Hardcoding)
// ==========================================

// AssetLevelRestriction defines per-asset, per-issuer, or per-asset-class limits
// Supports: individual user limits, organization-wide limits, or role-based limits
type AssetLevelRestriction struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope (who does this apply to)
	ScopeType string     `gorm:"size:20;not null" json:"scope_type"` // USER, ROLE, ORGANIZATION
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`     // If USER scope
	RoleName  string     `gorm:"size:50" json:"role_name"`           // If ROLE scope

	// Target (what asset is restricted)
	AssetType    string     `gorm:"size:50;not null;index" json:"asset_type"` // BOND, EQUITY, TBILL, MONEY_MARKET, REAL_ESTATE, etc.
	IssuerID     *uuid.UUID `gorm:"type:uuid;index" json:"issuer_id"`         // Specific issuer
	IssuerName   string     `gorm:"size:200;index" json:"issuer_name"`        // e.g., "FGN", "Access Bank", "Dangote Cement"
	AssetClassID *uuid.UUID `gorm:"type:uuid" json:"asset_class_id"`          // Link to pension asset_classes
	SectorCode   string     `gorm:"size:50" json:"sector_code"`               // e.g., "FINANCIAL", "OIL_GAS", "MANUFACTURING"
	InstrumentID *uuid.UUID `gorm:"type:uuid" json:"instrument_id"`           // Specific instrument if applicable

	// Restriction type
	RestrictionType string `gorm:"size:20;not null" json:"restriction_type"` // LIMIT, BLOCK, REQUIRE_APPROVAL

	// Limits (when RestrictionType = LIMIT)
	MaxExposure           *float64 `gorm:"type:numeric(18,2)" json:"max_exposure"`            // Max total investment amount
	MaxPercentOfPortfolio *float64 `gorm:"type:numeric(5,2)" json:"max_percent_of_portfolio"` // Max % of total portfolio
	MaxSingleTransaction  *float64 `gorm:"type:numeric(18,2)" json:"max_single_transaction"`  // Max per transaction
	MaxPercentPerIssuer   *float64 `gorm:"type:numeric(5,2)" json:"max_percent_per_issuer"`   // Concentration limit

	// Block details (when RestrictionType = BLOCK)
	IsBlocked   bool   `gorm:"default:false" json:"is_blocked"`
	BlockReason string `gorm:"type:text" json:"block_reason"`

	// Approval (when RestrictionType = REQUIRE_APPROVAL)
	RequiresApprovalAbove *float64 `gorm:"type:numeric(18,2)" json:"requires_approval_above"`
	ApprovalRole          string   `gorm:"size:50" json:"approval_role"`

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	// Compliance reference
	RegulatoryRef string `gorm:"size:100" json:"regulatory_ref"` // e.g., "SEC/2024/RULE-15"
	ApprovalRef   string `gorm:"size:100" json:"approval_ref"`

	// Meta
	Description string     `gorm:"type:text" json:"description"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ==========================================
// CONCENTRATION LIMITS (Zero Hardcoding)
// ==========================================

// ConcentrationLimit defines portfolio concentration rules
// E.g., "No more than 10% of portfolio in single issuer"
type ConcentrationLimit struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope
	ScopeType string     `gorm:"size:20;not null" json:"scope_type"` // USER, ROLE, FUND, ORGANIZATION
	UserID    *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	FundID    *uuid.UUID `gorm:"type:uuid" json:"fund_id"`
	RoleName  string     `gorm:"size:50" json:"role_name"`

	// Concentration type
	LimitType string `gorm:"size:30;not null" json:"limit_type"` // SINGLE_ISSUER, SECTOR, ASSET_CLASS, INSTRUMENT_TYPE, GEOGRAPHY

	// Limit values
	MaxPercentage     float64  `gorm:"type:numeric(5,2);not null" json:"max_percentage"` // e.g., 10.00 = 10%
	MaxAbsoluteAmount *float64 `gorm:"type:numeric(18,2)" json:"max_absolute_amount"`    // Optional absolute cap
	MinPercentage     *float64 `gorm:"type:numeric(5,2)" json:"min_percentage"`          // Optional minimum (for diversification)

	// Warning thresholds
	WarningThresholdPercent *float64 `gorm:"type:numeric(5,2)" json:"warning_threshold_percent"` // e.g., 8% warning before 10% limit
	AlertRecipients         string   `gorm:"type:text" json:"alert_recipients"`                  // Comma-separated emails or role names

	// Target specification (what to concentrate on)
	TargetType string `gorm:"size:50" json:"target_type"`  // ISSUER, SECTOR, ASSET_CLASS, COUNTRY
	TargetCode string `gorm:"size:100" json:"target_code"` // Specific code if limiting a specific target

	// Effective period
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`

	// Compliance
	RegulatoryRef string    `gorm:"size:100" json:"regulatory_ref"`
	Description   string    `gorm:"type:text" json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

// ==========================================
// ISSUER REGISTRY (Zero Hardcoding)
// ==========================================

// Issuer represents an entity that issues securities
type Issuer struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Code         string    `gorm:"size:50;not null;index" json:"code"` // e.g., "FGN", "ACCESS", "DANGOTE"
	Name         string    `gorm:"size:200;not null" json:"name"`      // Full name
	ShortName    string    `gorm:"size:50" json:"short_name"`
	IssuerType   string    `gorm:"size:30;not null" json:"issuer_type"` // SOVEREIGN, CORPORATE, BANK, STATE_GOVT, SUPRANATIONAL
	SectorCode   string    `gorm:"size:50" json:"sector_code"`          // e.g., "FINANCIAL", "OIL_GAS"
	CountryCode  string    `gorm:"size:3;default:'NGA'" json:"country_code"`
	CreditRating string    `gorm:"size:10" json:"credit_rating"` // e.g., "AAA", "AA+", "BBB-"
	RatingAgency string    `gorm:"size:50" json:"rating_agency"` // e.g., "Agusto", "GCR", "Fitch"
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ==========================================
// EXPOSURE TRACKING (Real-time)
// ==========================================

// IssuerExposure tracks current exposure to each issuer
type IssuerExposure struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope
	ScopeType string     `gorm:"size:20;not null" json:"scope_type"` // USER, FUND, ORGANIZATION
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	FundID    *uuid.UUID `gorm:"type:uuid;index" json:"fund_id"`

	// Issuer
	IssuerID   uuid.UUID `gorm:"type:uuid;not null;index" json:"issuer_id"`
	IssuerCode string    `gorm:"size:50;not null" json:"issuer_code"`

	// Exposure values
	TotalExposure      float64 `gorm:"type:numeric(18,2);default:0" json:"total_exposure"`
	TotalPortfolio     float64 `gorm:"type:numeric(18,2);default:0" json:"total_portfolio"`    // Total portfolio value for percentage calc
	ExposurePercentage float64 `gorm:"type:numeric(5,4);default:0" json:"exposure_percentage"` // e.g., 0.1234 = 12.34%

	// Position details
	ActivePositions   int        `gorm:"default:0" json:"active_positions"`
	LastTransactionAt *time.Time `json:"last_transaction_at"`

	// Limit status
	IsOverLimit       bool       `gorm:"default:false" json:"is_over_limit"`
	ApplicableLimitID *uuid.UUID `gorm:"type:uuid" json:"applicable_limit_id"`
	LimitPercentage   *float64   `gorm:"type:numeric(5,2)" json:"limit_percentage"`

	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// SECTOR EXPOSURE (Real-time)
// ==========================================

// SectorExposure tracks current exposure to each sector
type SectorExposure struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope
	ScopeType string     `gorm:"size:20;not null" json:"scope_type"`
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	FundID    *uuid.UUID `gorm:"type:uuid;index" json:"fund_id"`

	// Sector
	SectorCode string `gorm:"size:50;not null;index" json:"sector_code"`
	SectorName string `gorm:"size:100" json:"sector_name"`

	// Exposure values
	TotalExposure      float64 `gorm:"type:numeric(18,2);default:0" json:"total_exposure"`
	TotalPortfolio     float64 `gorm:"type:numeric(18,2);default:0" json:"total_portfolio"`
	ExposurePercentage float64 `gorm:"type:numeric(5,4);default:0" json:"exposure_percentage"`

	// Position details
	ActivePositions int `gorm:"default:0" json:"active_positions"`
	IssuerCount     int `gorm:"default:0" json:"issuer_count"`

	// Limit status
	IsOverLimit       bool       `gorm:"default:false" json:"is_over_limit"`
	ApplicableLimitID *uuid.UUID `gorm:"type:uuid" json:"applicable_limit_id"`
	LimitPercentage   *float64   `gorm:"type:numeric(5,2)" json:"limit_percentage"`

	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// ASSET CLASS EXPOSURE (Real-time)
// ==========================================

// AssetClassExposure tracks current exposure to each asset class
type AssetClassExposure struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope
	ScopeType string     `gorm:"size:20;not null" json:"scope_type"`
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	FundID    *uuid.UUID `gorm:"type:uuid;index" json:"fund_id"`

	// Asset class
	AssetClassCode string `gorm:"size:50;not null;index" json:"asset_class_code"`
	AssetClassName string `gorm:"size:100" json:"asset_class_name"`

	// Exposure values
	TotalExposure      float64 `gorm:"type:numeric(18,2);default:0" json:"total_exposure"`
	TotalPortfolio     float64 `gorm:"type:numeric(18,2);default:0" json:"total_portfolio"`
	ExposurePercentage float64 `gorm:"type:numeric(5,4);default:0" json:"exposure_percentage"`

	// Position details
	ActivePositions int `gorm:"default:0" json:"active_positions"`

	// Limit status
	IsOverLimit       bool       `gorm:"default:false" json:"is_over_limit"`
	ApplicableLimitID *uuid.UUID `gorm:"type:uuid" json:"applicable_limit_id"`
	LimitPercentage   *float64   `gorm:"type:numeric(5,2)" json:"limit_percentage"`

	UpdatedAt time.Time `json:"updated_at"`
}
