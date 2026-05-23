package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// BOND ACCRUAL TRACKING
// ==========================================

// PensionBondAccrual tracks accrued interest on bond holdings for NAV calculation
type PensionBondAccrual struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	HoldingID    uuid.UUID `gorm:"type:uuid;not null;index" json:"holding_id"` // FK to PensionPortfolioHolding
	InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`

	FaceValue       float64 `gorm:"type:numeric(18,2)" json:"face_value"`
	CouponRate      float64 `gorm:"type:numeric(6,4)" json:"coupon_rate"`             // e.g., 0.1250 = 12.50%
	CouponFrequency int     `json:"coupon_frequency"`                                 // 1=Annual, 2=Semi-Annual, 4=Quarterly
	DayCountBasis   string  `gorm:"size:20;default:'ACT/365'" json:"day_count_basis"` // ACT/360, ACT/365, 30/360

	LastCouponDate time.Time `json:"last_coupon_date"`
	NextCouponDate time.Time `json:"next_coupon_date"`
	AccruedDays    int       `json:"accrued_days"`
	AccruedAmount  float64   `gorm:"type:numeric(18,4)" json:"accrued_amount"`

	CalculatedAt time.Time `json:"calculated_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName for PensionBondAccrual
func (PensionBondAccrual) TableName() string {
	return "pension_bond_accruals"
}

// ==========================================
// RATING CHANGE MONITORING
// ==========================================

// PensionRatingChange tracks historical rating changes for remediation monitoring
type PensionRatingChange struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	InstrumentID   uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`
	RatingAgencyID uuid.UUID `gorm:"type:uuid;not null" json:"rating_agency_id"`

	PreviousRating string    `gorm:"size:10" json:"previous_rating"` // AAA, AA+, etc.
	NewRating      string    `gorm:"size:10" json:"new_rating"`
	ChangeDate     time.Time `json:"change_date"`
	ChangeType     string    `gorm:"size:20" json:"change_type"` // UPGRADE, DOWNGRADE, AFFIRM, WITHDRAWAL

	// Compliance (Section 10.5)
	TriggersRemediation bool       `json:"triggers_remediation"`
	RemediationDeadline *time.Time `json:"remediation_deadline,omitempty"`                           // 90 days from change
	RemediationStatus   string     `gorm:"size:20;default:'NOT_REQUIRED'" json:"remediation_status"` // NOT_REQUIRED, PENDING, IN_PROGRESS, COMPLETED, WAIVED

	Notes     string    `gorm:"type:text" json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionRatingChange
func (PensionRatingChange) TableName() string {
	return "pension_rating_changes"
}

// ==========================================
// PFA TRANSFER (RECAPTURE)
// ==========================================

// PensionRecaptureRequest represents a PFA-to-PFA RSA transfer request
type PensionRecaptureRequest struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"` // Destination PFA Tenant
	ContributorID uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`

	FromPFACode string `gorm:"size:20;not null" json:"from_pfa_code"` // Source PFA code
	ToPFACode   string `gorm:"size:20;not null" json:"to_pfa_code"`   // Destination PFA code

	RequestDate time.Time `json:"request_date"`
	Status      string    `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED, PROCESSING, COMPLETED, CANCELLED

	// Validation Checks
	MinContribMonths  int        `json:"min_contrib_months"` // Must have 6+ months at current PFA
	LastTransferDate  *time.Time `json:"last_transfer_date"` // Cannot transfer within 1 year of previous
	EligibilityPassed bool       `json:"eligibility_passed"`
	RejectionReason   string     `gorm:"type:text" json:"rejection_reason,omitempty"`

	// Transfer Details (populated after approval)
	TransferValue       float64   `gorm:"type:numeric(18,2)" json:"transfer_value"`
	UnitsTransferred    float64   `gorm:"type:numeric(18,4)" json:"units_transferred"`
	UnitPriceAtTransfer float64   `gorm:"type:numeric(10,4)" json:"unit_price_at_transfer"`
	ValueDate           time.Time `json:"value_date"`

	// Workflow
	ApprovedBy  *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionRecaptureRequest
func (PensionRecaptureRequest) TableName() string {
	return "pension_recapture_requests"
}

// ==========================================
// FOREX HEDGING
// ==========================================

// PensionForexHedge represents a currency hedge position for offshore investments
type PensionForexHedge struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID   uuid.UUID `gorm:"type:uuid;not null;index" json:"fund_id"`

	HedgeType     string `gorm:"size:20" json:"hedge_type"`    // FORWARD, OPTION, SWAP
	BaseCurrency  string `gorm:"size:3" json:"base_currency"`  // NGN
	QuoteCurrency string `gorm:"size:3" json:"quote_currency"` // USD, GBP, EUR

	NotionalAmount      float64 `gorm:"type:numeric(18,2)" json:"notional_amount"`
	ContractRate        float64 `gorm:"type:numeric(10,6)" json:"contract_rate"` // Locked exchange rate
	SpotRateAtInception float64 `gorm:"type:numeric(10,6)" json:"spot_rate_at_inception"`

	TradeDate      time.Time  `json:"trade_date"`
	MaturityDate   time.Time  `json:"maturity_date"`
	SettlementDate *time.Time `json:"settlement_date,omitempty"`

	CounterpartyName   string `gorm:"size:200" json:"counterparty_name"`
	CounterpartyRating string `gorm:"size:10" json:"counterparty_rating"` // Min 'A' required

	Status      string    `gorm:"size:20;default:'ACTIVE'" json:"status"` // ACTIVE, MATURED, CANCELLED, EXERCISED
	MTMValue    float64   `gorm:"type:numeric(18,2)" json:"mtm_value"`    // Mark-to-market
	LastMTMDate time.Time `json:"last_mtm_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionForexHedge
func (PensionForexHedge) TableName() string {
	return "pension_forex_hedges"
}

// ==========================================
// PENCOM XML SUBMISSIONS
// ==========================================

// PenComSubmission tracks XML submissions to PenCom
type PenComSubmission struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	SubmissionType string `gorm:"size:50" json:"submission_type"` // RMAR, RMDS, MPR, ANNUAL_RETURN, QUARTERLY_RETURN
	ReportPeriod   string `gorm:"size:20" json:"report_period"`   // 2024-Q1, 2024-12
	Version        int    `gorm:"default:1" json:"version"`

	XMLContent  string `gorm:"type:text" json:"xml_content,omitempty"` // Generated XML
	XMLFilePath string `gorm:"size:500" json:"xml_file_path"`          // Path in storage

	Status           string `gorm:"size:20;default:'DRAFT'" json:"status"`        // DRAFT, VALIDATED, SUBMITTED, ACCEPTED, REJECTED
	ValidationErrors string `gorm:"type:text" json:"validation_errors,omitempty"` // JSON array of errors

	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
	SubmittedBy     *uuid.UUID `gorm:"type:uuid" json:"submitted_by,omitempty"`
	PenComReference string     `gorm:"size:100" json:"pencom_reference,omitempty"` // Reference from PenCom after submission

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PenComSubmission
func (PenComSubmission) TableName() string {
	return "pencom_submissions"
}

// PenComXMLTemplate stores XML schema templates for regulatory reports
type PenComXMLTemplate struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TemplateCode string    `gorm:"size:50;uniqueIndex" json:"template_code"` // RMAR_V1, RMDS_V2
	TemplateName string    `gorm:"size:200" json:"template_name"`
	Description  string    `gorm:"type:text" json:"description"`

	TemplateXSD string `gorm:"type:text" json:"template_xsd,omitempty"` // XSD schema
	SampleXML   string `gorm:"type:text" json:"sample_xml,omitempty"`   // Sample output

	Version       string     `gorm:"size:20" json:"version"`
	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PenComXMLTemplate
func (PenComXMLTemplate) TableName() string {
	return "pencom_xml_templates"
}
