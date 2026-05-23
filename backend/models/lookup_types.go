package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FundType represents a pension fund type (e.g., Fund I, II, III, IV, V, VI)
type FundType struct {
	ID                       uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Code                     string         `gorm:"uniqueIndex;not null" json:"code"` // e.g., "FUND_I", "FUND_II"
	Name                     string         `gorm:"not null" json:"name"`             // e.g., "Fund I", "Fund II"
	Description              string         `json:"description,omitempty"`
	MaxVariableIncomePercent float64        `gorm:"default:0" json:"max_variable_income_percent"` // e.g., 20, 40, 60
	RiskLevel                string         `json:"risk_level,omitempty"`                         // LOW, MEDIUM, HIGH
	IsActive                 bool           `gorm:"default:true" json:"is_active"`
	SortOrder                int            `gorm:"default:0" json:"sort_order"`
	CreatedAt                time.Time      `json:"created_at"`
	UpdatedAt                time.Time      `json:"updated_at"`
	DeletedAt                gorm.DeletedAt `gorm:"index" json:"-"`
}

func (FundType) TableName() string {
	return "fund_types"
}

// EntityType represents a type of entity (e.g., PFA, PFC, EMPLOYER, CONTRIBUTOR)
type EntityType struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Code        string         `gorm:"uniqueIndex;not null" json:"code"` // e.g., "PFA", "PFC", "EMPLOYER"
	Name        string         `gorm:"not null" json:"name"`             // e.g., "Pension Fund Administrator"
	Description string         `json:"description,omitempty"`
	Category    string         `json:"category,omitempty"` // e.g., "PENSION", "GENERAL", "REGULATORY"
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	SortOrder   int            `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (EntityType) TableName() string {
	return "entity_types"
}

// FeeBasis represents how a fee is calculated (e.g., PERCENTAGE_NAV, FLAT_RATE)
type FeeBasis struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Code        string         `gorm:"uniqueIndex;not null" json:"code"` // e.g., "PERCENTAGE_NAV", "FLAT_RATE"
	Name        string         `gorm:"not null" json:"name"`             // e.g., "Percentage of NAV", "Flat Rate"
	Description string         `json:"description,omitempty"`
	Formula     string         `json:"formula,omitempty"` // Optional formula template
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	SortOrder   int            `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (FeeBasis) TableName() string {
	return "fee_bases"
}

// Note: Country is defined in geo_models.go
