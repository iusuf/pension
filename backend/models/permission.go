package models

import (
	"time"

	"github.com/google/uuid"
)

type Permission struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"` // e.g., "users.create", "files.delete"
	Description string    `json:"description"`
	Resource    string    `gorm:"not null" json:"resource"` // e.g., "users", "files"
	Action      string    `gorm:"not null" json:"action"`   // e.g., "create", "read", "update", "delete"
	Roles       []Role    `gorm:"many2many:role_permissions;" json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}
