package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PERFORMANCE REPORTING (Section 11.7)
// ==========================================

// PensionFundPerformanceHistory tracks monthly performance for publication
type PensionFundPerformanceHistory struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID   uuid.UUID `gorm:"type:uuid;not null;index" json:"fund_id"`
	FundType string    `gorm:"size:20;not null" json:"fund_type"` // FUND_I to FUND_VII

	MonthYear time.Time `gorm:"not null;index" json:"month_year"` // Start of the month

	// Performance Metrics
	RateOfReturn    float64 `gorm:"type:numeric(10,6)" json:"rate_of_return"` // e.g., 0.1250 = 12.5%
	BenchmarkReturn float64 `gorm:"type:numeric(10,6)" json:"benchmark_return"`
	Outperformance  float64 `gorm:"type:numeric(10,6)" json:"outperformance"`

	// Publication tracking (Section 11.7 - before 10th of next month)
	IsPublished      bool       `json:"is_published"`
	PublicationDate  *time.Time `json:"publication_date"`
	PublishedWebsite string     `gorm:"size:255" json:"published_website"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionFundPerformanceHistory) TableName() string {
	return "pension_fund_performance_history"
}
