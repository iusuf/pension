package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Plan Levels
const (
	PlanLevelStarter    = 1
	PlanLevelPro        = 2
	PlanLevelEnterprise = 3
)

// Plan Names
const (
	PlanNameStarter    = "STARTER"
	PlanNamePro        = "PRO"
	PlanNameEnterprise = "ENTERPRISE"
)

// Module Categories
const (
	ModuleCategoryCore        = "core"
	ModuleCategoryAdmin       = "admin"
	ModuleCategorySetup       = "setup"
	ModuleCategoryCompliance  = "compliance"
	ModuleCategoryHR          = "hr"
	ModuleCategoryFinance     = "finance"
	ModuleCategoryWork        = "work"
	ModuleCategoryPSP         = "psp"
	ModuleCategoryOps         = "ops"
	ModuleCategoryRecruitment = "recruitment"
	ModuleCategoryCRM         = "crm"
	ModuleCategoryPension     = "pension"
	ModuleCategorySpatial     = "spatial"
)

// SystemModule represents a module available in the system (previously hardcoded)
type SystemModule struct {
	ID                 uuid.UUID       `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Key                string          `gorm:"uniqueIndex;not null" json:"key"` // e.g., 'crm', 'hr'
	Name               string          `gorm:"not null" json:"name"`            // Display Name
	Description        string          `json:"description"`
	Icon               string          `json:"icon"` // lucide-react icon name
	Category           string          `json:"category"`
	Route              string          `json:"route"`         // Path in frontend
	DisplayOrder       int             `json:"display_order"` // For sidebar sorting
	IsSidebar          bool            `gorm:"default:true" json:"is_sidebar"`
	RequiresAdmin      bool            `gorm:"default:false" json:"requires_admin"`
	DefaultPermissions JSONStringArray `gorm:"type:jsonb;default:'[]'" json:"default_permissions"` // Permissions to grant on module enable
	Features           JSONStringArray `gorm:"type:jsonb;default:'[]'" json:"features"`
	ParentModuleID     *uuid.UUID      `gorm:"type:uuid" json:"parent_module_id,omitempty"` // For sub-modules
	Dependencies       JSONStringArray `gorm:"type:jsonb;default:'[]'" json:"dependencies"` // Module keys this module depends on
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	DeletedAt          gorm.DeletedAt  `gorm:"index" json:"-"`
}

// Plan represents a subscription tier (e.g., STARTER, PROFESSIONAL)
type Plan struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Name         string         `gorm:"uniqueIndex;not null" json:"name"` // e.g., 'PROFESSIONAL'
	DisplayName  string         `json:"display_name"`
	Description  string         `json:"description"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	Level        int            `gorm:"default:1" json:"level"` // 1=Starter, 2=Pro, etc. for hierarchy checks
	Price        float64        `json:"price,omitempty"`
	StorageLimit int64          `json:"storage_limit"`                       // In bytes
	StorageTier  string         `gorm:"default:'local'" json:"storage_tier"` // 'local', 'cloud', 'hybrid'
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Modules []SystemModule `gorm:"many2many:plan_modules;" json:"modules,omitempty"`
}

// PlanModule is the join table, but we define it explicitely if we want metadata later (optional)
// For now, gorm:many2many handles the join table 'plan_modules'
