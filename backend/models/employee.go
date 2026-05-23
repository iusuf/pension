package models

import (
	"time"
	"pensionapp/backend/crypto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Employee struct {
	ID                 uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID             uuid.UUID         `gorm:"type:uuid;unique;not null" json:"user_id"`
	User               User              `gorm:"foreignKey:UserID" json:"user"`
	FirstName          string            `gorm:"not null" json:"first_name"`
	LastName           string            `gorm:"not null" json:"last_name"`
	DepartmentID       *uuid.UUID        `gorm:"type:uuid" json:"department_id"`
	Department         *Department       `gorm:"foreignKey:DepartmentID" json:"department"`
	JobTitleID         *uuid.UUID        `gorm:"type:uuid" json:"job_title_id"`
	JobTitle           *JobTitle         `gorm:"foreignKey:JobTitleID" json:"job_title"`
	EmployeeTypeID     *uuid.UUID        `gorm:"type:uuid" json:"employee_type_id"`
	EmployeeType       *EmployeeType     `gorm:"foreignKey:EmployeeTypeID" json:"employee_type"`
	ManagerID          *uuid.UUID        `gorm:"type:uuid" json:"manager_id"`
	Manager            *Employee         `gorm:"foreignKey:ManagerID" json:"manager"`
	StartDate          time.Time         `json:"start_date"`
	EmploymentStatusID *uuid.UUID        `gorm:"type:uuid" json:"employment_status_id"`
	EmploymentStatus   *EmploymentStatus `gorm:"foreignKey:EmploymentStatusID" json:"employment_status"`

	EmployeeIDNumber string                     `gorm:"unique" json:"employee_id_number"`
	MedicalInfo      *EmployeeMedicalInfo       `gorm:"foreignKey:EmployeeID" json:"medical_info,omitempty"`
	EducationHistory []EmployeeEducationHistory `gorm:"foreignKey:EmployeeID" json:"education_history,omitempty"`
	DraftData        map[string]interface{}     `gorm:"serializer:json" json:"draft_data"`

	// Sensitive Fields (Encrypted at rest)
	NationalID     string `json:"national_id,omitempty"`     // Encrypted
	PassportNumber string `json:"passport_number,omitempty"` // Encrypted
	BankDetails    string `json:"bank_details,omitempty"`    // Encrypted (JSON string)
	Salary         string `json:"salary,omitempty"`          // Encrypted

	// GDPR/Compliance Fields
	DataRetentionUntil *time.Time `json:"data_retention_until,omitempty"`
	ConsentGiven       bool       `json:"consent_given"`

	Addresses   []Address         `gorm:"foreignKey:EmployeeID" json:"addresses"`
	Contacts    []EmployeeContact `gorm:"foreignKey:EmployeeID" json:"contacts"`
	NextOfKin   []NextOfKin       `gorm:"foreignKey:EmployeeID" json:"next_of_kin"`
	References  []Reference       `gorm:"foreignKey:EmployeeID" json:"references"`
	WorkHistory []WorkHistory     `gorm:"foreignKey:EmployeeID" json:"work_history"`
	DOB         time.Time         `json:"dob"`
	PhotoURL    string            `json:"photo_url,omitempty"`

	// Google Drive Integration
	DriveFolderID string `json:"drive_folder_id,omitempty"` // Employee's Drive folder ID
	DrivePhotoID  string `json:"drive_photo_id,omitempty"`  // Photo file ID in Drive
	DriveResumeID string `json:"drive_resume_id,omitempty"` // Resume file ID in Drive
	ResumeURL     string `json:"resume_url,omitempty"`      // Local resume path

	// Onboarding & Workflow
	OnboardingStatus       string     `gorm:"default:'pending'" json:"onboarding_status"` // pending, in_progress, completed
	EmploymentAssignmentID *uuid.UUID `gorm:"type:uuid" json:"employment_assignment_id"`
	CurrentWorkflowID      string     `json:"current_workflow_id,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeSave encrypts sensitive fields before saving to database
func (e *Employee) BeforeSave(tx *gorm.DB) error {
	var err error

	if e.NationalID != "" {
		e.NationalID, err = crypto.Encrypt(e.NationalID)
		if err != nil {
			return err
		}
	}
	if e.PassportNumber != "" {
		e.PassportNumber, err = crypto.Encrypt(e.PassportNumber)
		if err != nil {
			return err
		}
	}
	if e.BankDetails != "" {
		e.BankDetails, err = crypto.Encrypt(e.BankDetails)
		if err != nil {
			return err
		}
	}
	if e.Salary != "" {
		e.Salary, err = crypto.Encrypt(e.Salary)
		if err != nil {
			return err
		}
	}
	return nil
}

// AfterFind decrypts sensitive fields after retrieving from database
func (e *Employee) AfterFind(tx *gorm.DB) error {
	var err error

	if e.NationalID != "" {
		e.NationalID, err = crypto.Decrypt(e.NationalID)
		if err != nil {
			return err
		}
	}
	if e.PassportNumber != "" {
		e.PassportNumber, err = crypto.Decrypt(e.PassportNumber)
		if err != nil {
			return err
		}
	}
	if e.BankDetails != "" {
		e.BankDetails, err = crypto.Decrypt(e.BankDetails)
		if err != nil {
			return err
		}
	}
	if e.Salary != "" {
		e.Salary, err = crypto.Decrypt(e.Salary)
		if err != nil {
			return err
		}
	}
	return nil
}

// MaskSensitiveData removes sensitive fields for unauthorized access
func (e *Employee) MaskSensitiveData() {
	e.NationalID = ""
	e.PassportNumber = ""
	e.BankDetails = ""
	e.Salary = ""
}

type EmployeeMedicalInfo struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EmployeeID            uuid.UUID      `gorm:"type:uuid;not null" json:"employee_id"`
	BloodGroup            string         `json:"blood_group"`
	Genotype              string         `json:"genotype"`
	Allergies             []string       `gorm:"serializer:json" json:"allergies"`
	MedicalConditions     []string       `gorm:"serializer:json" json:"medical_conditions"`
	EmergencyContact      string         `json:"emergency_contact"`
	PreEmploymentTestDate *time.Time     `json:"pre_employment_test_date"`
	TestResults           string         `json:"test_results"`
	Notes                 string         `json:"notes"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`
}

type EmployeeEducationHistory struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EmployeeID        uuid.UUID      `gorm:"type:uuid;not null" json:"employee_id"`
	Institution       string         `gorm:"not null" json:"institution"`
	Degree            string         `json:"degree"`
	FieldOfStudy      string         `json:"field_of_study"`
	StartDate         *time.Time     `json:"start_date"`
	EndDate           *time.Time     `json:"end_date"`
	Grade             string         `json:"grade"`
	IsVerified        bool           `gorm:"default:false" json:"is_verified"`
	VerificationNotes string         `json:"verification_notes"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
