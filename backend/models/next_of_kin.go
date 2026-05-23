package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NextOfKin struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EmployeeID   uuid.UUID      `gorm:"type:uuid;not null" json:"employee_id"`
	FirstName    string         `gorm:"not null" json:"first_name"`
	LastName     string         `gorm:"not null" json:"last_name"`
	Relationship string         `json:"relationship"`
	PhoneNumbers []string       `gorm:"serializer:json" json:"phone_numbers"`
	Emails       []string       `gorm:"serializer:json" json:"emails"`
	Address      string         `json:"address"`
	PhotoURL     string         `json:"photo_url,omitempty"`      // Local path
	DrivePhotoID string         `json:"drive_photo_id,omitempty"` // Google Drive ID
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
