package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// =============================================================================
// PSP (Private Sector Participant) Models
// Based on LAWMA Standard Operating Procedures
// =============================================================================

// PSPCompany represents a registered waste management company (PSP)
type PSPCompany struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  *uuid.UUID `gorm:"type:uuid" json:"tenant_id"` // Multi-tenant support
	Code      string     `gorm:"unique" json:"code"`         // LAWMA registration code
	Name      string     `gorm:"not null" json:"name"`       // From Excel: "THE NEXT INFRASTRUCTURE LTD"
	LegalName string     `json:"legal_name"`                 // Full legal/registered name
	RCNumber  string     `json:"rc_number"`                  // CAC registration number
	TaxID     string     `json:"tax_id"`                     // TIN

	// Contact Info
	PrimaryPhone   string `json:"primary_phone"` // From Excel: "8023518511"
	SecondaryPhone string `json:"secondary_phone"`
	Email          string `json:"email"`
	Website        string `json:"website"`

	// Address
	AddressID  *uuid.UUID    `gorm:"type:uuid" json:"address_id"`
	Address    *WasteAddress `gorm:"foreignKey:AddressID" json:"address,omitempty"`
	OfficeArea string        `json:"office_area"` // LGA where office is located

	// LAWMA Registration
	LAWMALicense      string     `json:"lawma_license"` // License number
	LicenseIssueDate  *time.Time `json:"license_issue_date"`
	LicenseExpiryDate *time.Time `json:"license_expiry_date"`
	LicenseStatus     string     `gorm:"default:'Active'" json:"license_status"` // Active, Expired, Suspended, Revoked

	// Company Details
	YearEstablished int `json:"year_established"`
	EmployeeCount   int `json:"employee_count"`
	FleetSize       int `json:"fleet_size"` // Number of vehicles

	// Status
	Status     string     `gorm:"default:'Active'" json:"status"` // Active, Inactive, Suspended
	IsVerified bool       `gorm:"default:false" json:"is_verified"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	VerifiedBy *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`

	// Associations
	ServiceAreas []PSPServiceArea `gorm:"foreignKey:PSPID" json:"service_areas,omitempty"`
	Staff        []PSPStaff       `gorm:"foreignKey:PSPID" json:"staff,omitempty"`
	Fleet        []PSPFleet       `gorm:"foreignKey:PSPID" json:"fleet,omitempty"`
	Compliance   []PSPCompliance  `gorm:"foreignKey:PSPID" json:"compliance,omitempty"`
	Performance  []PSPPerformance `gorm:"foreignKey:PSPID" json:"performance,omitempty"`

	// Metadata
	SourceDocument string         `json:"source_document"` // e.g., "LAWMA PSP Directory 2022"
	Notes          string         `json:"notes"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// PSPServiceArea links a PSP to their assigned wards/LGAs
type PSPServiceArea struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	// Location
	LGA  string `gorm:"not null" json:"lga"`  // "AGBADO OKE ODO", "IRU/VI", etc.
	LCDA string `json:"lcda"`                 // Local Council Development Area
	Ward string `gorm:"not null" json:"ward"` // "KOFO ABAYOMI STR. VI", "ABORU I", etc.

	// Assignment Details
	AssignedDate *time.Time `json:"assigned_date"`
	ExpiryDate   *time.Time `json:"expiry_date"`
	Status       string     `gorm:"default:'Active'" json:"status"` // Active, Expired, Transferred

	// Source
	SourceDocument string `json:"source_document"` // "LAWMA PSP Directory 2022"

	// Exclusivity
	IsExclusive bool `gorm:"default:false" json:"is_exclusive"` // Has exclusive rights to this ward

	// Stats
	BuildingCount   int     `json:"building_count"`   // Number of buildings in this ward
	EstimatedVolume float64 `json:"estimated_volume"` // mآ³ per week

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PSPFleet links PSP's vehicles to the Vehicle table
type PSPFleet struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	// Vehicle Link
	VehicleID uuid.UUID `gorm:"type:uuid;not null" json:"vehicle_id"`
	Vehicle   *Vehicle  `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`

	// Ownership
	OwnershipType string     `gorm:"default:'Owned'" json:"ownership_type"` // Owned, Leased, LAWMA-Assigned
	LeaseFromID   *uuid.UUID `gorm:"type:uuid" json:"lease_from_id"`        // FK to Supplier if leased
	LeaseFrom     *Supplier  `gorm:"foreignKey:LeaseFromID" json:"lease_from,omitempty"`

	// Assignment
	AssignedDriverID *uuid.UUID `gorm:"type:uuid" json:"assigned_driver_id"` // FK to PSPStaff
	AssignedRouteID  *uuid.UUID `gorm:"type:uuid" json:"assigned_route_id"`  // FK to CollectionRoute

	// LAWMA Compliance (per SOP Section 3)
	LAWMAColorCoding   bool       `gorm:"default:false" json:"lawma_color_coding"` // Meets color coding requirement
	LAWMAInscription   bool       `gorm:"default:false" json:"lawma_inscription"`  // Has required inscriptions
	LAWMAApproved      bool       `gorm:"default:false" json:"lawma_approved"`
	ApprovalDate       *time.Time `json:"approval_date,omitempty"`
	LastInspectionDate *time.Time `json:"last_inspection_date,omitempty"`
	NextInspectionDate *time.Time `json:"next_inspection_date,omitempty"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PSPStaff tracks drivers and field staff for a PSP
type PSPStaff struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	// Personal Info
	FullName    string     `gorm:"not null" json:"full_name"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email"`
	NIN         string     `json:"nin"` // National ID Number
	DateOfBirth *time.Time `json:"date_of_birth"`
	Gender      string     `json:"gender"`
	PhotoURL    string     `json:"photo_url"`

	// Employment
	EmployeeCode    string     `json:"employee_code"`
	Role            string     `gorm:"not null" json:"role"`                      // Driver, Loader, Supervisor, Admin
	EmploymentType  string     `gorm:"default:'FullTime'" json:"employment_type"` // FullTime, PartTime, Contract
	HireDate        *time.Time `json:"hire_date"`
	TerminationDate *time.Time `json:"termination_date,omitempty"`
	Status          string     `gorm:"default:'Active'" json:"status"` // Active, Inactive, Terminated

	// PPE Compliance (per LAWMA SOP Section 5)
	HasPPE         bool       `gorm:"default:false" json:"has_ppe"` // Personal Protective Equipment
	PPELastChecked *time.Time `json:"ppe_last_checked,omitempty"`
	HasBoots       bool       `gorm:"default:false" json:"has_boots"`
	HasApron       bool       `gorm:"default:false" json:"has_apron"`
	HasUniform     bool       `gorm:"default:false" json:"has_uniform"`
	HasNoseMask    bool       `gorm:"default:false" json:"has_nose_mask"`
	HasGloves      bool       `gorm:"default:false" json:"has_gloves"`

	// Health Compliance (per LAWMA SOP Section 5.2)
	HepatitisVaccine   bool       `gorm:"default:false" json:"hepatitis_vaccine"` // Hepatitis B & C
	TetanusVaccine     bool       `gorm:"default:false" json:"tetanus_vaccine"`
	VaccinationDate    *time.Time `json:"vaccination_date,omitempty"`
	NextVaccinationDue *time.Time `json:"next_vaccination_due,omitempty"`
	MedicalCertDate    *time.Time `json:"medical_cert_date,omitempty"`

	// Driver Specific
	LicenseNumber string     `json:"license_number,omitempty"`
	LicenseExpiry *time.Time `json:"license_expiry,omitempty"`
	LicenseClass  string     `json:"license_class,omitempty"` // C, E (for trucks)

	// Emergency Contact
	EmergencyContactName  string `json:"emergency_contact_name"`
	EmergencyContactPhone string `json:"emergency_contact_phone"`

	Notes     string         `json:"notes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// PSPCompliance tracks regulatory compliance requirements per PSP
type PSPCompliance struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	// Requirement
	RequirementType string `gorm:"not null" json:"requirement_type"` // License, Insurance, VehicleInspection, StaffPPE, OperatingHours, ColorCoding
	RequirementName string `gorm:"not null" json:"requirement_name"`
	Description     string `json:"description"`
	Category        string `json:"category"` // LAWMA, LASEPA, Federal, General

	// Status
	ComplianceStatus string     `gorm:"default:'Pending'" json:"compliance_status"` // Compliant, NonCompliant, Pending, Expired
	LastCheckedDate  *time.Time `json:"last_checked_date,omitempty"`
	NextDueDate      *time.Time `json:"next_due_date,omitempty"`

	// Evidence
	DocumentURL string `json:"document_url,omitempty"` // Proof document
	VerifiedBy  string `json:"verified_by,omitempty"`  // Staff who verified

	// Issues
	ViolationCount    int        `gorm:"default:0" json:"violation_count"`
	LastViolationDate *time.Time `json:"last_violation_date,omitempty"`
	PenaltyAmount     float64    `json:"penalty_amount"`
	PenaltyPaid       bool       `gorm:"default:false" json:"penalty_paid"`

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PSPPerformance tracks monthly KPIs per PSP
type PSPPerformance struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID *uuid.UUID  `gorm:"type:uuid" json:"tenant_id"`
	PSPID    uuid.UUID   `gorm:"type:uuid;not null" json:"psp_id"`
	PSP      *PSPCompany `gorm:"foreignKey:PSPID" json:"psp,omitempty"`

	// Period
	Month int `gorm:"not null" json:"month"` // 1-12
	Year  int `gorm:"not null" json:"year"`

	// Collection Metrics
	ScheduledCollections int     `json:"scheduled_collections"`
	CompletedCollections int     `json:"completed_collections"`
	MissedCollections    int     `json:"missed_collections"`
	CollectionRate       float64 `json:"collection_rate"` // % completed

	// Volume
	TotalVolumeCollected float64 `json:"total_volume_collected"` // mآ³
	TotalWeightCollected float64 `json:"total_weight_collected"` // tons

	// Customer Feedback
	ComplaintsReceived int     `json:"complaints_received"`
	ComplaintsResolved int     `json:"complaints_resolved"`
	CustomerRating     float64 `json:"customer_rating"` // 1-5

	// Billing
	TotalBilled          float64 `json:"total_billed"`
	TotalCollected       float64 `json:"total_collected"`
	CollectionEfficiency float64 `json:"collection_efficiency"` // %

	// Compliance
	PPEComplianceRate     float64 `json:"ppe_compliance_rate"`     // % of staff with proper PPE
	VehicleComplianceRate float64 `json:"vehicle_compliance_rate"` // % of vehicles passing inspection

	// LAWMA Score
	LAWMAScore   float64 `json:"lawma_score"`   // 0-100
	LAWMARanking int     `json:"lawma_ranking"` // Ranking among all PSPs

	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SOPRequirement represents a LAWMA SOP requirement that PSPs must comply with
type SOPRequirement struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"unique" json:"code"`      // e.g., "SOP-3.1", "SOP-5.2"
	Section     string    `gorm:"not null" json:"section"` // e.g., "Vehicle Requirements", "Personnel"
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`                           // Vehicle, Personnel, Collection, Medical, Reporting
	Priority    string    `gorm:"default:'Required'" json:"priority"` // Required, Recommended, Optional
	Frequency   string    `json:"frequency"`                          // Daily, Weekly, Monthly, Annually, OneTime
	AppliesTo   string    `json:"applies_to"`                         // PSP, Driver, Vehicle, All
	IsActive    bool      `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName overrides
func (PSPCompany) TableName() string     { return "psp_companies" }
func (PSPServiceArea) TableName() string { return "psp_service_areas" }
func (PSPFleet) TableName() string       { return "psp_fleet" }
func (PSPStaff) TableName() string       { return "psp_staff" }
func (PSPCompliance) TableName() string  { return "psp_compliance" }
func (PSPPerformance) TableName() string { return "psp_performance" }
func (SOPRequirement) TableName() string { return "sop_requirements" }
