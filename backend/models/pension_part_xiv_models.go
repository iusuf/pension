package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PART XIV: OFFENCES, PENALTIES AND ENFORCEMENT
// PRA 2014 Sections 99-105
// ==========================================

// PensionOffence tracks committed offences (Sections 99-104)
type PensionOffence struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Offender Details
	OffenderID   uuid.UUID `gorm:"type:uuid;not null;index" json:"offender_id"`
	OffenderType string    `gorm:"size:50;not null" json:"offender_type"` // PFA, PFC, DIRECTOR, OFFICER, INDIVIDUAL
	OffenderName string    `gorm:"size:200" json:"offender_name"`

	// Offence Details
	OffenceType        string    `gorm:"size:50;not null" json:"offence_type"` // MISAPPROPRIATION, CUSTODIAN_CONTRAVENTION, REFUSAL_INFO, GENERAL
	OffenceDescription string    `gorm:"type:text" json:"offence_description"`
	SectionRef         string    `gorm:"size:50" json:"section_ref"` // e.g., Section 100(1)
	CommittedAt        time.Time `json:"committed_at"`
	DetectedAt         time.Time `json:"detected_at"`

	// Financials (if applicable)
	MisappropriatedAmount float64 `gorm:"type:numeric(18,2)" json:"misappropriated_amount,omitempty"`

	// Penalty Calculation
	StatutoryPenalty   float64 `gorm:"type:numeric(18,2)" json:"statutory_penalty"`    // Calculated based on Act
	ImposedPenalty     float64 `gorm:"type:numeric(18,2)" json:"imposed_penalty"`      // Actual penalty imposed
	AdditionalSanction string  `gorm:"type:text" json:"additional_sanction,omitempty"` // Section 102
	ImprisonmentTerm   string  `gorm:"size:100" json:"imprisonment_term,omitempty"`    // e.g., "10 years"

	// Status
	Status           string     `gorm:"size:30;default:'INVESTIGATION'" json:"status"` // INVESTIGATION, CHARGED, CONVICTED, ACQUITTED, COMPOUNDED
	ResolutionDate   *time.Time `json:"resolution_date,omitempty"`
	ResolutionNotes  string     `gorm:"type:text" json:"resolution_notes,omitempty"`
	PaymentStatus    string     `gorm:"size:30;default:'UNPAID'" json:"payment_status"` // UNPAID, PARTIAL, PAID
	PaidAmount       float64    `gorm:"type:numeric(18,2)" json:"paid_amount"`
	ForfeitureStatus string     `gorm:"size:30" json:"forfeiture_status,omitempty"` // PENDING, SEIZED, FORFEITED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Prosecution *PensionProsecution `gorm:"foreignKey:OffenceID" json:"prosecution,omitempty"`
}

// TableName for PensionOffence
func (PensionOffence) TableName() string {
	return "pension_offences"
}

// PensionProsecution tracks legal proceedings (Section 105)
type PensionProsecution struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OffenceID uuid.UUID `gorm:"type:uuid;not null;index" json:"offence_id"`

	// Case Details
	CaseNumber string    `gorm:"size:100" json:"case_number"`
	CourtName  string    `gorm:"size:200" json:"court_name"` // e.g., Federal High Court
	CourtType  string    `gorm:"size:100" json:"court_type"` // HIGH_COURT, INDUSTRIAL_COURT
	JudgeName  string    `gorm:"size:200" json:"judge_name"`
	FiledDate  time.Time `json:"filed_date"`

	// Parties
	Prosecutor     string `gorm:"size:200" json:"prosecutor"` // Attorney-General or Authorized Officer
	DefenseCounsel string `gorm:"size:200" json:"defense_counsel"`

	// Outcome
	Verdict      string     `gorm:"size:50" json:"verdict"` // GUILTY, NOT_GUILTY, DISMISSED
	Sentence     string     `gorm:"type:text" json:"sentence"`
	JudgmentDate *time.Time `json:"judgment_date,omitempty"`
	AppealStatus string     `gorm:"size:50" json:"appeal_status"` // NONE, FILED, ONGOING, CONCLUDED

	// Corporate Veil (Section 105.4.b)
	VeilLifted      bool   `json:"veil_lifted"`                                 // Was corporate veil lifted to reveal members?
	RevealedMembers string `gorm:"type:text" json:"revealed_members,omitempty"` // JSON array of revealed members

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionProsecution
func (PensionProsecution) TableName() string {
	return "pension_prosecutions"
}

// PensionOffender tracks repeat offenders (Individuals or Corporates)
type PensionOffender struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	Name       string `gorm:"size:200;not null" json:"name"`
	Type       string `gorm:"size:50;not null" json:"type"` // INDIVIDUAL, CORPORATE
	Identifier string `gorm:"size:100" json:"identifier"`   // NIN, RC Number, Staff ID

	// History
	TotalOffences int     `gorm:"default:0" json:"total_offences"`
	TotalFines    float64 `gorm:"type:numeric(18,2)" json:"total_fines"`
	RiskProfile   string  `gorm:"size:50;default:'LOW'" json:"risk_profile"` // LOW, MEDIUM, HIGH, BLACKLISTED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionOffender
func (PensionOffender) TableName() string {
	return "pension_offenders"
}

// Offence Types
const (
	OffenceGeneral                = "GENERAL"                 // Section 99
	OffenceMisappropriation       = "MISAPPROPRIATION"        // Section 100
	OffenceCustodianContravention = "CUSTODIAN_CONTRAVENTION" // Section 101
	OffenceRefusalInfo            = "REFUSAL_INFO"            // Section 104
	OffenceFalseInfo              = "FALSE_INFO"              // Section 104
	OffenceReimbursement          = "REIMBURSEMENT"           // Section 99(4)
)
