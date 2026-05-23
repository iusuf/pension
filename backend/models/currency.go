package models

import (
	"gorm.io/gorm"
)

type Currency struct {
	Code          string `gorm:"type:varchar(3);primary_key" json:"code"` // ISO 4217 code (USD, EUR, NGN, etc.)
	Name          string `gorm:"not null" json:"name"`                    // "US Dollar", "Euro", "Nigerian Naira"
	Symbol        string `gorm:"not null" json:"symbol"`                  // "$", "â‚¬", "â‚¦"
	DecimalPlaces int    `gorm:"default:2" json:"decimal_places"`         // 2 for most, 0 for JPY
	IsActive      bool   `gorm:"default:true" json:"is_active"`
	CreatedAt     gorm.DeletedAt
	UpdatedAt     gorm.DeletedAt
}
