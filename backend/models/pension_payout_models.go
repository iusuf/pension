package models

import (
	"time"

	"github.com/google/uuid"
)

// PensionPayoutSchedule represents a programmed withdrawal schedule for a retiree
type PensionPayoutSchedule struct {
	ID              uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ApplicationID   uuid.UUID `gorm:"type:uuid;not null;index" json:"application_id"`
	ContributorID   uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`
	FundID          uuid.UUID `gorm:"type:uuid;not null" json:"fund_id"`
	MonthlyAmount   float64   `gorm:"type:numeric(18,2)" json:"monthly_amount"`
	TotalMonths     int       `json:"total_months"` // Expected duration
	RemainingMonths int       `json:"remaining_months"`
	StartDate       time.Time `json:"start_date"`
	NextPayoutDate  time.Time `json:"next_payout_date"`
	BankAccount     string    `gorm:"size:20" json:"bank_account"`
	BankCode        string    `gorm:"size:10" json:"bank_code"`
	Status          string    `gorm:"size:20;default:'ACTIVE'" json:"status"` // ACTIVE, PAUSED, COMPLETED, CANCELLED
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// PensionPayoutRecord represents an individual payout transaction
type PensionPayoutRecord struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ScheduleID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"schedule_id"`
	PayoutMonth time.Time  `json:"payout_month"` // First of the month
	Amount      float64    `gorm:"type:numeric(18,2)" json:"amount"`
	UnitsDebit  float64    `gorm:"type:numeric(18,4)" json:"units_debit"`
	UnitPrice   float64    `gorm:"type:numeric(10,4)" json:"unit_price"`
	Status      string     `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING, PROCESSED, FAILED
	Reference   string     `gorm:"size:50" json:"reference"`                // Bank transfer reference
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	ErrorReason string     `gorm:"type:text" json:"error_reason,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName for PensionPayoutSchedule
func (PensionPayoutSchedule) TableName() string {
	return "pension_payout_schedules"
}

// TableName for PensionPayoutRecord
func (PensionPayoutRecord) TableName() string {
	return "pension_payout_records"
}
