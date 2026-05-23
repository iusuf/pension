package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PROXY VOTING & ASSET RIGHTS (Section 12)
// ==========================================

// PensionProxyVote records voting instructions for corporate actions
type PensionProxyVote struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`
	IssuerName   string    `gorm:"size:200" json:"issuer_name"`

	EventDate time.Time `json:"event_date"`                // Meeting or Corporate Action date
	EventType string    `gorm:"size:50" json:"event_type"` // AGM, EGM, CLASS_MEETING

	// Instructions sent to PFC (Section 12.1)
	ProposalSummary string    `gorm:"type:text" json:"proposal_summary"`
	Instruction     string    `gorm:"size:50" json:"instruction"` // FOR, AGAINST, ABSTAIN
	InstructionDate time.Time `json:"instruction_date"`

	// Compliance rationale
	Rationale string `gorm:"type:text" json:"rationale"` // "In best long-term interest of contributors"

	// Outcome
	OutcomeReached string `gorm:"type:text" json:"outcome_reached"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionProxyVote) TableName() string {
	return "pension_proxy_votes"
}
