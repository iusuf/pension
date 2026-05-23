package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// INVESTMENT COMPLIANCE TRACKING
// PRA 2014 Part XII (Sections 85-91)
// ==========================================

// PensionInvestmentCheck logs compliance checks for investments
type PensionInvestmentCheck struct {
	ID       uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"fund_id"`
	TradeID  *uuid.UUID `gorm:"type:uuid;index" json:"trade_id,omitempty"` // Optional link to trade

	// Check Type (maps to OPA policy check_type)
	CheckType  string `gorm:"size:50;not null" json:"check_type"` // investment_objectives, investment_category, offshore_investment, etc.
	PolicyFile string `gorm:"size:100" json:"policy_file"`        // e.g., pra_part_xii.rego
	SectionRef string `gorm:"size:50" json:"section_ref"`         // e.g., Section 88a

	// Instrument/Investment Details
	InstrumentID     *uuid.UUID `gorm:"type:uuid" json:"instrument_id,omitempty"`
	InstrumentSymbol string     `gorm:"size:50" json:"instrument_symbol"`
	Category         string     `gorm:"size:50" json:"category"` // FGN_SECURITIES, CORPORATE_BONDS, etc.
	MarketValue      float64    `gorm:"type:numeric(18,2)" json:"market_value"`

	// Result
	IsCompliant bool   `gorm:"default:true" json:"is_compliant"`
	Violations  string `gorm:"type:text" json:"violations,omitempty"` // JSON array of violation messages

	// Metadata
	CheckedAt time.Time `json:"checked_at"`
	CheckedBy string    `gorm:"size:100" json:"checked_by"` // System, UserID, etc.

	CreatedAt time.Time `json:"created_at"`
}

// TableName for PensionInvestmentCheck
func (PensionInvestmentCheck) TableName() string {
	return "pension_investment_checks"
}

// PensionRestrictedParty tracks entities prohibited from pension fund transactions
type PensionRestrictedParty struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PFAID    uuid.UUID `gorm:"type:uuid;not null;index" json:"pfa_id"` // PFA this applies to

	// Party Details
	PartyType    string `gorm:"size:30;not null" json:"party_type"` // SELF, SHAREHOLDER, DIRECTOR, AFFILIATE, etc.
	EntityName   string `gorm:"size:200;not null" json:"entity_name"`
	EntityID     string `gorm:"size:100" json:"entity_id"`    // External ID (e.g., RC Number)
	Relationship string `gorm:"size:100" json:"relationship"` // Specific relationship description

	// Validity
	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	// Section Reference
	SectionRef string `gorm:"size:50" json:"section_ref"` // e.g., Section 88, Section 89

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionRestrictedParty
func (PensionRestrictedParty) TableName() string {
	return "pension_restricted_parties"
}

// PensionInvestmentPenalty tracks Section 91 penalties
type PensionInvestmentPenalty struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PFAID    uuid.UUID `gorm:"type:uuid;not null" json:"pfa_id"`

	// Violation Details
	ViolationType    string    `gorm:"size:50" json:"violation_type"` // NON_COMPLIANCE, RESTRICTED_INVESTMENT
	ViolationDate    time.Time `json:"violation_date"`
	DetectedDate     time.Time `json:"detected_date"`
	SectionRef       string    `gorm:"size:50" json:"section_ref"` // Section 91
	ViolationDetails string    `gorm:"type:text" json:"violation_details"`

	// Investment that caused violation
	InstrumentID     *uuid.UUID `gorm:"type:uuid" json:"instrument_id,omitempty"`
	InstrumentSymbol string     `gorm:"size:50" json:"instrument_symbol"`
	InvestmentAmount float64    `gorm:"type:numeric(18,2)" json:"investment_amount"`

	// Penalty Calculation (Section 91)
	DaysInViolation int     `json:"days_in_violation"`
	DailyPenalty    float64 `gorm:"type:numeric(18,2);default:500000" json:"daily_penalty"` // Min N500,000
	TotalPenalty    float64 `gorm:"type:numeric(18,2)" json:"total_penalty"`

	// Profit/Loss Adjustment (Section 91)
	InvestmentProfit float64 `gorm:"type:numeric(18,2)" json:"investment_profit"`
	InvestmentLoss   float64 `gorm:"type:numeric(18,2)" json:"investment_loss"`
	ProfitForfeited  bool    `json:"profit_forfeited"` // Forfeit to beneficiaries
	LossRecovered    bool    `json:"loss_recovered"`   // PFA made up for loss
	RecoveryAmount   float64 `gorm:"type:numeric(18,2)" json:"recovery_amount"`

	// Status
	Status       string     `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, ASSESSED, PAID, WAIVED
	PaidAt       *time.Time `json:"paid_at,omitempty"`
	PaidAmount   float64    `gorm:"type:numeric(18,2)" json:"paid_amount"`
	WaivedReason string     `gorm:"type:text" json:"waived_reason,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionInvestmentPenalty
func (PensionInvestmentPenalty) TableName() string {
	return "pension_investment_penalties"
}

// PensionMortgageEquity tracks Section 89(2) mortgage equity withdrawals
type PensionMortgageEquity struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ContributorID uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`
	RSAAccountID  uuid.UUID `gorm:"type:uuid;not null" json:"rsa_account_id"`

	// Application Details
	ApplicationDate time.Time `json:"application_date"`
	PropertyAddress string    `gorm:"type:text" json:"property_address"`
	PropertyValue   float64   `gorm:"type:numeric(18,2)" json:"property_value"`
	MortgageAmount  float64   `gorm:"type:numeric(18,2)" json:"mortgage_amount"`
	LenderName      string    `gorm:"size:200" json:"lender_name"`

	// RSA Details at Application
	RSABalance       float64 `gorm:"type:numeric(18,2)" json:"rsa_balance"`
	RequestedEquity  float64 `gorm:"type:numeric(18,2)" json:"requested_equity"`
	EquityPercentage float64 `gorm:"type:numeric(5,2)" json:"equity_percentage"` // Max 25%

	// Approval (Section 89.2 requires PenCom approval)
	Status            string     `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED, DISBURSED
	PenComApprovalRef string     `gorm:"size:100" json:"pencom_approval_ref"`
	ApprovedAmount    float64    `gorm:"type:numeric(18,2)" json:"approved_amount"`
	ApprovedAt        *time.Time `json:"approved_at,omitempty"`
	ApprovedBy        *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	RejectionReason   string     `gorm:"type:text" json:"rejection_reason,omitempty"`

	// Disbursement
	DisbursedAt      *time.Time `json:"disbursed_at,omitempty"`
	DisbursedTo      string     `gorm:"size:200" json:"disbursed_to"` // Lender name
	DisbursedAccount string     `gorm:"size:50" json:"disbursed_account"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionMortgageEquity
func (PensionMortgageEquity) TableName() string {
	return "pension_mortgage_equities"
}

// PensionDueDiligence tracks Section 90(2) due diligence requirements
type PensionDueDiligence struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`
	FundID       uuid.UUID `gorm:"type:uuid;not null;index" json:"fund_id"`

	// Due Diligence Requirements (Section 90.2)
	ResearchCompleted bool       `json:"research_completed"`
	ResearchDate      *time.Time `json:"research_date,omitempty"`
	ResearchNotes     string     `gorm:"type:text" json:"research_notes"`

	RiskAssessmentDone bool       `json:"risk_assessment_done"`
	RiskAssessmentDate *time.Time `json:"risk_assessment_date,omitempty"`
	RiskLevel          string     `gorm:"size:20" json:"risk_level"` // LOW, MEDIUM, HIGH
	RiskNotes          string     `gorm:"type:text" json:"risk_notes"`

	// SEC Rating Utilization (Section 90.2)
	SECRatingUtilized  bool       `json:"sec_rating_utilized"`
	RatingAgencyName   string     `gorm:"size:100" json:"rating_agency_name"`
	RatingAgencySECReg string     `gorm:"size:50" json:"rating_agency_sec_reg"` // SEC registration number
	RatingGrade        string     `gorm:"size:10" json:"rating_grade"`
	RatingDate         *time.Time `json:"rating_date,omitempty"`

	// Overall Approval
	IsApproved    bool       `json:"is_approved"`
	ApprovalDate  *time.Time `json:"approval_date,omitempty"`
	ApprovedBy    *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovalNotes string     `gorm:"type:text" json:"approval_notes"`

	// ISC Committee Reference (Section 78)
	ISCMeetingRef string `gorm:"size:100" json:"isc_meeting_ref"` // Investment Strategy Committee

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionDueDiligence
func (PensionDueDiligence) TableName() string {
	return "pension_due_diligences"
}
