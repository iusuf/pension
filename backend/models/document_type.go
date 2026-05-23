package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // AUDIT_REPORT, VALUATION_REPORT, etc.
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"` // e.g., "Compliance", "HR", "Legal", "Financial"
	IsRequired  bool      `gorm:"default:false" json:"is_required"`
	CreatedAt   gorm.DeletedAt
	UpdatedAt   gorm.DeletedAt
}
