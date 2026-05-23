package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ==========================================
// ZERO HARDCODING CONFIGURATION TABLES
// ==========================================

// DayCountConvention stores day count methods (ACT/365, ACT/360, 30/360, etc.)
type DayCountConvention struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"size:20;unique;not null" json:"code"` // ACT_365, ACT_360, 30_360
	Name        string    `gorm:"size:100;not null" json:"name"`
	Numerator   string    `gorm:"size:20" json:"numerator"`    // ACTUAL, 30
	Denominator int       `gorm:"not null" json:"denominator"` // 365, 360
	Description string    `gorm:"type:text" json:"description"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

// CompoundingMethod stores interest compounding frequencies
type CompoundingMethod struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code           string    `gorm:"size:20;unique;not null" json:"code"` // SIMPLE, DAILY, MONTHLY, QUARTERLY, ANNUAL
	Name           string    `gorm:"size:100;not null" json:"name"`
	PeriodsPerYear int       `gorm:"not null" json:"periods_per_year"` // 1=Annual, 4=Quarterly, 12=Monthly, 365=Daily
	Formula        string    `gorm:"size:200" json:"formula"`          // P*(1+r/n)^(nt) or P*(1+rt)
	Description    string    `gorm:"type:text" json:"description"`
	CreatedAt      time.Time `json:"created_at"`
}

// InvestmentPenaltyConfig stores early termination penalty rules (zero hardcoded)
type InvestmentPenaltyConfig struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	InstrumentType string     `gorm:"size:50" json:"instrument_type"`                    // BOND, TREASURY_BILL, MONEY_MARKET, etc.
	MinHoldingDays int        `gorm:"not null" json:"min_holding_days"`                  // E.g., 0-89 days
	MaxHoldingDays int        `gorm:"not null" json:"max_holding_days"`                  // E.g., 89 days
	PenaltyPercent float64    `gorm:"type:numeric(5,4);not null" json:"penalty_percent"` // 0.03 = 3%
	PenaltyType    string     `gorm:"size:20" json:"penalty_type"`                       // PERCENT_PRINCIPAL, PERCENT_INTEREST, FLAT
	Description    string     `gorm:"type:text" json:"description"`
	EffectiveFrom  time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo    *time.Time `json:"effective_to"`
	ApprovalRef    string     `gorm:"size:100" json:"approval_ref"`
	CreatedAt      time.Time  `json:"created_at"`
}

// BusinessCalendar stores holidays and non-business days
type BusinessCalendar struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CalendarCode  string    `gorm:"size:20;not null;index" json:"calendar_code"` // NGN, USD, GBP
	Date          time.Time `gorm:"type:date;not null;index" json:"date"`
	DayType       string    `gorm:"size:20;not null" json:"day_type"` // HOLIDAY, HALF_DAY, WEEKEND
	Description   string    `gorm:"size:200" json:"description"`
	IsRecurring   bool      `gorm:"default:false" json:"is_recurring"` // Annual holidays
	RecurringRule string    `gorm:"size:100" json:"recurring_rule"`    // e.g., "FIRST_MONDAY_OCT"
	CreatedAt     time.Time `json:"created_at"`
}

// ==========================================
// INVESTMENT RATE MODELS
// ==========================================

// InvestmentRate defines a rate type (can have multiple versions over time)
type InvestmentRate struct {
	ID                   uuid.UUID               `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID               `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Code                 string                  `gorm:"size:50;unique;not null" json:"code"` // FGN_BOND_10YR, CBN_MPR, CORP_AAA
	Name                 string                  `gorm:"size:200;not null" json:"name"`
	RateType             string                  `gorm:"size:30;not null" json:"rate_type"` // FIXED, FLOATING, STEP_UP, STEP_DOWN
	BaseRateID           *uuid.UUID              `gorm:"type:uuid" json:"base_rate_id"`     // For floating rates
	BaseRate             *InvestmentRate         `gorm:"foreignKey:BaseRateID" json:"base_rate,omitempty"`
	Spread               float64                 `gorm:"type:numeric(8,6);default:0" json:"spread"` // For floating: rate = base + spread
	CompoundingMethodID  uuid.UUID               `gorm:"type:uuid" json:"compounding_method_id"`
	CompoundingMethod    CompoundingMethod       `gorm:"foreignKey:CompoundingMethodID" json:"compounding_method,omitempty"`
	DayCountConventionID uuid.UUID               `gorm:"type:uuid" json:"day_count_convention_id"`
	DayCountConvention   DayCountConvention      `gorm:"foreignKey:DayCountConventionID" json:"day_count_convention,omitempty"`
	Currency             string                  `gorm:"size:3;default:'NGN'" json:"currency"`
	IsActive             bool                    `gorm:"default:true" json:"is_active"`
	Versions             []InvestmentRateVersion `gorm:"foreignKey:RateID" json:"versions,omitempty"`
	CreatedAt            time.Time               `json:"created_at"`
	UpdatedAt            time.Time               `json:"updated_at"`
}

// InvestmentRateVersion stores immutable rate history (NEVER UPDATE, only INSERT)
type InvestmentRateVersion struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	RateID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"rate_id"`
	Rate            InvestmentRate `gorm:"foreignKey:RateID" json:"rate,omitempty"`
	Value           float64        `gorm:"type:numeric(10,8);not null" json:"value"` // Annual rate as decimal (0.1250 = 12.5%)
	EffectiveFrom   time.Time      `gorm:"not null;index" json:"effective_from"`
	EffectiveTo     *time.Time     `gorm:"index" json:"effective_to"` // NULL = currently active
	ApprovedByID    *uuid.UUID     `gorm:"type:uuid" json:"approved_by_id"`
	ApprovalRef     string         `gorm:"size:100" json:"approval_ref"` // CBN/2024/MPC/12
	ChangeReason    string         `gorm:"type:text" json:"change_reason"`
	PreviousVersion *uuid.UUID     `gorm:"type:uuid" json:"previous_version_id"` // Link to prior version
	CreatedAt       time.Time      `json:"created_at"`
}

// ==========================================
// INVESTMENT TRANSACTION MODELS
// ==========================================

// Investment represents an active investment position
type Investment struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"fund_id"` // Pension fund owning this
	InstrumentID uuid.UUID      `gorm:"type:uuid;not null" json:"instrument_id"` // What was purchased
	RateID       uuid.UUID      `gorm:"type:uuid;not null" json:"rate_id"`
	Rate         InvestmentRate `gorm:"foreignKey:RateID" json:"rate,omitempty"`

	// Timing (all UTC)
	TradeDate      time.Time `gorm:"not null" json:"trade_date"`
	SettlementDate time.Time `gorm:"not null" json:"settlement_date"` // T+2, T+3
	MaturityDate   time.Time `gorm:"not null" json:"maturity_date"`

	// Financials
	FaceValue          float64 `gorm:"type:numeric(18,2);not null" json:"face_value"`
	PurchasePrice      float64 `gorm:"type:numeric(18,2);not null" json:"purchase_price"` // May differ from face (discount/premium)
	CurrentPrincipal   float64 `gorm:"type:numeric(18,2);not null" json:"current_principal"`
	AccruedInterest    float64 `gorm:"type:numeric(18,4);default:0" json:"accrued_interest"`
	CurrentMarketValue float64 `gorm:"type:numeric(18,2)" json:"current_market_value"`

	// Reinvestment Configuration
	ReinvestmentType      string     `gorm:"size:20;default:'ACCUMULATE'" json:"reinvestment_type"` // ACCUMULATE, DISTRIBUTE, ROLLOVER
	ReinvestmentFrequency string     `gorm:"size:20" json:"reinvestment_frequency"`                 // MONTHLY, QUARTERLY, AT_MATURITY
	LastReinvestmentDate  *time.Time `json:"last_reinvestment_date"`
	AutoRollover          bool       `gorm:"default:false" json:"auto_rollover"`

	// Status
	Status            string     `gorm:"size:20;default:'PENDING';index" json:"status"` // PENDING, ACTIVE, MATURED, TERMINATED, ROLLED_OVER
	TerminationDate   *time.Time `json:"termination_date"`
	TerminationReason string     `gorm:"size:200" json:"termination_reason"`
	PenaltyAmount     float64    `gorm:"type:numeric(18,2);default:0" json:"penalty_amount"`
	NetProceeds       float64    `gorm:"type:numeric(18,2)" json:"net_proceeds"`

	// Temporal Workflow
	WorkflowID    string `gorm:"size:100" json:"workflow_id"` // Temporal workflow ID
	WorkflowRunID string `gorm:"size:100" json:"workflow_run_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InvestmentStatus constants
const (
	InvestmentStatusPending    = "PENDING"
	InvestmentStatusActive     = "ACTIVE"
	InvestmentStatusMatured    = "MATURED"
	InvestmentStatusTerminated = "TERMINATED"
	InvestmentStatusRolledOver = "ROLLED_OVER"
	InvestmentStatusError      = "ERROR"     // NEW: Critical failure in processing
	InvestmentStatusSuspended  = "SUSPENDED" // NEW: Manually or automatically paused
)

// InvestmentAccrual is an immutable ledger of daily accruals
type InvestmentAccrual struct {
	ID                uuid.UUID             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InvestmentID      uuid.UUID             `gorm:"type:uuid;not null;index" json:"investment_id"`
	Investment        Investment            `gorm:"foreignKey:InvestmentID" json:"investment,omitempty"`
	AccrualDate       time.Time             `gorm:"type:date;not null;index" json:"accrual_date"`
	RateVersionID     uuid.UUID             `gorm:"type:uuid;not null" json:"rate_version_id"`
	RateVersion       InvestmentRateVersion `gorm:"foreignKey:RateVersionID" json:"rate_version,omitempty"`
	RateApplied       float64               `gorm:"type:numeric(10,8);not null" json:"rate_applied"`
	PrincipalBalance  float64               `gorm:"type:numeric(18,2);not null" json:"principal_balance"`
	DailyAccrual      float64               `gorm:"type:numeric(18,6);not null" json:"daily_accrual"`
	CumulativeAccrual float64               `gorm:"type:numeric(18,4);not null" json:"cumulative_accrual"`
	DayCountFraction  float64               `gorm:"type:numeric(12,10);not null" json:"day_count_fraction"`
	CreatedAt         time.Time             `json:"created_at"`
}

// InvestmentRateChangeEvent logs rate changes with impact analysis
type InvestmentRateChangeEvent struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	RateID             uuid.UUID      `gorm:"type:uuid;not null;index" json:"rate_id"`
	OldVersionID       *uuid.UUID     `gorm:"type:uuid" json:"old_version_id"`
	NewVersionID       uuid.UUID      `gorm:"type:uuid;not null" json:"new_version_id"`
	ChangeType         string         `gorm:"size:20;not null" json:"change_type"` // SCHEDULED, REGULATORY, MARKET, MANUAL
	EffectiveTimestamp time.Time      `gorm:"not null" json:"effective_timestamp"`
	ImpactSummary      datatypes.JSON `gorm:"type:jsonb" json:"impact_summary"` // {"affected_investments": 150, "total_principal": 5000000}
	NotificationSent   bool           `gorm:"default:false" json:"notification_sent"`
	KafkaEventID       string         `gorm:"size:100" json:"kafka_event_id"`
	CreatedAt          time.Time      `json:"created_at"`
}

// ReinvestmentTransaction logs reinvestment events
type ReinvestmentTransaction struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InvestmentID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"investment_id"`
	ReinvestmentDate      time.Time  `gorm:"not null" json:"reinvestment_date"`
	ReinvestmentType      string     `gorm:"size:20;not null" json:"reinvestment_type"`
	InterestAmount        float64    `gorm:"type:numeric(18,4);not null" json:"interest_amount"`
	PrincipalBefore       float64    `gorm:"type:numeric(18,2);not null" json:"principal_before"`
	PrincipalAfter        float64    `gorm:"type:numeric(18,2);not null" json:"principal_after"`
	NewInvestmentID       *uuid.UUID `gorm:"type:uuid" json:"new_investment_id"`       // For ROLLOVER
	DistributionAccountID *uuid.UUID `gorm:"type:uuid" json:"distribution_account_id"` // For DISTRIBUTE
	CreatedAt             time.Time  `json:"created_at"`
}

// InvestmentTermination logs early termination details
type InvestmentTermination struct {
	ID                uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InvestmentID      uuid.UUID  `gorm:"type:uuid;not null;unique" json:"investment_id"`
	TerminationDate   time.Time  `gorm:"not null" json:"termination_date"`
	TerminationReason string     `gorm:"size:200;not null" json:"termination_reason"`
	DaysHeld          int        `gorm:"not null" json:"days_held"`
	DaysRemaining     int        `gorm:"not null" json:"days_remaining"`
	Principal         float64    `gorm:"type:numeric(18,2);not null" json:"principal"`
	AccruedInterest   float64    `gorm:"type:numeric(18,4);not null" json:"accrued_interest"`
	PenaltyConfigID   *uuid.UUID `gorm:"type:uuid" json:"penalty_config_id"` // Reference to config used
	PenaltyPercent    float64    `gorm:"type:numeric(5,4)" json:"penalty_percent"`
	PenaltyAmount     float64    `gorm:"type:numeric(18,2)" json:"penalty_amount"`
	NetProceeds       float64    `gorm:"type:numeric(18,2);not null" json:"net_proceeds"`
	ApprovedByID      *uuid.UUID `gorm:"type:uuid" json:"approved_by_id"`
	ApprovalNotes     string     `gorm:"type:text" json:"approval_notes"`
	CreatedAt         time.Time  `json:"created_at"`
}

// ==========================================
// ERROR TRACKING MODELS
// ==========================================

// InvestmentAccrualError tracks failed accrual attempts for retry and monitoring
type InvestmentAccrualError struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InvestmentID uuid.UUID  `gorm:"type:uuid;not null;index" json:"investment_id"`
	Investment   Investment `gorm:"foreignKey:InvestmentID" json:"investment,omitempty"`
	AccrualDate  time.Time  `gorm:"type:date;not null;index" json:"accrual_date"`
	ErrorType    string     `gorm:"size:50;not null;index" json:"error_type"` // RATE_NOT_FOUND, DB_ERROR, CALCULATION_ERROR, TIMEOUT
	ErrorCode    string     `gorm:"size:20" json:"error_code"`
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	StackTrace   string     `gorm:"type:text" json:"stack_trace,omitempty"`
	RetryCount   int        `gorm:"default:0" json:"retry_count"`
	MaxRetries   int        `gorm:"default:3" json:"max_retries"`
	LastRetryAt  *time.Time `json:"last_retry_at,omitempty"`
	Status       string     `gorm:"size:20;default:'PENDING';index" json:"status"` // PENDING, RETRYING, RESOLVED, ESCALATED
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy   *uuid.UUID `gorm:"type:uuid" json:"resolved_by,omitempty"`
	Resolution   string     `gorm:"type:text" json:"resolution,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// InvestmentAccrualErrorStatus constants
const (
	AccrualErrorPending   = "PENDING"
	AccrualErrorRetrying  = "RETRYING"
	AccrualErrorResolved  = "RESOLVED"
	AccrualErrorEscalated = "ESCALATED"
)

// InvestmentAccrualErrorType constants
const (
	AccrualErrorRateNotFound = "RATE_NOT_FOUND"
	AccrualErrorDBError      = "DB_ERROR"
	AccrualErrorCalculation  = "CALCULATION_ERROR"
	AccrualErrorTimeout      = "TIMEOUT"
	AccrualErrorInvalidState = "INVALID_STATE"
	AccrualErrorMissingData  = "MISSING_DATA"
)
