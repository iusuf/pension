package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ==========================================
// PFA/PFC BOARD APPOINTMENT MODELS
// Based on PENCOM Guidelines GL/APPT/01 (February 2005)
// ==========================================

// AcceptedDegreeFields defines valid degree disciplines for PFA/PFC appointments
var AcceptedDegreeFields = []string{
	"actuarial_sciences",
	"statistics",
	"mathematics",
	"accounting",
	"economics",
	"banking",
	"finance",
	"insurance",
	"law",
	"business_studies",
}

// PFABoardPositionType defines position categories per PENCOM guidelines
// MD: 15 years total, 12 financial, 8 senior mgmt
// ED: 12 years total, 10 financial, 6 senior mgmt
// HOD: 10 years total, 8 financial, 4 senior mgmt
// NED: Management experience in well-run org (audited accounts required)
type PFABoardPositionType struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code                  string         `gorm:"size:10;uniqueIndex;not null" json:"code"` // MD, ED, HOD, NED
	Name                  string         `gorm:"size:100;not null" json:"name"`
	Description           string         `gorm:"type:text" json:"description"`
	MinTotalExperience    int            `json:"min_total_experience"`     // Years post-qualification
	MinFinancialSectorExp int            `json:"min_financial_sector_exp"` // Years in financial services
	MinSeniorMgmtExp      int            `json:"min_senior_mgmt_exp"`      // Years in senior management
	RequiresProfQual      bool           `json:"requires_prof_qual"`
	AcceptedDisciplines   datatypes.JSON `gorm:"type:jsonb" json:"accepted_disciplines"` // Array of discipline codes
	CreatedAt             time.Time      `json:"created_at"`
}

func (PFABoardPositionType) TableName() string {
	return "pfa_board_position_types"
}

// PFABoardAppointment is the main appointment record
type PFABoardAppointment struct {
	ID             uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID            `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PositionTypeID uuid.UUID            `gorm:"type:uuid;not null" json:"position_type_id"`
	PositionType   PFABoardPositionType `gorm:"foreignKey:PositionTypeID" json:"position_type"`

	// Link to existing Employee (internal) or new candidate profile (external)
	EmployeeID  *uuid.UUID            `gorm:"type:uuid" json:"employee_id"` // If internal candidate
	Employee    *Employee             `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	CandidateID *uuid.UUID            `gorm:"type:uuid" json:"candidate_id"` // If external candidate
	Candidate   *PFAExternalCandidate `gorm:"foreignKey:CandidateID" json:"candidate,omitempty"`

	VacancyID *uuid.UUID              `gorm:"type:uuid" json:"vacancy_id"`
	Vacancy   *PFAVacancyNotification `gorm:"foreignKey:VacancyID" json:"vacancy,omitempty"`

	AppointmentType string `gorm:"size:20;default:'SUBSTANTIVE'" json:"appointment_type"` // SUBSTANTIVE, ACTING
	Status          string `gorm:"size:30;default:'DRAFT'" json:"status"`                 // DRAFT, PENDING, PENCOM_REVIEW, PRE_DUTY_PENDING, APPROVED, REJECTED

	SubmissionDate     *time.Time `json:"submission_date"`
	PencomApprovalDate *time.Time `json:"pencom_approval_date"`
	RejectionReason    string     `gorm:"type:text" json:"rejection_reason"`
	ActingExpiryDate   *time.Time `json:"acting_expiry_date"` // Max 6 months

	// GAP FIX: Pre-duty approval gate for external candidates (PENCOM 3.3.4)
	// External appointees need PenCom approval BEFORE assuming duty
	PreDutyApprovalRequired bool       `json:"pre_duty_approval_required"`
	PreDutyApproved         bool       `json:"pre_duty_approved"`
	PreDutyApprovalDate     *time.Time `json:"pre_duty_approval_date"`
	PreDutyApprovedBy       *uuid.UUID `gorm:"type:uuid" json:"pre_duty_approved_by"`

	// GAP FIX: Rejection enforcement tracking (PENCOM 3.3.3)
	// Unsuitable appointees must vacate immediately upon rejection
	RejectionNotifiedAt *time.Time `json:"rejection_notified_at"`
	VacatedAt           *time.Time `json:"vacated_at"`                        // When rejected appointee left
	EnforcementStatus   string     `gorm:"size:20" json:"enforcement_status"` // PENDING, NOTIFIED, ENFORCED, OVERDUE
	EnforcementDeadline *time.Time `json:"enforcement_deadline"`
	EnforcementNotes    string     `gorm:"type:text" json:"enforcement_notes"`

	// Compliance check results (cached)
	ComplianceResult datatypes.JSON `gorm:"type:jsonb" json:"compliance_result"`

	// Fit and Proper Profile
	FitAndProperProfileID *uuid.UUID              `gorm:"type:uuid" json:"fit_and_proper_profile_id"`
	FitAndProperProfile   *PFAFitAndProperProfile `gorm:"foreignKey:FitAndProperProfileID" json:"fit_and_proper_profile,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PFABoardAppointment) TableName() string {
	return "pfa_board_appointments"
}

// IsInternal returns true if candidate is from existing Employee table
func (a *PFABoardAppointment) IsInternal() bool {
	return a.EmployeeID != nil && a.CandidateID == nil
}

// PFAExternalCandidate is for candidates NOT already in Employee table
type PFAExternalCandidate struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FullName    string    `gorm:"not null" json:"full_name"`
	Email       string    `gorm:"not null" json:"email"`
	PhoneNumber string    `json:"phone_number"`

	// Education (mirrors EmployeeEducationHistory structure)
	HighestDegree  string `json:"highest_degree"` // First Degree, Masters, PhD
	DegreeField    string `json:"degree_field"`   // From AcceptedDegreeFields
	Institution    string `json:"institution"`
	GraduationYear int    `json:"graduation_year"`
	DegreeVerified bool   `json:"degree_verified"`

	// Professional Qualifications
	ProfessionalQuals datatypes.JSON `gorm:"type:jsonb" json:"professional_quals"` // ["ICAN", "ACCA", "CFA"]

	// Experience Summary (calculated from work history or entered manually)
	TotalExperienceYears  int    `json:"total_experience_years"`
	FinancialSectorYears  int    `json:"financial_sector_years"`
	SeniorManagementYears int    `json:"senior_management_years"`
	CurrentEmployer       string `json:"current_employer"`
	CurrentPosition       string `json:"current_position"`

	// Work History (embedded for external candidates)
	WorkHistory datatypes.JSON `gorm:"type:jsonb" json:"work_history"` // Array of work entries

	// Documents via Google Drive (reuses DocumentStorageService)
	ResumeFileID       string `json:"resume_file_id"`
	CVFileID           string `json:"cv_file_id"`
	CertificatesFileID string `json:"certificates_file_id"` // Professional certs

	// For NED - Evidence of performance in well-run organization
	ManagedOrganization         string `json:"managed_organization"`
	OrganizationAuditedAccounts string `json:"organization_audited_accounts"` // Drive file ID

	IsConverted bool       `json:"is_converted"` // True if converted to Employee after hiring
	EmployeeID  *uuid.UUID `gorm:"type:uuid" json:"employee_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PFAExternalCandidate) TableName() string {
	return "pfa_external_candidates"
}

// PFAExternalCandidateWorkEntry represents a single work history entry for external candidates
type PFAExternalCandidateWorkEntry struct {
	Company            string     `json:"company"`
	JobTitle           string     `json:"job_title"`
	StartDate          time.Time  `json:"start_date"`
	EndDate            *time.Time `json:"end_date"`
	IsFinancialSector  bool       `json:"is_financial_sector"`
	IsSeniorManagement bool       `json:"is_senior_management"`
	Industry           string     `json:"industry"`
	Description        string     `json:"description"`
}

// PFAFitAndProperProfile extends CRMKYCProfile pattern for fit and proper testing
type PFAFitAndProperProfile struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Link to either Employee or External Candidate
	EmployeeID  *uuid.UUID `gorm:"type:uuid" json:"employee_id"`
	CandidateID *uuid.UUID `gorm:"type:uuid" json:"candidate_id"`

	// Personal Profile Form APP/PPF/01
	ProfileFormURL  string     `json:"profile_form_url"`
	ProfileFormDate *time.Time `json:"profile_form_date"`

	// Declarations
	HasCriminalRecord   bool   `json:"has_criminal_record"`
	HasBankruptcy       bool   `json:"has_bankruptcy"`
	HasRegulatoryAction bool   `json:"has_regulatory_action"`
	DeclarationDetails  string `gorm:"type:text" json:"declaration_details"`

	// GAP FIX: NED Liability Declaration (PENCOM 2.1.4.1)
	// Directors jointly/severally liable for PRA 2004 compliance
	LiabilityAcknowledged     bool       `json:"liability_acknowledged"`
	LiabilityAcknowledgedDate *time.Time `json:"liability_acknowledged_date"`
	LiabilityAcknowledgedBy   string     `json:"liability_acknowledged_by"` // Signature reference

	Status            string     `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, VERIFIED, FAILED
	VerifiedBy        *uuid.UUID `gorm:"type:uuid" json:"verified_by"`
	VerifiedAt        *time.Time `json:"verified_at"`
	VerificationNotes string     `gorm:"type:text" json:"verification_notes"`

	// References (minimum 2 required per PENCOM)
	References []PFAReference `gorm:"foreignKey:ProfileID" json:"references"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PFAFitAndProperProfile) TableName() string {
	return "pfa_fit_and_proper_profiles"
}

// HasMinimumReferences checks if profile has at least 2 verified references
func (p *PFAFitAndProperProfile) HasMinimumReferences() bool {
	verifiedCount := 0
	for _, ref := range p.References {
		if ref.Status == "VERIFIED" {
			verifiedCount++
		}
	}
	return verifiedCount >= 2
}

// PFAReference represents a reference from proven integrity individuals in financial services
type PFAReference struct {
	ID        uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ProfileID uuid.UUID              `gorm:"type:uuid;not null;index" json:"profile_id"`
	Profile   PFAFitAndProperProfile `gorm:"foreignKey:ProfileID" json:"-"`

	RefereeName         string `gorm:"not null" json:"referee_name"`
	RefereePosition     string `json:"referee_position"`
	RefereeOrganization string `json:"referee_organization"`
	RefereePhone        string `json:"referee_phone"`
	RefereeEmail        string `json:"referee_email"`
	IsFinancialSector   bool   `json:"is_financial_sector"` // Must be from financial services industry
	IsTopManagement     bool   `json:"is_top_management"`   // Must be in top management position

	// GAP FIX: Reference country tracking (PENCOM 2.2.1)
	// References can be from Nigeria or abroad
	RefereeCountry     string `gorm:"size:2" json:"referee_country"` // ISO country code (NG, UK, US, etc.)
	IsPreviousEmployer bool   `json:"is_previous_employer"`          // Reference from previous employer

	// Reference letter document
	ReferenceLetterURL string `json:"reference_letter_url"` // Via DocumentStorageService

	Status     string     `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, CONTACTED, VERIFIED, REJECTED
	VerifiedAt *time.Time `json:"verified_at"`
	Notes      string     `gorm:"type:text" json:"notes"`

	CreatedAt time.Time `json:"created_at"`
}

func (PFAReference) TableName() string {
	return "pfa_references"
}

// PFAVacancyNotification tracks planned/sudden vacancies per PENCOM guidelines
// Planned: 3 months advance notice required
// Sudden: 2 weeks to submit replacement particulars
type PFAVacancyNotification struct {
	ID             uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID            `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PositionTypeID uuid.UUID            `gorm:"type:uuid;not null" json:"position_type_id"`
	PositionType   PFABoardPositionType `gorm:"foreignKey:PositionTypeID" json:"position_type"`

	VacancyType       string     `gorm:"size:20;not null" json:"vacancy_type"` // PLANNED, SUDDEN
	CurrentHolderName string     `json:"current_holder_name"`
	CurrentHolderID   *uuid.UUID `gorm:"type:uuid" json:"current_holder_id"` // Link to outgoing employee if internal
	ExitReason        string     `gorm:"size:50" json:"exit_reason"`         // RETIREMENT, RESIGNATION, TERMINATION, DEATH
	ExitDate          time.Time  `json:"exit_date"`
	NotificationDate  time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"notification_date"`

	// Compliance: Planned=3 months before, Sudden=within 2 weeks
	DaysNotice  int  `json:"days_notice"`  // Calculated
	IsCompliant bool `json:"is_compliant"` // Auto-calculated based on vacancy type

	// Acting arrangement
	ActingEmployeeID *uuid.UUID `gorm:"type:uuid" json:"acting_employee_id"`
	ActingEmployee   *Employee  `gorm:"foreignKey:ActingEmployeeID" json:"acting_employee,omitempty"`
	ActingStartDate  *time.Time `json:"acting_start_date"`
	ActingDeadline   *time.Time `json:"acting_deadline"` // 6 months from start
	ActingExpired    bool       `json:"acting_expired"`  // True if > 6 months without permanent replacement

	// GAP FIX: Transition tracking for planned exits (PENCOM 3.2.2)
	// Organize smooth transition within first month of notification
	TransitionPlanDate    *time.Time     `json:"transition_plan_date"`
	TransitionCompletedAt *time.Time     `json:"transition_completed_at"`
	TransitionNotes       string         `gorm:"type:text" json:"transition_notes"`
	TransitionMilestones  datatypes.JSON `gorm:"type:jsonb" json:"transition_milestones"` // [{date, milestone, completed}]

	Status                string     `gorm:"size:20;default:'OPEN'" json:"status"` // OPEN, FILLED, OVERDUE
	FilledByAppointmentID *uuid.UUID `gorm:"type:uuid" json:"filled_by_appointment_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PFAVacancyNotification) TableName() string {
	return "pfa_vacancy_notifications"
}

// CalculateCompliance calculates if notification timing is compliant
// Uses provided config values for flexibility (database-driven or constant)
func (v *PFAVacancyNotification) CalculateCompliance() {
	// Use default constants - service layer can override with CalculateComplianceWithConfig
	v.CalculateComplianceWithConfig(PencomPlannedVacancyNoticeDays, PencomSuddenVacancyNoticeDays)
}

// CalculateComplianceWithConfig calculates compliance using provided config values
func (v *PFAVacancyNotification) CalculateComplianceWithConfig(plannedDays, suddenDays int) {
	if v.ExitDate.IsZero() || v.NotificationDate.IsZero() {
		return
	}

	// Calculate days difference
	v.DaysNotice = int(v.ExitDate.Sub(v.NotificationDate).Hours() / 24)

	switch v.VacancyType {
	case VacancyTypePlanned:
		v.IsCompliant = v.DaysNotice >= plannedDays
	case VacancyTypeSudden:
		v.IsCompliant = v.DaysNotice >= -suddenDays
	}
}

// CalculateActingDeadline sets the acting deadline using default constant
func (v *PFAVacancyNotification) CalculateActingDeadline() {
	v.CalculateActingDeadlineWithConfig(PencomActingAppointmentMonths)
}

// CalculateActingDeadlineWithConfig sets deadline using provided config value
func (v *PFAVacancyNotification) CalculateActingDeadlineWithConfig(months int) {
	if v.ActingStartDate != nil {
		deadline := v.ActingStartDate.AddDate(0, months, 0)
		v.ActingDeadline = &deadline
	}
}

// CheckActingExpiry checks if acting appointment has exceeded maximum duration
func (v *PFAVacancyNotification) CheckActingExpiry() {
	if v.ActingDeadline != nil && v.Status == VacancyStatusOpen {
		v.ActingExpired = time.Now().After(*v.ActingDeadline)
	}
}

// ==========================================
// APPOINTMENT STATUS CONSTANTS
// ==========================================

const (
	AppointmentStatusDraft          = "DRAFT"
	AppointmentStatusPending        = "PENDING"
	AppointmentStatusPencomReview   = "PENCOM_REVIEW"
	AppointmentStatusPreDutyPending = "PRE_DUTY_PENDING" // GAP FIX: External candidates awaiting pre-duty approval
	AppointmentStatusApproved       = "APPROVED"
	AppointmentStatusRejected       = "REJECTED"

	AppointmentTypeSubstantive = "SUBSTANTIVE"
	AppointmentTypeActing      = "ACTING"

	VacancyTypePlanned = "PLANNED"
	VacancyTypeSudden  = "SUDDEN"

	VacancyStatusOpen    = "OPEN"
	VacancyStatusFilled  = "FILLED"
	VacancyStatusOverdue = "OVERDUE"

	FitAndProperStatusPending  = "PENDING"
	FitAndProperStatusVerified = "VERIFIED"
	FitAndProperStatusFailed   = "FAILED"

	ReferenceStatusPending   = "PENDING"
	ReferenceStatusContacted = "CONTACTED"
	ReferenceStatusVerified  = "VERIFIED"
	ReferenceStatusRejected  = "REJECTED"

	// GAP FIX: Enforcement status for rejected appointments (PENCOM 3.3.3)
	EnforcementStatusPending  = "PENDING"
	EnforcementStatusNotified = "NOTIFIED"
	EnforcementStatusEnforced = "ENFORCED"
	EnforcementStatusOverdue  = "OVERDUE"
)

// PFATransitionPlan tracks the succession plan for planned exits (PENCOM 3.2.2)
type PFATransitionPlan struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	VacancyNotificationID uuid.UUID      `gorm:"type:uuid;not null;index" json:"vacancy_notification_id"`
	TenantID              uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ApprovedBy            *uuid.UUID     `gorm:"type:uuid" json:"approved_by"` // Board approval of plan
	SubmissionDate        time.Time      `json:"submission_date"`
	TargetSuccessionDate  time.Time      `json:"target_succession_date"`
	IsImplemented         bool           `gorm:"default:false" json:"is_implemented"`
	Milestones            datatypes.JSON `gorm:"type:jsonb" json:"milestones"` // [{title, target_date, status, notes}]
	Notes                 string         `gorm:"type:text" json:"notes"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

func (PFATransitionPlan) TableName() string {
	return "pfa_transition_plans"
}

// ==========================================
// PENCOM TIMELINE CONFIGURATION
// Values from GL/APPT/01 Guidelines - adjust if regulations change
// ==========================================

const (
	// Vacancy notification timelines (in days)
	PencomPlannedVacancyNoticeDays = 90 // 3 months advance notice for planned exits
	PencomSuddenVacancyNoticeDays  = 14 // 2 weeks to submit replacement after sudden exit

	// Acting appointment limits
	PencomActingAppointmentMonths = 6 // Maximum duration for acting appointments

	// Enforcement timelines
	PencomEnforcementGraceDays = 1 // Days to vacate after rejection notification

	// Experience requirements (in years) - used as fallback if not in database
	PencomMDTotalExperience     = 15
	PencomMDFinancialSectorExp  = 12
	PencomMDSeniorMgmtExp       = 8
	PencomEDTotalExperience     = 12
	PencomEDFinancialSectorExp  = 10
	PencomEDSeniorMgmtExp       = 6
	PencomHODTotalExperience    = 10
	PencomHODFinancialSectorExp = 8
	PencomHODSeniorMgmtExp      = 4
	PencomMinReferencesRequired = 2 // Minimum verified references for fit and proper
)
