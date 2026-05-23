package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Department represents a functional unit within the organization
type Department struct {
	ID   uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name string    `gorm:"unique;not null" json:"name"`
	Code string    `gorm:"unique" json:"code"` // e.g., "ENG", "HR"

	// Organizational Structure
	ManagerID *uuid.UUID `gorm:"type:uuid" json:"manager_id"`
	Manager   *Employee  `gorm:"foreignKey:ManagerID" json:"manager"`

	// Risk Independence (Section 5.1.2.4)
	DepartmentType      string      `gorm:"size:50" json:"department_type"` // RISK_MANAGEMENT, INVESTMENT, OPERATIONS, etc.
	ReportsToID         *uuid.UUID  `gorm:"type:uuid" json:"reports_to_id"` // Parent Department
	ReportsToDepartment *Department `gorm:"foreignKey:ReportsToID" json:"reports_to_department,omitempty"`
	HasBoardAccess      bool        `gorm:"default:false" json:"has_board_access"` // Direct Board reporting

	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// JobTitle represents a specific role or position
type JobTitle struct {
	ID               uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Title            string         `gorm:"unique;not null" json:"title"`
	DepartmentID     *uuid.UUID     `gorm:"type:uuid" json:"department_id"`
	Department       *Department    `gorm:"foreignKey:DepartmentID" json:"department"`
	GradeLevel       string         `json:"grade_level"` // e.g., "L1", "Senior", "Director"
	Description      string         `json:"description"`
	Responsibilities string         `json:"responsibilities"`
	Requirements     string         `json:"requirements"`
	Skills           string         `json:"skills"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// EmployeeType represents the employment contract type
type EmployeeType struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"unique;not null" json:"name"` // Full Time, Part Time, Contractor
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type EmploymentStatus struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"unique;not null" json:"name"` // Active, Terminated, Leave, etc.
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
