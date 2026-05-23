package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkHistory struct {
	ID               uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EmployeeID       uuid.UUID  `gorm:"type:uuid;not null" json:"employee_id"`
	CompanyName      string     `gorm:"not null" json:"company_name"`
	JobTitle         string     `gorm:"not null" json:"job_title"`
	StartDate        time.Time  `json:"start_date"`
	EndDate          *time.Time `json:"end_date"` // Nullable for current job
	Description      string     `json:"description"`
	Responsibilities string     `json:"responsibilities"`

	// PENCOM Appointment Classification (GL/APPT/01)
	IsFinancialSector  bool   `json:"is_financial_sector"`     // Company is in financial services
	IsSeniorManagement bool   `json:"is_senior_management"`    // Position is senior/top management
	Industry           string `gorm:"size:50" json:"industry"` // Banking, Insurance, Pensions, etc.

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
