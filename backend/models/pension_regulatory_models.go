package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ==========================================
// PHASE 36: REGULATORY REPORTING MODELS
// ==========================================

// PensionRegulatoryReport represents a submitted regulatory report
type PensionRegulatoryReport struct {
	ID               uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportTypeID     uuid.UUID         `gorm:"type:uuid;not null" json:"report_type_id"`
	ReportType       PensionReportType `gorm:"foreignKey:ReportTypeID" json:"report_type,omitempty"`
	FundID           *uuid.UUID        `gorm:"type:uuid" json:"fund_id"`
	Fund             *PensionFund      `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	ReportingPeriod  string            `gorm:"size:20;not null" json:"reporting_period"` // e.g., "2024-Q4", "2024-12"
	Status           string            `gorm:"size:30;default:'draft'" json:"status"`    // draft, validated, submitted, accepted, rejected
	SubmissionDate   *time.Time        `json:"submission_date"`
	DueDate          time.Time         `json:"due_date"`
	ReferenceNumber  string            `gorm:"size:50" json:"reference_number"` // PenCom tracking number
	FilePath         string            `gorm:"size:500" json:"file_path"`       // Generated file location
	FileFormat       string            `gorm:"size:20" json:"file_format"`      // XML, Excel, PDF
	ValidationErrors datatypes.JSON    `gorm:"type:jsonb" json:"validation_errors"`
	SubmittedBy      *uuid.UUID        `gorm:"type:uuid" json:"submitted_by"`
	SubmittedAt      *time.Time        `json:"submitted_at"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// PensionReportType defines types of regulatory reports
type PensionReportType struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code          string    `gorm:"uniqueIndex;size:30;not null" json:"code"` // RMDS, MPR, QPR, etc.
	Name          string    `gorm:"size:200;not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	Regulator     string    `gorm:"size:50" json:"regulator"`   // PenCom, SEC, CBN
	Frequency     string    `gorm:"size:20" json:"frequency"`   // Daily, Weekly, Monthly, Quarterly, Annually
	DueDayOffset  int       `json:"due_day_offset"`             // Days after period end when report is due
	FileFormat    string    `gorm:"size:20" json:"file_format"` // XML, Excel, CSV
	SchemaVersion string    `gorm:"size:20" json:"schema_version"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

// PensionRMDSData represents Registration Member Data Submission fields
type PensionRMDSData struct {
	ID               uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID         uuid.UUID `gorm:"type:uuid;not null" json:"report_id"`
	ContributorID    uuid.UUID `gorm:"type:uuid" json:"contributor_id"`
	RSAPin           string    `gorm:"size:20" json:"rsa_pin"`
	FirstName        string    `gorm:"size:100" json:"first_name"`
	MiddleName       string    `gorm:"size:100" json:"middle_name"`
	LastName         string    `gorm:"size:100" json:"last_name"`
	DateOfBirth      time.Time `json:"date_of_birth"`
	Gender           string    `gorm:"size:10" json:"gender"`
	PhoneNumber      string    `gorm:"size:20" json:"phone_number"`
	Email            string    `gorm:"size:100" json:"email"`
	EmployerCode     string    `gorm:"size:20" json:"employer_code"`
	EmployerName     string    `gorm:"size:200" json:"employer_name"`
	RegistrationDate time.Time `json:"registration_date"`
	Status           string    `gorm:"size:20" json:"status"` // Active, Inactive, Deceased
	CreatedAt        time.Time `json:"created_at"`
}

// PensionMPRData represents Monthly Performance Report data
type PensionMPRData struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID           uuid.UUID `gorm:"type:uuid;not null" json:"report_id"`
	FundID             uuid.UUID `gorm:"type:uuid" json:"fund_id"`
	FundName           string    `gorm:"size:200" json:"fund_name"`
	FundType           string    `gorm:"size:50" json:"fund_type"`
	OpeningNAV         float64   `gorm:"type:numeric(20,4)" json:"opening_nav"`
	ClosingNAV         float64   `gorm:"type:numeric(20,4)" json:"closing_nav"`
	TotalContributions float64   `gorm:"type:numeric(20,4)" json:"total_contributions"`
	TotalWithdrawals   float64   `gorm:"type:numeric(20,4)" json:"total_withdrawals"`
	InvestmentIncome   float64   `gorm:"type:numeric(20,4)" json:"investment_income"`
	AdminFees          float64   `gorm:"type:numeric(20,4)" json:"admin_fees"`
	CustodianFees      float64   `gorm:"type:numeric(20,4)" json:"custodian_fees"`
	ReturnRate         float64   `gorm:"type:numeric(10,4)" json:"return_rate"` // Monthly return %
	YTDReturn          float64   `gorm:"type:numeric(10,4)" json:"ytd_return"`
	TotalMembers       int       `json:"total_members"`
	ActiveMembers      int       `json:"active_members"`
	CreatedAt          time.Time `json:"created_at"`
}

// PensionAssetAllocationReport for asset class breakdown reporting
type PensionAssetAllocationReport struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID      uuid.UUID `gorm:"type:uuid;not null" json:"report_id"`
	FundID        uuid.UUID `gorm:"type:uuid" json:"fund_id"`
	AssetClass    string    `gorm:"size:100" json:"asset_class"`
	MarketValue   float64   `gorm:"type:numeric(20,4)" json:"market_value"`
	CostValue     float64   `gorm:"type:numeric(20,4)" json:"cost_value"`
	AllocationPct float64   `gorm:"type:numeric(10,4)" json:"allocation_pct"`
	LimitPct      float64   `gorm:"type:numeric(10,4)" json:"limit_pct"`
	IsCompliant   bool      `json:"is_compliant"`
	CreatedAt     time.Time `json:"created_at"`
}

// PensionContributionReport for contribution remittance tracking
type PensionContributionReport struct {
	ID                uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID          uuid.UUID  `gorm:"type:uuid;not null" json:"report_id"`
	EmployerCode      string     `gorm:"size:20" json:"employer_code"`
	EmployerName      string     `gorm:"size:200" json:"employer_name"`
	ContributionMonth string     `gorm:"size:10" json:"contribution_month"` // YYYY-MM
	EmployeeCount     int        `json:"employee_count"`
	TotalEmployer     float64    `gorm:"type:numeric(20,4)" json:"total_employer"`
	TotalEmployee     float64    `gorm:"type:numeric(20,4)" json:"total_employee"`
	TotalVoluntary    float64    `gorm:"type:numeric(20,4)" json:"total_voluntary"`
	RemittanceDate    *time.Time `json:"remittance_date"`
	IsCompliant       bool       `json:"is_compliant"` // Remitted within 7 days of salary
	CreatedAt         time.Time  `json:"created_at"`
}

// BeforeCreate hooks
func (p *PensionRegulatoryReport) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionReportType) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionRMDSData) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionMPRData) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}
