package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleSuperAdmin   = "superadmin"
	RoleAdmin        = "admin"
	RoleManager      = "manager"
	RoleStaff        = "staff"
	RoleInvestigator = "investigator"
	RoleUser         = "user"
	RoleHRManager    = "hr_manager"
	RoleHRAdmin      = "hr_admin"
)

type Role struct {
	ID          uuid.UUID    `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	Name        string       `gorm:"uniqueIndex;not null" json:"name"` // e.g., "admin", "user", "manager"
	Description string       `json:"description"`
	Users       []User       `gorm:"many2many:user_roles;" json:"-"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}
