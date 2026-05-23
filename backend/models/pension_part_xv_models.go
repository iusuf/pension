package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PART XV: MISCELLANEOUS
// PRA 2014 Sections 106-117
// ==========================================

// PensionDispute tracks grievances (Section 106)
type PensionDispute struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Parties
	ComplainantID   uuid.UUID `gorm:"type:uuid;not null;index" json:"complainant_id"`
	ComplainantType string    `gorm:"size:50;not null" json:"complainant_type"` // EMPLOYEE, BENEFICIARY, EMPLOYER
	RespondentID    uuid.UUID `gorm:"type:uuid;not null;index" json:"respondent_id"`
	RespondentType  string    `gorm:"size:50;not null" json:"respondent_type"` // PFA, EMPLOYER

	// Dispute Details
	Category    string    `gorm:"size:50;not null" json:"category"` // NON_REMITTANCE, NON_PAYMENT, DELAYED_PAYMENT, STATEMENT_ERROR
	Subject     string    `gorm:"size:200;not null" json:"subject"`
	Description string    `gorm:"type:text;not null" json:"description"`
	FiledDate   time.Time `json:"filed_date"`

	// Commission Review (Section 106.1)
	Status         string     `gorm:"size:30;default:'PENDING'" json:"status"` // PENDING, UNDER_REVIEW, RESOLVED, ESCALATED, DISMISSED
	ReviewDate     *time.Time `json:"review_date,omitempty"`
	ReviewDecision string     `gorm:"type:text" json:"review_decision,omitempty"`
	ReviewedBy     *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`

	// Resolution
	ResolutionDate *time.Time `json:"resolution_date,omitempty"`
	ResolutionType string     `gorm:"size:50" json:"resolution_type,omitempty"` // SETTLEMENT, ENFORCEMENT_ORDER, DISMISSAL

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Arbitration *ArbitrationCase `gorm:"foreignKey:DisputeID" json:"arbitration,omitempty"`
}

// TableName for PensionDispute
func (PensionDispute) TableName() string {
	return "pension_disputes"
}

// ArbitrationCase tracks escalation to arbitration (Section 107)
type ArbitrationCase struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DisputeID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"dispute_id"`

	// Arbitration Details
	ArbitrationBody string    `gorm:"size:100;default:'Arbitration and Conciliation Act'" json:"arbitration_body"`
	ReferredDate    time.Time `json:"referred_date"`

	// Arbitrators
	ArbitratorName string `gorm:"size:200" json:"arbitrator_name"`
	Venue          string `gorm:"size:200" json:"venue"`

	// Outcome (Section 107.3 - Binding)
	AwardDate    *time.Time `json:"award_date,omitempty"`
	AwardDetails string     `gorm:"type:text" json:"award_details,omitempty"`
	EnforcedDate *time.Time `json:"enforced_date,omitempty"` // By court of competent jurisdiction

	// Status
	Status string `gorm:"size:30;default:'ONGOING'" json:"status"` // ONGOING, CONCLUDED, APPEALED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for ArbitrationCase
func (ArbitrationCase) TableName() string {
	return "arbitration_cases"
}

// ConfidentialityViolation tracks unauthorized disclosures (Section 113)
type ConfidentialityViolation struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Violator
	ViolatorID   uuid.UUID `gorm:"type:uuid;not null;index" json:"violator_id"`
	ViolatorType string    `gorm:"size:50;not null" json:"violator_type"` // PFA_STAFF, PFC_STAFF, BOARD_MEMBER

	// Violation
	ViolationDate       time.Time `json:"violation_date"`
	InfoDisclosed       string    `gorm:"type:text" json:"info_disclosed"` // Description of info
	Recipient           string    `gorm:"size:200" json:"recipient"`
	WasLegalRequirement bool      `gorm:"default:false" json:"was_legal_requirement"` // e.g. Court Order (Section 114.2)

	// Penalty (Section 113.5)
	PenaltyAmount    float64 `gorm:"type:numeric(18,2);default:10000000" json:"penalty_amount"` // N10m
	ImprisonmentTerm string  `gorm:"size:50;default:'5 years'" json:"imprisonment_term"`

	Status string `gorm:"size:30;default:'INVESTIGATION'" json:"status"` // INVESTIGATION, CONFIRMED, CLEARED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for ConfidentialityViolation
func (ConfidentialityViolation) TableName() string {
	return "confidentiality_violations"
}

// ==========================================
// LEGAL SUITS (Sections 108-111)
// GAP 4 FIX
// ==========================================

// PreActionNotice tracks notices of intention to sue (Section 109)
type PreActionNotice struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Plaintiff
	PlaintiffName    string `gorm:"size:200;not null" json:"plaintiff_name"`
	PlaintiffAddress string `gorm:"type:text;not null" json:"plaintiff_address"`
	AgentName        string `gorm:"size:200" json:"agent_name"`

	// Claim Details (Section 109.2)
	CauseOfAction string    `gorm:"type:text;not null" json:"cause_of_action"`
	ClaimDetails  string    `gorm:"type:text;not null" json:"claim_details"`
	ReliefSought  string    `gorm:"type:text;not null" json:"relief_sought"`
	NoticeDate    time.Time `json:"notice_date"` // Date served on Commission

	// Validation
	IsValidNotice bool `gorm:"default:false" json:"is_valid_notice"` // meets Sec 109 reqs

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PreActionNotice
func (PreActionNotice) TableName() string {
	return "pre_action_notices"
}

// CommissionLegalCase tracks suits against the Commission (Section 108)
type CommissionLegalCase struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Reference to Pre-Action Notice
	PreActionNoticeID uuid.UUID `gorm:"type:uuid;not null;index" json:"pre_action_notice_id"`

	// Case Details
	CaseNumber string    `gorm:"size:100;unique" json:"case_number"`
	CourtName  string    `gorm:"size:200" json:"court_name"`
	FilingDate time.Time `json:"filing_date"`
	CauseDate  time.Time `json:"cause_date"` // Date of act/neglect complained of

	// Statutory Validations
	IsBarredByStatute  bool   `gorm:"default:false" json:"is_barred_by_statute"` // Section 108 (3 months)
	IsPrematureFiling  bool   `gorm:"default:false" json:"is_premature_filing"`  // Section 109 (1 month notice)
	ValidationDecision string `gorm:"type:text" json:"validation_decision"`

	Status string `gorm:"size:30;default:'ACTIVE'" json:"status"` // ACTIVE, DISMISSED, JUDGMENT

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for CommissionLegalCase
func (CommissionLegalCase) TableName() string {
	return "commission_legal_cases"
}
