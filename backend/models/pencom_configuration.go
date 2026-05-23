package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PENCOM CONFIGURATION MODEL
// Database-driven configuration for PENCOM guidelines
// Allows runtime changes without code deploys
// ==========================================

// PencomConfiguration stores regulatory configuration values
// with effective date range and audit trail
type PencomConfiguration struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;index" json:"tenant_id"` // Optional: tenant-specific overrides

	// Configuration key (e.g., "PLANNED_VACANCY_NOTICE_DAYS")
	ConfigKey string `gorm:"size:100;not null;index" json:"config_key"`

	// Value as string (parsed based on data type)
	ConfigValue string `gorm:"not null" json:"config_value"`
	DataType    string `gorm:"size:20;default:'int'" json:"data_type"` // int, string, bool, float

	// Description and source
	Description   string `gorm:"type:text" json:"description"`
	RegulatoryRef string `gorm:"size:100" json:"regulatory_ref"` // e.g., "GL/APPT/01 Section 3.2"

	// Effective date range for historical compliance
	EffectiveFrom time.Time  `gorm:"not null;index" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"` // NULL = currently active

	// Audit trail
	CreatedBy uuid.UUID  `gorm:"type:uuid" json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedBy *uuid.UUID `gorm:"type:uuid" json:"updated_by"`
	UpdatedAt time.Time  `json:"updated_at"`

	// Reason for change (for audit)
	ChangeReason string `gorm:"type:text" json:"change_reason"`
}

func (PencomConfiguration) TableName() string {
	return "pencom_configurations"
}

// ==========================================
// CONFIGURATION KEYS
// ==========================================

const (
	// Vacancy notification timelines (values in days)
	ConfigKeyPlannedVacancyNoticeDays = "PLANNED_VACANCY_NOTICE_DAYS"
	ConfigKeySuddenVacancyNoticeDays  = "SUDDEN_VACANCY_NOTICE_DAYS"

	// Acting appointment limits (value in months)
	ConfigKeyActingAppointmentMonths = "ACTING_APPOINTMENT_MONTHS"

	// Enforcement timelines (value in days)
	ConfigKeyEnforcementGraceDays = "ENFORCEMENT_GRACE_DAYS"

	// Experience requirements (values in years)
	ConfigKeyMDTotalExperience     = "MD_TOTAL_EXPERIENCE"
	ConfigKeyMDFinancialSectorExp  = "MD_FINANCIAL_SECTOR_EXP"
	ConfigKeyMDSeniorMgmtExp       = "MD_SENIOR_MGMT_EXP"
	ConfigKeyEDTotalExperience     = "ED_TOTAL_EXPERIENCE"
	ConfigKeyEDFinancialSectorExp  = "ED_FINANCIAL_SECTOR_EXP"
	ConfigKeyEDSeniorMgmtExp       = "ED_SENIOR_MGMT_EXP"
	ConfigKeyHODTotalExperience    = "HOD_TOTAL_EXPERIENCE"
	ConfigKeyHODFinancialSectorExp = "HOD_FINANCIAL_SECTOR_EXP"
	ConfigKeyHODSeniorMgmtExp      = "HOD_SENIOR_MGMT_EXP"

	// References requirement
	ConfigKeyMinReferencesRequired = "MIN_REFERENCES_REQUIRED"
)

// DefaultPencomConfigs returns the default configurations from GL/APPT/01 (February 2005)
// These are used as fallback if no database config exists
func DefaultPencomConfigs() map[string]ConfigDefault {
	return map[string]ConfigDefault{
		ConfigKeyPlannedVacancyNoticeDays: {Value: 90, Description: "Days advance notice for planned exits", Ref: "GL/APPT/01 3.2.1"},
		ConfigKeySuddenVacancyNoticeDays:  {Value: 14, Description: "Days to notify after sudden exit", Ref: "GL/APPT/01 3.3.2"},
		ConfigKeyActingAppointmentMonths:  {Value: 6, Description: "Maximum months for acting appointments", Ref: "GL/APPT/01 3.2.3"},
		ConfigKeyEnforcementGraceDays:     {Value: 1, Description: "Days to vacate after rejection", Ref: "GL/APPT/01 3.3.3"},
		ConfigKeyMDTotalExperience:        {Value: 15, Description: "MD minimum total experience years", Ref: "GL/APPT/01 2.1.1.2"},
		ConfigKeyMDFinancialSectorExp:     {Value: 12, Description: "MD minimum financial sector years", Ref: "GL/APPT/01 2.1.1.2"},
		ConfigKeyMDSeniorMgmtExp:          {Value: 8, Description: "MD minimum senior mgmt years", Ref: "GL/APPT/01 2.1.1.2"},
		ConfigKeyEDTotalExperience:        {Value: 12, Description: "ED minimum total experience years", Ref: "GL/APPT/01 2.1.2.2"},
		ConfigKeyEDFinancialSectorExp:     {Value: 10, Description: "ED minimum financial sector years", Ref: "GL/APPT/01 2.1.2.2"},
		ConfigKeyEDSeniorMgmtExp:          {Value: 6, Description: "ED minimum senior mgmt years", Ref: "GL/APPT/01 2.1.2.2"},
		ConfigKeyHODTotalExperience:       {Value: 10, Description: "HOD minimum total experience years", Ref: "GL/APPT/01 2.1.3.2"},
		ConfigKeyHODFinancialSectorExp:    {Value: 8, Description: "HOD minimum financial sector years", Ref: "GL/APPT/01 2.1.3.2"},
		ConfigKeyHODSeniorMgmtExp:         {Value: 4, Description: "HOD minimum senior mgmt years", Ref: "GL/APPT/01 2.1.3.2"},
		ConfigKeyMinReferencesRequired:    {Value: 2, Description: "Minimum verified references required", Ref: "GL/APPT/01 2.2.1"},
	}
}

// ConfigDefault holds default configuration value and metadata
type ConfigDefault struct {
	Value       int
	Description string
	Ref         string
}
