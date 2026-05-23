package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Reference struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EmployeeID   uuid.UUID      `gorm:"type:uuid;not null" json:"employee_id"`
	Name         string         `gorm:"not null" json:"name"`
	Company      string         `json:"company"`
	JobTitle     string         `json:"job_title"`
	PhoneNumbers []string       `gorm:"serializer:json" json:"phone_numbers"`
	Emails       []string       `gorm:"serializer:json" json:"emails"`
	Relationship string         `json:"relationship"`
	PhotoURL     string         `json:"photo_url,omitempty"`
	DrivePhotoID string         `json:"drive_photo_id,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
