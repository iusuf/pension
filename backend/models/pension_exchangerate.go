package models

import (
	"time"

	"github.com/google/uuid"
)

type PensionExchangeRate struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CurrencyPair string    `gorm:"size:10;not null" json:"currency_pair"` // e.g. "USD/NGN"
	RateDate     time.Time `gorm:"not null;index" json:"rate_date"`
	Rate         float64   `gorm:"type:numeric(18,4);not null" json:"rate"`
	Source       string    `gorm:"size:50" json:"source"` // NAFEX, CBN
	CreatedAt    time.Time `json:"created_at"`
}
