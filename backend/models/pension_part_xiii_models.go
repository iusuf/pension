package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PART XIII: SUPERVISION AND EXAMINATION
// PRA 2014 Sections 92-98
// ==========================================

// PensionExamination tracks scheduled and completed examinations (Section 92)
type PensionExamination struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Target Entity
	EntityID   uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"`
	EntityType string    `gorm:"size:30;not null" json:"entity_type"` // PFA, PFC, PTAD, FCT_PTAD, EMPLOYER

	// Examination Details
	ExaminationType string `gorm:"size:30;not null" json:"examination_type"` // ROUTINE, SPECIAL, INVESTIGATION
	Scope           string `gorm:"type:text" json:"scope"`                   // Areas to be examined
	Year            int    `gorm:"not null" json:"year"`                     // Examination year

	// Authorization (Section 92)
	AuthorizedBy      uuid.UUID `gorm:"type:uuid" json:"authorized_by"`
	AuthorizationRef  string    `gorm:"size:100" json:"authorization_ref"`
	AuthorizationDate time.Time `json:"authorization_date"`

	// Schedule
	ScheduledStartDate time.Time  `json:"scheduled_start_date"`
	ScheduledEndDate   time.Time  `json:"scheduled_end_date"`
	ActualStartDate    *time.Time `json:"actual_start_date,omitempty"`
	ActualEndDate      *time.Time `json:"actual_end_date,omitempty"`

	// Status
	Status string `gorm:"size:30;default:'SCHEDULED'" json:"status"` // SCHEDULED, IN_PROGRESS, COMPLETED, CANCELLED

	// Findings Summary
	TotalFindings    int `gorm:"default:0" json:"total_findings"`
	CriticalFindings int `gorm:"default:0" json:"critical_findings"`
	HighFindings     int `gorm:"default:0" json:"high_findings"`
	MediumFindings   int `gorm:"default:0" json:"medium_findings"`
	LowFindings      int `gorm:"default:0" json:"low_findings"`

	// Report (Section 95)
	ReportPath       string     `gorm:"size:500" json:"report_path"`
	ReportDate       *time.Time `json:"report_date,omitempty"`
	ReportSentAt     *time.Time `json:"report_sent_at,omitempty"`
	ResponseDeadline *time.Time `json:"response_deadline,omitempty"` // 30 days from report sent

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Assignments []ExaminationAssignment `gorm:"foreignKey:ExaminationID" json:"assignments,omitempty"`
	Findings    []ExaminationFinding    `gorm:"foreignKey:ExaminationID" json:"findings,omitempty"`
}

// TableName for PensionExamination
func (PensionExamination) TableName() string {
	return "pension_examinations"
}

// PensionExaminer tracks appointed examiners (Section 93)
type PensionExaminer struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Examiner Details
	UserID       *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"` // If staff
	Name         string     `gorm:"size:200;not null" json:"name"`
	Email        string     `gorm:"size:100" json:"email"`
	Phone        string     `gorm:"size:50" json:"phone"`
	ExaminerType string     `gorm:"size:30;not null" json:"examiner_type"` // STAFF, AGENT, EXTERNAL
	Organization string     `gorm:"size:200" json:"organization"`          // For external examiners

	// Qualifications
	Qualifications   string `gorm:"type:text" json:"qualifications"`
	ProfessionalCert string `gorm:"size:100" json:"professional_cert"` // e.g., ICAN, CFA
	LicenseNumber    string `gorm:"size:50" json:"license_number"`
	YearsExperience  int    `json:"years_experience"`

	// Specializations
	CanExaminePFA        bool `gorm:"default:true" json:"can_examine_pfa"`
	CanExaminePFC        bool `gorm:"default:true" json:"can_examine_pfc"`
	CanExamineInvestment bool `gorm:"default:false" json:"can_examine_investment"`
	CanExamineIT         bool `gorm:"default:false" json:"can_examine_it"`

	// Appointment (Section 93)
	AppointmentDate   time.Time  `json:"appointment_date"`
	AppointmentRef    string     `gorm:"size:100" json:"appointment_ref"`
	TerminationDate   *time.Time `json:"termination_date,omitempty"`
	TerminationReason string     `gorm:"size:200" json:"termination_reason,omitempty"`

	IsActive bool `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionExaminer
func (PensionExaminer) TableName() string {
	return "pension_examiners"
}

// ExaminationAssignment links examiners to examinations
type ExaminationAssignment struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ExaminationID uuid.UUID `gorm:"type:uuid;not null;index" json:"examination_id"`
	ExaminerID    uuid.UUID `gorm:"type:uuid;not null;index" json:"examiner_id"`

	// Role
	Role string `gorm:"size:30;not null" json:"role"` // LEAD, MEMBER, OBSERVER, SPECIALIST

	// Assignment
	AssignedAt  time.Time  `json:"assigned_at"`
	AssignedBy  uuid.UUID  `gorm:"type:uuid" json:"assigned_by"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Areas of responsibility
	AssignedAreas string `gorm:"type:text" json:"assigned_areas,omitempty"`

	CreatedAt time.Time `json:"created_at"`

	// Relations
	Examiner    PensionExaminer    `gorm:"foreignKey:ExaminerID" json:"examiner,omitempty"`
	Examination PensionExamination `gorm:"foreignKey:ExaminationID" json:"examination,omitempty"`
}

// TableName for ExaminationAssignment
func (ExaminationAssignment) TableName() string {
	return "examination_assignments"
}

// ExaminationFinding tracks individual findings from examinations (Section 94-95)
type ExaminationFinding struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ExaminationID uuid.UUID `gorm:"type:uuid;not null;index" json:"examination_id"`
	ExaminerID    uuid.UUID `gorm:"type:uuid" json:"examiner_id"` // Who found it

	// Finding Details
	FindingType string `gorm:"size:30;not null" json:"finding_type"` // OBSERVATION, VIOLATION, RECOMMENDATION
	Severity    string `gorm:"size:20;not null" json:"severity"`     // LOW, MEDIUM, HIGH, CRITICAL
	Category    string `gorm:"size:50" json:"category"`              // COMPLIANCE, INVESTMENT, OPERATIONS, IT, GOVERNANCE

	// Description
	Title        string `gorm:"size:200;not null" json:"title"`
	Description  string `gorm:"type:text;not null" json:"description"`
	Evidence     string `gorm:"type:text" json:"evidence"`
	EvidencePath string `gorm:"size:500" json:"evidence_path"` // Document/screenshot

	// Regulatory Reference
	SectionRef    string `gorm:"size:50" json:"section_ref"`     // e.g., Section 88(a)
	RegulationRef string `gorm:"size:100" json:"regulation_ref"` // Specific regulation

	// Recommendation
	Recommendation string `gorm:"type:text" json:"recommendation"`

	// Response (Section 95.2 - 30 days)
	ResponseDeadline *time.Time `json:"response_deadline,omitempty"`
	ResponseStatus   string     `gorm:"size:20;default:'PENDING'" json:"response_status"` // PENDING, SUBMITTED, ACCEPTED, REJECTED

	// Impact
	FinancialImpact float64 `gorm:"type:numeric(18,2)" json:"financial_impact,omitempty"`
	RiskLevel       string  `gorm:"size:20" json:"risk_level,omitempty"`

	FoundAt   time.Time `json:"found_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Responses []ExaminationResponse `gorm:"foreignKey:FindingID" json:"responses,omitempty"`
}

// TableName for ExaminationFinding
func (ExaminationFinding) TableName() string {
	return "examination_findings"
}

// ExaminationResponse tracks entity's response to findings (Section 95.2)
type ExaminationResponse struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FindingID     uuid.UUID `gorm:"type:uuid;not null;index" json:"finding_id"`
	ExaminationID uuid.UUID `gorm:"type:uuid;not null;index" json:"examination_id"`

	// Response
	ResponseText string `gorm:"type:text;not null" json:"response_text"`
	ActionPlan   string `gorm:"type:text" json:"action_plan"`

	// Timeline
	ProposedCompletionDate *time.Time `json:"proposed_completion_date,omitempty"`
	ActualCompletionDate   *time.Time `json:"actual_completion_date,omitempty"`

	// Board Meeting (Section 95.2)
	BoardMeetingRef  string     `gorm:"size:100" json:"board_meeting_ref"`
	BoardMeetingDate *time.Time `json:"board_meeting_date,omitempty"`
	BoardResolution  string     `gorm:"type:text" json:"board_resolution,omitempty"`

	// Submission
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	SubmittedBy uuid.UUID  `gorm:"type:uuid" json:"submitted_by"`

	// Review
	Status      string     `gorm:"size:20;default:'DRAFT'" json:"status"` // DRAFT, SUBMITTED, UNDER_REVIEW, ACCEPTED, REJECTED
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	ReviewedBy  *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewNotes string     `gorm:"type:text" json:"review_notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for ExaminationResponse
func (ExaminationResponse) TableName() string {
	return "examination_responses"
}

// PenComIntervention tracks Commission intervention actions (Section 98)
type PenComIntervention struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Target Entity
	EntityID   uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"`
	EntityType string    `gorm:"size:30;not null" json:"entity_type"` // PFA, PFC
	EntityName string    `gorm:"size:200" json:"entity_name"`

	// Trigger (Section 98.1)
	TriggerType        string `gorm:"size:50;not null" json:"trigger_type"` // INSOLVENCY, OBLIGATION_FAILURE, VIOLATION, GOVERNANCE, PUBLIC_INTEREST
	TriggerDescription string `gorm:"type:text;not null" json:"trigger_description"`

	// Related Examination
	ExaminationID  *uuid.UUID `gorm:"type:uuid" json:"examination_id,omitempty"`
	ExaminationRef string     `gorm:"size:100" json:"examination_ref,omitempty"`

	// Intervention Type (Section 98.2)
	InterventionType string `gorm:"size:50;not null" json:"intervention_type"` // ASSET_TRANSFER, DIRECTIVE, SUSPEND_BOARD, SUSPEND_CEO, APPOINT_INTERIM

	// Order Details
	OrderRef      string     `gorm:"size:100;not null" json:"order_ref"`
	OrderDate     time.Time  `json:"order_date"`
	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`
	OrderText     string     `gorm:"type:text" json:"order_text"`
	OrderDocPath  string     `gorm:"size:500" json:"order_doc_path"`

	// For ASSET_TRANSFER
	ReceivingEntityID   *uuid.UUID `gorm:"type:uuid" json:"receiving_entity_id,omitempty"`
	ReceivingEntityName string     `gorm:"size:200" json:"receiving_entity_name,omitempty"`
	AssetsToTransfer    string     `gorm:"type:text" json:"assets_to_transfer,omitempty"`

	// For SUSPEND_BOARD/APPOINT_INTERIM
	SuspendedPersons string `gorm:"type:text" json:"suspended_persons,omitempty"` // JSON array
	AppointedPersons string `gorm:"type:text" json:"appointed_persons,omitempty"` // JSON array
	TermsOfReference string `gorm:"type:text" json:"terms_of_reference,omitempty"`

	// Status
	Status        string     `gorm:"size:20;default:'ORDERED'" json:"status"` // ORDERED, IMPLEMENTED, PARTIALLY_IMPLEMENTED, LIFTED, APPEALED
	ImplementedAt *time.Time `json:"implemented_at,omitempty"`
	LiftedAt      *time.Time `json:"lifted_at,omitempty"`
	LiftedReason  string     `gorm:"size:500" json:"lifted_reason,omitempty"`

	// Issued By
	IssuedBy     uuid.UUID `gorm:"type:uuid" json:"issued_by"`
	IssuedByName string    `gorm:"size:200" json:"issued_by_name"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PenComIntervention
func (PenComIntervention) TableName() string {
	return "pencom_interventions"
}

// PensionAdministrativePenalty tracks non-investment administrative penalties (Section 95.3)
type PensionAdministrativePenalty struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Target
	EntityID   uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"`
	EntityType string    `gorm:"size:30;not null" json:"entity_type"`

	// Source of Penalty
	ExaminationID *uuid.UUID `gorm:"type:uuid;index" json:"examination_id,omitempty"`
	FindingID     *uuid.UUID `gorm:"type:uuid;index" json:"finding_id,omitempty"`
	SourceRef     string     `gorm:"size:100" json:"source_ref"` // e.g., "Late Response to Examination"

	// Violation Details
	ViolationType string    `gorm:"size:50;not null" json:"violation_type"` // LATE_RESPONSE, REPORT_FAILURE, GOVERNANCE_FAILURE
	ViolationDate time.Time `json:"violation_date"`
	DetectedAt    time.Time `json:"detected_at"`

	// Penalty Calculation
	DaysOverdue  int     `json:"days_overdue"`
	DailyRate    float64 `gorm:"type:numeric(18,2);default:500000" json:"daily_rate"` // N500,000 default
	TotalPenalty float64 `gorm:"type:numeric(18,2)" json:"total_penalty"`

	// Status
	Status       string     `gorm:"size:20;default:'ACCRUING'" json:"status"` // ACCRUING, FINALIZED, PAID, WAIVED
	FinalizedAt  *time.Time `json:"finalized_at,omitempty"`
	PaidAt       *time.Time `json:"paid_at,omitempty"`
	PaidAmount   float64    `gorm:"type:numeric(18,2)" json:"paid_amount"`
	WaivedReason string     `gorm:"size:200" json:"waived_reason,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionAdministrativePenalty
func (PensionAdministrativePenalty) TableName() string {
	return "pension_administrative_penalties"
}

// Intervention type constants
const (
	InterventionAssetTransfer  = "ASSET_TRANSFER"
	InterventionDirective      = "DIRECTIVE"
	InterventionSuspendBoard   = "SUSPEND_BOARD"
	InterventionSuspendCEO     = "SUSPEND_CEO"
	InterventionAppointInterim = "APPOINT_INTERIM"
	InterventionRemoveOfficer  = "REMOVE_OFFICER"
)

// Trigger type constants
const (
	TriggerInsolvency        = "INSOLVENCY"
	TriggerObligationFailure = "OBLIGATION_FAILURE"
	TriggerViolation         = "VIOLATION"
	TriggerGovernance        = "GOVERNANCE"
	TriggerPublicInterest    = "PUBLIC_INTEREST"
)

// Finding severity constants
const (
	SeverityCritical = "CRITICAL"
	SeverityHigh     = "HIGH"
	SeverityMedium   = "MEDIUM"
	SeverityLow      = "LOW"
)
