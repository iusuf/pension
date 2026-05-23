package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ==========================================
// GOVERNANCE COMMITTEES (Section 1.7, 1.9)
// ==========================================

// PensionISCMeeting tracks Investment Strategy Committee meetings and decisions
type PensionISCMeeting struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	MeetingID uuid.UUID `gorm:"type:uuid;not null;index" json:"meeting_id"` // Link to general BODMeeting

	// Section 1.7 highlights
	StrategicAssetAllocation datatypes.JSON `gorm:"type:jsonb" json:"strategic_asset_allocation"` // Approved weights
	TacticalAssetAllocation  datatypes.JSON `gorm:"type:jsonb" json:"tactical_asset_allocation"`  // Short-term tilts

	MinutesSummary string `gorm:"type:text" json:"minutes_summary"`
	QuorumAchieved bool   `json:"quorum_achieved"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionISCMeeting) TableName() string {
	return "pension_isc_meetings"
}

// PensionRiskManagementReport tracks quarterly risk reports (Section 1.9)
type PensionRiskManagementReport struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	ReportingPeriod string    `gorm:"size:20;not null" json:"reporting_period"` // e.g., 2025-Q1
	ReportDate      time.Time `json:"report_date"`

	// Risk metrics summary
	ValueAtRisk       float64 `gorm:"type:numeric(18,2)" json:"value_at_risk"`
	StressTestResults string  `gorm:"type:text" json:"stress_test_results"`
	ComplianceStatus  string  `gorm:"size:50" json:"compliance_status"` // COMPLIANT, BREACH_DETECTED

	SubmittedToBoard bool       `json:"submitted_to_board"`
	BoardReviewDate  *time.Time `json:"board_review_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionRiskManagementReport) TableName() string {
	return "pension_risk_management_reports"
}
