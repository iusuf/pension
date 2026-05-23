package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Minimal stubs for ODS/Waste types referenced by PSP models.
// These allow the pension service to compile as a standalone binary.
// Full definitions live in TNI-App's ODS domain.

type WasteAddress struct {
	gorm.Model
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Street   string    `json:"street"`
	City     string    `json:"city"`
	State    string    `json:"state"`
	Country  string    `json:"country"`
	TenantID uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
}

type Vehicle struct {
	gorm.Model
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PlateNumber  string    `gorm:"not null" json:"plate_number"`
	VehicleType  string    `json:"vehicle_type"`
	Capacity     float64   `json:"capacity"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
}

type Supplier struct {
	gorm.Model
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name     string    `gorm:"not null" json:"name"`
	TenantID uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
}
