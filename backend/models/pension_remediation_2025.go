package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// COMPLIANCE REMEDIATION (Section 10)
// ==========================================

// PensionComplianceRemediation tracks the exit strategy for non-compliant assets
type PensionComplianceRemediation struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Link to the violation
	ViolationID  uuid.UUID `gorm:"type:uuid;not null;index" json:"violation_id"` // FK to ComplianceViolation or PensionInvestmentCheck
	InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`

	// Remediation Strategy (Section 10.5)
	BreachType string    `gorm:"size:50" json:"breach_type"` // LIMIT_BREACH, RATING_DOWNGRADE
	DetectedAt time.Time `json:"detected_at"`
	DeadlineAt time.Time `json:"deadline_at"` // e.g., DetectedAt + 90 days

	ActionPlan     string     `gorm:"type:text" json:"action_plan"`            // e.g., "Gradual sell-down to avoid market impact"
	Status         string     `gorm:"size:30;default:'PENDING'" json:"status"` // PENDING, IN_PROGRESS, COMPLETED, WAIVED
	CompletionDate *time.Time `json:"completion_date"`

	// Financial Impact
	InitialValue  float64 `gorm:"type:numeric(18,2)" json:"initial_value"`
	RealizedValue float64 `gorm:"type:numeric(18,2)" json:"realized_value"`
	ProfitLoss    float64 `gorm:"type:numeric(18,2)" json:"profit_loss"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionComplianceRemediation) TableName() string {
	return "pension_compliance_remediations"
}
