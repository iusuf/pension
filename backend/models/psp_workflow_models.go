package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// =============================================================================
// LAWMA SOP Workflow Models
// Maps SOP Verbs to Workflow States
// =============================================================================

// -----------------------------------------------------------------------------
// Section 2: PSP Registration Workflow
// -----------------------------------------------------------------------------

// PSPRegistrationStatus represents workflow states for PSP onboarding
type PSPRegistrationStatus string

const (
	PSPRegStatusDraft       PSPRegistrationStatus = "Draft"
	PSPRegStatusSubmitted   PSPRegistrationStatus = "Submitted"
	PSPRegStatusUnderReview PSPRegistrationStatus = "UnderReview"
	PSPRegStatusApproved    PSPRegistrationStatus = "Approved"
	PSPRegStatusActive      PSPRegistrationStatus = "Active"
	PSPRegStatusSuspended   PSPRegistrationStatus = "Suspended"
	PSPRegStatusRevoked     PSPRegistrationStatus = "Revoked"
)

// PSPRegistration tracks PSP onboarding and license lifecycle
type PSPRegistration struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	WorkflowStatus PSPRegistrationStatus `gorm:"type:varchar(20);default:'Draft'" json:"workflow_status"`

	// Verb: enter_agreement
	AgreementSigned   bool       `gorm:"default:false" json:"agreement_signed"`
	AgreementSignedAt *time.Time `json:"agreement_signed_at,omitempty"`
	AgreementDocURL   string     `json:"agreement_doc_url,omitempty"`

	// Verb: uphold_standards
	StandardsVerified   bool       `gorm:"default:false" json:"standards_verified"`
	StandardsVerifiedAt *time.Time `json:"standards_verified_at,omitempty"`

	// Verb: provide_info
	PersonnelInfoProvided   bool       `gorm:"default:false" json:"personnel_info_provided"`
	PersonnelInfoProvidedAt *time.Time `json:"personnel_info_provided_at,omitempty"`

	// Verb: conform
	ConformityChecked   bool       `gorm:"default:false" json:"conformity_checked"`
	ConformityCheckedAt *time.Time `json:"conformity_checked_at,omitempty"`
	ConformityScore     int        `json:"conformity_score"` // 0-100

	// Verb: submit_data
	DataSubmitted   bool       `gorm:"default:false" json:"data_submitted"`
	DataSubmittedAt *time.Time `json:"data_submitted_at,omitempty"`

	// Approvals
	ReviewedBy      *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	ApprovedBy      *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovedAt      *time.Time `json:"approved_at,omitempty"`
	RejectionReason string     `json:"rejection_reason,omitempty"`
	NextRenewalDate *time.Time `json:"next_renewal_date,omitempty"`

	Notes     string         `json:"notes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// WardAssignmentStatus represents workflow states for ward allocation
type WardAssignmentStatus string

const (
	WardStatusRequested     WardAssignmentStatus = "Requested"
	WardStatusCapacityCheck WardAssignmentStatus = "CapacityCheck"
	WardStatusAllocated     WardAssignmentStatus = "Allocated"
	WardStatusActive        WardAssignmentStatus = "Active"
	WardStatusTransferred   WardAssignmentStatus = "Transferred"
	WardStatusExpired       WardAssignmentStatus = "Expired"
)

// PSPWardAssignment tracks ward allocation workflow
type PSPWardAssignment struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	WardID   string `gorm:"not null" json:"ward_id"`
	WardName string `json:"ward_name"`
	LGA      string `json:"lga"`

	WorkflowStatus WardAssignmentStatus `gorm:"type:varchar(20);default:'Requested'" json:"workflow_status"`

	// Verb: allocate (capacity check)
	CapacityAssessed   bool       `gorm:"default:false" json:"capacity_assessed"`
	CapacityAssessedAt *time.Time `json:"capacity_assessed_at,omitempty"`
	CapacityScore      int        `json:"capacity_score"` // 0-100
	TechnicalCapacity  string     `json:"technical_capacity,omitempty"`
	FinancialCapacity  string     `json:"financial_capacity,omitempty"`

	// Verb: assign
	AssignedBy *uuid.UUID `gorm:"type:uuid" json:"assigned_by,omitempty"`
	AssignedAt *time.Time `json:"assigned_at,omitempty"`

	// Verb: transfer
	TransferToPSPID *uuid.UUID `gorm:"type:uuid" json:"transfer_to_psp_id,omitempty"`
	TransferReason  string     `json:"transfer_reason,omitempty"`
	TransferredAt   *time.Time `json:"transferred_at,omitempty"`

	EffectiveFrom  *time.Time `json:"effective_from,omitempty"`
	EffectiveUntil *time.Time `json:"effective_until,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Section 3: Vehicle Compliance Workflow
// -----------------------------------------------------------------------------

// VehicleInspectionStatus represents workflow states
type VehicleInspectionStatus string

const (
	VehInspStatusScheduled   VehicleInspectionStatus = "Scheduled"
	VehInspStatusInProgress  VehicleInspectionStatus = "InProgress"
	VehInspStatusPassed      VehicleInspectionStatus = "Passed"
	VehInspStatusFailed      VehicleInspectionStatus = "Failed"
	VehInspStatusRemediation VehicleInspectionStatus = "Remediation"
	VehInspStatusReinspect   VehicleInspectionStatus = "Reinspect"
)

// VehicleInspection tracks vehicle inspection workflow
type VehicleInspection struct {
	ID        uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	VehicleID uuid.UUID   `gorm:"type:uuid;not null" json:"vehicle_id"`
	Vehicle   *Vehicle    `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	PSPID     uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP       *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	InspectionType string                  `gorm:"not null" json:"inspection_type"` // Initial, Routine, Spot, Post-Repair
	WorkflowStatus VehicleInspectionStatus `gorm:"type:varchar(20);default:'Scheduled'" json:"workflow_status"`

	// Verb: operate
	OperatedCheck bool `gorm:"default:false" json:"operated_check"`

	// Verb: wash (daily)
	WashedToday bool       `gorm:"default:false" json:"washed_today"`
	WashedAt    *time.Time `json:"washed_at,omitempty"`

	// Verb: sanitize (daily)
	SanitizedToday bool       `gorm:"default:false" json:"sanitized_today"`
	SanitizedAt    *time.Time `json:"sanitized_at,omitempty"`

	// Verb: inspect
	InspectedAt *time.Time `json:"inspected_at,omitempty"`

	// Checklist - Verb: apply, inscribe
	ColorCodingOK      bool `gorm:"default:false" json:"color_coding_ok"`
	InscriptionCompany bool `gorm:"default:false" json:"inscription_company"`
	InscriptionPhone   bool `gorm:"default:false" json:"inscription_phone"`
	InscriptionAddress bool `gorm:"default:false" json:"inscription_address"`
	InscriptionWard    bool `gorm:"default:false" json:"inscription_ward"`

	// Verb: check, inspect
	LightsFunctional bool `gorm:"default:false" json:"lights_functional"`
	BrakesOK         bool `gorm:"default:false" json:"brakes_ok"`
	TiresOK          bool `gorm:"default:false" json:"tires_ok"`
	BodyConditionOK  bool `gorm:"default:false" json:"body_condition_ok"`

	// Results
	InspectorID         *uuid.UUID      `gorm:"type:uuid" json:"inspector_id,omitempty"`
	PassScore           int             `json:"pass_score"` // 0-100
	FailureReasons      JSONStringArray `gorm:"type:jsonb" json:"failure_reasons,omitempty"`
	RemediationDeadline *time.Time      `json:"remediation_deadline,omitempty"`
	NextInspectionDate  *time.Time      `json:"next_inspection_date,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VehicleDailyLog tracks daily wash and sanitize verbs
type VehicleDailyLog struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  *uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	VehicleID uuid.UUID  `gorm:"type:uuid;not null" json:"vehicle_id"`
	Vehicle   *Vehicle   `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	LogDate   time.Time  `gorm:"not null;type:date" json:"log_date"`

	// Verb: wash
	Washed   bool       `gorm:"default:false" json:"washed"`
	WashedAt *time.Time `json:"washed_at,omitempty"`
	WashedBy string     `json:"washed_by,omitempty"`

	// Verb: sanitize
	Sanitized   bool       `gorm:"default:false" json:"sanitized"`
	SanitizedAt *time.Time `json:"sanitized_at,omitempty"`

	// Evidence
	PhotoBefore string `json:"photo_before,omitempty"`
	PhotoAfter  string `json:"photo_after,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

// RoutePlanStatus represents workflow states
type RoutePlanStatus string

const (
	RoutePlanStatusDraft       RoutePlanStatus = "Draft"
	RoutePlanStatusSubmitted   RoutePlanStatus = "Submitted"
	RoutePlanStatusUnderReview RoutePlanStatus = "UnderReview"
	RoutePlanStatusApproved    RoutePlanStatus = "Approved"
	RoutePlanStatusActive      RoutePlanStatus = "Active"
	RoutePlanStatusExpired     RoutePlanStatus = "Expired"
)

// RoutePlanSubmission tracks route plan submit and follow verbs
type RoutePlanSubmission struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`
	RouteID  uuid.UUID   `gorm:"type:uuid;not null" json:"route_id"`

	WorkflowStatus RoutePlanStatus `gorm:"type:varchar(20);default:'Draft'" json:"workflow_status"`

	// Verb: submit
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	SubmittedBy *uuid.UUID `gorm:"type:uuid" json:"submitted_by,omitempty"`
	PlanDocURL  string     `json:"plan_doc_url,omitempty"`

	// Verb: approve
	ApprovedAt *time.Time `json:"approved_at,omitempty"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`

	EffectiveFrom  *time.Time `json:"effective_from,omitempty"`
	EffectiveUntil *time.Time `json:"effective_until,omitempty"`

	// Verb: follow (adherence tracking)
	AdherenceScore float64 `json:"adherence_score"` // % of route followed

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Section 4: Medical Waste Workflow
// -----------------------------------------------------------------------------

// MedicalVehicleStatus represents workflow states
type MedicalVehicleStatus string

const (
	MedVehStatusApplied    MedicalVehicleStatus = "Applied"
	MedVehStatusInspection MedicalVehicleStatus = "Inspection"
	MedVehStatusApproved   MedicalVehicleStatus = "Approved"
	MedVehStatusActive     MedicalVehicleStatus = "Active"
	MedVehStatusSuspended  MedicalVehicleStatus = "Suspended"
	MedVehStatusRevoked    MedicalVehicleStatus = "Revoked"
)

// MedicalVehicleRegistration tracks medical vehicle registration workflow
type MedicalVehicleRegistration struct {
	ID        uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	VehicleID uuid.UUID   `gorm:"type:uuid;not null" json:"vehicle_id"`
	Vehicle   *Vehicle    `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	PSPID     uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP       *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	WorkflowStatus MedicalVehicleStatus `gorm:"type:varchar(20);default:'Applied'" json:"workflow_status"`

	// Verb: register
	RegisteredAt *time.Time `json:"registered_at,omitempty"`

	// Verb: inspect
	InspectedAt *time.Time `json:"inspected_at,omitempty"`
	InspectedBy *uuid.UUID `gorm:"type:uuid" json:"inspected_by,omitempty"` // Healthcare Waste Unit

	// Verb: approve
	ApprovedAt *time.Time `json:"approved_at,omitempty"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`

	// Compliance Checks - Verb: display
	BiohazardSign    bool `gorm:"default:false" json:"biohazard_sign"`
	MedicalWasteSign bool `gorm:"default:false" json:"medical_waste_sign"`

	// Verb: close, lock
	FullyEnclosed bool `gorm:"default:false" json:"fully_enclosed"`
	Secured       bool `gorm:"default:false" json:"secured"`

	// Verb: equip
	SanitaryMaterials bool `gorm:"default:false" json:"sanitary_materials"`
	CleaningChemicals bool `gorm:"default:false" json:"cleaning_chemicals"`
	Absorbents        bool `gorm:"default:false" json:"absorbents"`

	// Verb: install, calibrate
	WeighingDevice      bool       `gorm:"default:false" json:"weighing_device"`
	WeighingCalibrated  bool       `gorm:"default:false" json:"weighing_calibrated"`
	CalibrationDate     *time.Time `json:"calibration_date,omitempty"`
	NextCalibrationDate *time.Time `json:"next_calibration_date,omitempty"`

	// Certificate
	CertificateNumber string     `json:"certificate_number,omitempty"`
	CertificateExpiry *time.Time `json:"certificate_expiry,omitempty"`

	Notes     string         `json:"notes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// MedicalDropoffStatus represents workflow states
type MedicalDropoffStatus string

const (
	MedDropStatusCollecting MedicalDropoffStatus = "Collecting"
	MedDropStatusInTransit  MedicalDropoffStatus = "InTransit"
	MedDropStatusArrived    MedicalDropoffStatus = "Arrived"
	MedDropStatusWeighed    MedicalDropoffStatus = "Weighed"
	MedDropStatusDelivered  MedicalDropoffStatus = "Delivered"
	MedDropStatusReported   MedicalDropoffStatus = "Reported"
)

// MedicalWasteDropoff tracks medical waste delivery workflow (4PM deadline)
type MedicalWasteDropoff struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  *uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	VehicleID uuid.UUID  `gorm:"type:uuid;not null" json:"vehicle_id"`
	Vehicle   *Vehicle   `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	DriverID  uuid.UUID  `gorm:"type:uuid;not null" json:"driver_id"`
	Driver    *PSPStaff  `gorm:"foreignKey:DriverID" json:"driver,omitempty"`

	CollectionDate time.Time            `gorm:"not null;type:date" json:"collection_date"`
	WorkflowStatus MedicalDropoffStatus `gorm:"type:varchar(20);default:'Collecting'" json:"workflow_status"`

	// Verb: collect
	DepartedAt *time.Time `json:"departed_at,omitempty"`

	// Verb: deliver
	ArrivedAt   *time.Time `json:"arrived_at,omitempty"`
	DeadlineMet bool       `gorm:"default:false" json:"deadline_met"` // Before 4PM?

	// Verb: weigh
	WeightKG float64 `json:"weight_kg"`

	// Verb: report
	ReportedAt *time.Time `json:"reported_at,omitempty"`

	// Facility Compliance - Verb: report non-compliant
	FacilitiesVisited    int  `json:"facilities_visited"`
	NonCompliantFound    int  `json:"non_compliant_found"`
	NonCompliantReported bool `gorm:"default:false" json:"non_compliant_reported"`

	FacilityID *uuid.UUID `gorm:"type:uuid" json:"facility_id,omitempty"` // Dropoff facility

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Section 5: Personnel Compliance Workflow
// -----------------------------------------------------------------------------

// PPEInspectionStatus represents workflow states
type PPEInspectionStatus string

const (
	PPEStatusScheduled  PPEInspectionStatus = "Scheduled"
	PPEStatusInProgress PPEInspectionStatus = "InProgress"
	PPEStatusPassed     PPEInspectionStatus = "Passed"
	PPEStatusFailed     PPEInspectionStatus = "Failed"
	PPEStatusIssued     PPEInspectionStatus = "Issued"
	PPEStatusReinspect  PPEInspectionStatus = "Reinspect"
)

// StaffPPEInspection tracks PPE inspection workflow
type StaffPPEInspection struct {
	ID       uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	StaffID  uuid.UUID  `gorm:"type:uuid;not null" json:"staff_id"`
	Staff    *PSPStaff  `gorm:"foreignKey:StaffID" json:"staff,omitempty"`

	InspectionDate time.Time           `gorm:"not null;type:date" json:"inspection_date"`
	WorkflowStatus PPEInspectionStatus `gorm:"type:varchar(20);default:'Scheduled'" json:"workflow_status"`

	// Verb: check, provide - Boots
	BootsChecked   bool   `gorm:"default:false" json:"boots_checked"`
	BootsCondition string `json:"boots_condition,omitempty"` // Good, Fair, Replace
	BootsProvided  bool   `gorm:"default:false" json:"boots_provided"`

	// Apron
	ApronChecked   bool   `gorm:"default:false" json:"apron_checked"`
	ApronCondition string `json:"apron_condition,omitempty"`
	ApronProvided  bool   `gorm:"default:false" json:"apron_provided"`

	// Uniform
	UniformChecked   bool   `gorm:"default:false" json:"uniform_checked"`
	UniformCondition string `json:"uniform_condition,omitempty"`
	UniformProvided  bool   `gorm:"default:false" json:"uniform_provided"`

	// Mask
	MaskChecked  bool `gorm:"default:false" json:"mask_checked"`
	MaskProvided bool `gorm:"default:false" json:"mask_provided"`

	// Gloves
	GlovesChecked  bool `gorm:"default:false" json:"gloves_checked"`
	GlovesProvided bool `gorm:"default:false" json:"gloves_provided"`

	// Result
	OverallPass   bool            `gorm:"default:false" json:"overall_pass"`
	ItemsIssued   JSONStringArray `gorm:"type:jsonb" json:"items_issued,omitempty"`
	InspectorID   *uuid.UUID      `gorm:"type:uuid" json:"inspector_id,omitempty"`
	NextCheckDate *time.Time      `json:"next_check_date,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VaccinationStatus represents workflow states
type VaccinationStatus string

const (
	VaxStatusDue          VaccinationStatus = "Due"
	VaxStatusScheduled    VaccinationStatus = "Scheduled"
	VaxStatusAdministered VaccinationStatus = "Administered"
	VaxStatusRecorded     VaccinationStatus = "Recorded"
	VaxStatusExpiring     VaccinationStatus = "Expiring"
	VaxStatusRenewed      VaccinationStatus = "Renewed"
)

// StaffVaccination tracks vaccination workflow
type StaffVaccination struct {
	ID       uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	StaffID  uuid.UUID  `gorm:"type:uuid;not null" json:"staff_id"`
	Staff    *PSPStaff  `gorm:"foreignKey:StaffID" json:"staff,omitempty"`

	VaccineType    string            `gorm:"not null" json:"vaccine_type"` // HepatitisB, HepatitisC, Tetanus
	WorkflowStatus VaccinationStatus `gorm:"type:varchar(20);default:'Due'" json:"workflow_status"`

	// Verb: schedule
	DueDate       *time.Time `json:"due_date,omitempty"`
	ScheduledDate *time.Time `json:"scheduled_date,omitempty"`

	// Verb: administer
	AdministeredAt *time.Time `json:"administered_at,omitempty"`
	AdministeredBy string     `json:"administered_by,omitempty"` // Healthcare provider

	// Verb: record
	RecordedAt *time.Time `json:"recorded_at,omitempty"`
	RecordedBy *uuid.UUID `gorm:"type:uuid" json:"recorded_by,omitempty"`

	// Verb: renew
	RenewedAt *time.Time `json:"renewed_at,omitempty"`

	// Certificate
	CertificateURL string     `json:"certificate_url,omitempty"`
	BatchNumber    string     `json:"batch_number,omitempty"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	NextDueDate    *time.Time `json:"next_due_date,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Section 6: Reporting Workflow
// -----------------------------------------------------------------------------

// MonthlyReportStatus represents workflow states
type MonthlyReportStatus string

const (
	MonthlyStatusDraft       MonthlyReportStatus = "Draft"
	MonthlyStatusInProgress  MonthlyReportStatus = "InProgress"
	MonthlyStatusSubmitted   MonthlyReportStatus = "Submitted"
	MonthlyStatusUnderReview MonthlyReportStatus = "UnderReview"
	MonthlyStatusAccepted    MonthlyReportStatus = "Accepted"
	MonthlyStatusRejected    MonthlyReportStatus = "Rejected"
)

// MonthlyReport tracks monthly reporting workflow
type MonthlyReport struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	ReportMonth int `gorm:"not null" json:"report_month"` // 1-12
	ReportYear  int `gorm:"not null" json:"report_year"`

	WorkflowStatus MonthlyReportStatus `gorm:"type:varchar(20);default:'Draft'" json:"workflow_status"`

	// Verb: prepare
	PreparedBy *uuid.UUID `gorm:"type:uuid" json:"prepared_by,omitempty"`

	// Verb: submit
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	SubmittedBy *uuid.UUID `gorm:"type:uuid" json:"submitted_by,omitempty"`

	// Verb: review
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
	ReviewedBy *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`

	// Verb: accept
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`

	// Report Sections - Verb: collect, record, report
	WasteQuantitySubmitted bool    `gorm:"default:false" json:"waste_quantity_submitted"`
	WasteVolumeM3          float64 `json:"waste_volume_m3"`
	WasteWeightTons        float64 `json:"waste_weight_tons"`

	// Verb: track, report
	EnlistmentsSubmitted bool `gorm:"default:false" json:"enlistments_submitted"`
	NewEnlistments       int  `json:"new_enlistments"`

	// Verb: submit
	BankStatementSubmitted bool   `gorm:"default:false" json:"bank_statement_submitted"`
	BankStatementURL       string `json:"bank_statement_url,omitempty"`

	// Verb: track, report
	HospitalDebtsSubmitted bool    `gorm:"default:false" json:"hospital_debts_submitted"`
	HospitalDebtTotal      float64 `json:"hospital_debt_total"`

	// Verb: issue, collect
	InvoicesIssued    int     `json:"invoices_issued"`
	InvoicesCollected int     `json:"invoices_collected"`
	CollectionRate    float64 `json:"collection_rate"`

	// Compliance
	Deadline        *time.Time `json:"deadline,omitempty"`
	SubmittedOnTime bool       `gorm:"default:false" json:"submitted_on_time"`
	LateDays        int        `json:"late_days"`
	LatePenalty     float64    `json:"late_penalty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NonComplianceStatus represents workflow states
type NonComplianceStatus string

const (
	NCStatusIdentified    NonComplianceStatus = "Identified"
	NCStatusReported      NonComplianceStatus = "Reported"
	NCStatusInvestigating NonComplianceStatus = "Investigating"
	NCStatusResolved      NonComplianceStatus = "Resolved"
	NCStatusEscalated     NonComplianceStatus = "Escalated"
)

// NonComplianceReport tracks non-compliant facility reporting
type NonComplianceReport struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	FacilityName    string `gorm:"not null" json:"facility_name"`
	FacilityType    string `json:"facility_type"` // Hospital, Clinic, Lab, Other
	FacilityAddress string `json:"facility_address"`
	FacilityPhone   string `json:"facility_phone"`
	ViolationType   string `json:"violation_type"` // NoContract, WasteSegregation, Overdue, Other

	WorkflowStatus NonComplianceStatus `gorm:"type:varchar(20);default:'Identified'" json:"workflow_status"`

	// Verb: identify
	IdentifiedAt *time.Time `json:"identified_at,omitempty"`
	IdentifiedBy *uuid.UUID `gorm:"type:uuid" json:"identified_by,omitempty"`

	// Verb: report
	ReportedAt         *time.Time `json:"reported_at,omitempty"`
	ReportedTo         *uuid.UUID `gorm:"type:uuid" json:"reported_to,omitempty"`
	AcknowledgementRef string     `json:"acknowledgement_ref,omitempty"`

	// Resolution
	ResolutionDate  *time.Time `json:"resolution_date,omitempty"`
	ResolutionNotes string     `json:"resolution_notes,omitempty"`
	ResolvedBy      *uuid.UUID `gorm:"type:uuid" json:"resolved_by,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Section 10: Customer Service Workflow
// -----------------------------------------------------------------------------

// ComplaintStatus represents workflow states
type ComplaintStatus string

const (
	ComplaintStatusReceived      ComplaintStatus = "Received"
	ComplaintStatusAcknowledged  ComplaintStatus = "Acknowledged"
	ComplaintStatusInvestigating ComplaintStatus = "Investigating"
	ComplaintStatusResolved      ComplaintStatus = "Resolved"
	ComplaintStatusClosed        ComplaintStatus = "Closed"
	ComplaintStatusEscalated     ComplaintStatus = "Escalated"
)

// CustomerComplaint tracks complaint handling workflow (24hr SLA)
type CustomerComplaint struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	CustomerID      *uuid.UUID `gorm:"type:uuid" json:"customer_id,omitempty"`
	CustomerName    string     `json:"customer_name"`
	CustomerPhone   string     `json:"customer_phone"`
	CustomerAddress string     `json:"customer_address"`
	CustomerEmail   string     `json:"customer_email"`

	ComplaintType  string          `json:"complaint_type"` // MissedCollection, LateCollection, Damage, Staff, Billing, Other
	Description    string          `json:"description"`
	WorkflowStatus ComplaintStatus `gorm:"type:varchar(20);default:'Received'" json:"workflow_status"`

	// Verb: receive
	ReceivedAt  *time.Time `json:"received_at,omitempty"`
	ReceivedVia string     `json:"received_via"` // Phone, App, Email, WalkIn

	// Verb: acknowledge
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`

	// Verb: respond (24hr SLA)
	RespondedAt   *time.Time `json:"responded_at,omitempty"`
	ResponseHours float64    `json:"response_hours"`               // Time to first response
	SLAMet        bool       `gorm:"default:false" json:"sla_met"` // â‰¤ 24 hours?

	// Resolution
	AssignedTo      *uuid.UUID `gorm:"type:uuid" json:"assigned_to,omitempty"`
	InvestigatedAt  *time.Time `json:"investigated_at,omitempty"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	ResolutionNotes string     `json:"resolution_notes,omitempty"`

	// Verb: notify
	CustomerNotified  bool `gorm:"default:false" json:"customer_notified"`
	CustomerSatisfied bool `gorm:"default:false" json:"customer_satisfied"`
	FeedbackScore     int  `json:"feedback_score"` // 1-5

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CustomerInquiry tracks inquiry handling
type CustomerInquiry struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`

	InquiryType    string `json:"inquiry_type"`    // Billing, Schedule, NewService, General
	InquiryChannel string `json:"inquiry_channel"` // Phone, App, Email, WalkIn
	Description    string `json:"description"`

	WorkflowStatus string `gorm:"default:'Received'" json:"workflow_status"` // Received, Responded, Closed

	// Verb: receive
	ReceivedAt *time.Time `json:"received_at,omitempty"`

	// Verb: respond
	RespondedAt   *time.Time `json:"responded_at,omitempty"`
	ResponseHours float64    `json:"response_hours"`
	RespondedBy   *uuid.UUID `gorm:"type:uuid" json:"responded_by,omitempty"`
	ResponseNotes string     `json:"response_notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -----------------------------------------------------------------------------
// Table Name Overrides
// -----------------------------------------------------------------------------

func (PSPRegistration) TableName() string            { return "psp_registrations" }
func (PSPWardAssignment) TableName() string          { return "psp_ward_assignments" }
func (VehicleInspection) TableName() string          { return "vehicle_inspections" }
func (VehicleDailyLog) TableName() string            { return "vehicle_daily_logs" }
func (RoutePlanSubmission) TableName() string        { return "route_plan_submissions" }
func (MedicalVehicleRegistration) TableName() string { return "medical_vehicle_registrations" }
func (MedicalWasteDropoff) TableName() string        { return "medical_waste_dropoffs" }
func (StaffPPEInspection) TableName() string         { return "staff_ppe_inspections" }
func (StaffVaccination) TableName() string           { return "staff_vaccinations" }
func (MonthlyReport) TableName() string              { return "monthly_reports" }
func (NonComplianceReport) TableName() string        { return "non_compliance_reports" }
func (CustomerComplaint) TableName() string          { return "customer_complaints" }
func (CustomerInquiry) TableName() string            { return "customer_inquiries" }
