package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TenantType represents the type of tenant (lookup table for zero hardcoding)
type TenantType struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Key         string         `gorm:"uniqueIndex;not null" json:"key"` // 'INDIVIDUAL', 'ORGANIZATION'
	Name        string         `gorm:"not null" json:"name"`            // 'Individual', 'Organization'
	Description string         `json:"description,omitempty"`
	IsDefault   bool           `gorm:"default:false" json:"is_default"` // Default type for new tenants
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// RoleType represents the type of role (lookup table for zero hardcoding)
type RoleType struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Key         string         `gorm:"uniqueIndex;not null" json:"key"` // 'SYSTEM', 'CUSTOM'
	Name        string         `gorm:"not null" json:"name"`            // 'System Role', 'Custom Role'
	Description string         `json:"description,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Tenant represents a multi-tenant organization
type Tenant struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Subdomain string    `gorm:"uniqueIndex;not null" json:"subdomain"`
	Status    string    `gorm:"default:'ACTIVE'" json:"status"` // ACTIVE, SUSPENDED, TRIAL, CANCELLED

	// Type reference (zero hardcoding)
	TypeID *uuid.UUID  `gorm:"type:uuid;index" json:"type_id,omitempty"`
	Type   *TenantType `gorm:"foreignKey:TypeID" json:"type,omitempty"`

	PlanID *uuid.UUID `gorm:"type:uuid;index" json:"plan_id,omitempty"`
	Plan   *Plan      `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	// Legacy Plan string field removed/deprecated
	// Plan                      string         `gorm:"default:'STARTER'" json:"plan_legacy"`
	LogoURL                   string         `json:"logo_url,omitempty"`
	PrimaryColor              string         `json:"primary_color,omitempty"`
	Settings                  JSONMap        `gorm:"type:jsonb;default:'{}'" json:"settings"`
	DefaultAccountingStandard string         `gorm:"default:'IFRS'" json:"default_accounting_standard"` // IFRS, US_GAAP, IPSAS, GASB, NIGERIAN_GAAP, UK_GAAP
	StorageUsed               int64          `gorm:"default:0" json:"storage_used"`                     // In bytes
	CreatedAt                 time.Time      `json:"created_at"`
	UpdatedAt                 time.Time      `json:"updated_at"`
	TrialEndsAt               *time.Time     `json:"trial_ends_at,omitempty"`
	SubscriptionEndsAt        *time.Time     `json:"subscription_ends_at,omitempty"`
	DeletedAt                 gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Modules []TenantModule `gorm:"foreignKey:TenantID" json:"modules,omitempty"`
	Users   []TenantUser   `gorm:"foreignKey:TenantID" json:"users,omitempty"`
}

// TenantModule represents feature flags for optional modules
type TenantModule struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ModuleName string     `gorm:"not null" json:"module_name"` // 'crm', 'complaints', 'hr', etc.
	Enabled    bool       `gorm:"not null;default:false" json:"enabled"`
	Config     JSONMap    `gorm:"type:jsonb;default:'{}'" json:"config"`
	EnabledAt  *time.Time `json:"enabled_at,omitempty"`
	EnabledBy  *uuid.UUID `gorm:"type:uuid" json:"enabled_by,omitempty"`
	DisabledAt *time.Time `json:"disabled_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// Associations
	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// TenantUser represents the many-to-many relationship between tenants and users
type TenantUser struct {
	ID          uuid.UUID       `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	TenantID    uuid.UUID       `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID       `gorm:"type:uuid;not null;index" json:"user_id"`
	Role        string          `gorm:"not null;default:'USER'" json:"role"`     // OWNER, ADMIN, MANAGER, USER
	Status      string          `gorm:"not null;default:'ACTIVE'" json:"status"` // ACTIVE, INACTIVE, INVITED
	Permissions JSONStringArray `gorm:"type:jsonb;default:'[]'" json:"permissions"`
	JoinedAt    time.Time       `gorm:"not null" json:"joined_at"`
	InvitedBy   *uuid.UUID      `gorm:"type:uuid" json:"invited_by,omitempty"`

	// Invitation Logic
	InvitationToken     string     `gorm:"index" json:"-"`
	InvitationExpiresAt *time.Time `json:"-"`

	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	Metadata     JSONMap    `gorm:"type:jsonb;default:'{}'" json:"metadata"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Associations
	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	User   *User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TenantRole represents RBAC roles within a tenant
type TenantRole struct {
	ID          uuid.UUID       `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	TenantID    *uuid.UUID      `gorm:"type:uuid;index" json:"tenant_id,omitempty"` // NULL for system roles
	Name        string          `gorm:"not null" json:"name"`
	Description string          `json:"description,omitempty"`
	Permissions JSONStringArray `gorm:"type:jsonb;default:'[]'" json:"permissions"`

	// RoleType reference (zero hardcoding)
	TypeID *uuid.UUID `gorm:"type:uuid;index" json:"type_id,omitempty"`
	Type   *RoleType  `gorm:"foreignKey:TypeID" json:"role_type,omitempty"`

	IsSystem  bool      `gorm:"default:false" json:"is_system"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Associations
	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// TenantPermission represents granular permissions
type TenantPermission struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Module      string    `gorm:"index" json:"module"`      // 'crm', 'complaints', 'core', etc.
	Resource    string    `gorm:"not null" json:"resource"` // 'customers', 'opportunities', etc.
	Action      string    `gorm:"not null" json:"action"`   // 'create', 'read', 'update', 'delete'
	PathPattern string    `json:"path_pattern,omitempty"`   // e.g. "/api/pension/investments/*"
	Method      string    `json:"method,omitempty"`         // e.g. "POST", "GET", "*"
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// TenantAuditLog represents audit trail for tenant activities
type TenantAuditLog struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	TenantID     *uuid.UUID `gorm:"type:uuid;index" json:"tenant_id,omitempty"` // Nullable for existing logs
	UserID       *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Action       string     `gorm:"not null" json:"action"`  // 'create', 'update', 'delete', 'login', etc.
	ResourceType string     `json:"resource_type,omitempty"` // 'customer', 'opportunity', etc.
	ResourceID   *uuid.UUID `gorm:"type:uuid" json:"resource_id,omitempty"`
	Changes      JSONMap    `gorm:"type:jsonb" json:"changes,omitempty"`
	IPAddress    string     `json:"ip_address,omitempty"`
	UserAgent    string     `json:"user_agent,omitempty"`
	CreatedAt    time.Time  `gorm:"index:idx_tenant_audit_created" json:"created_at"`

	// Associations
	Tenant *Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	User   *User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName overrides
func (Tenant) TableName() string {
	return "tenants"
}

func (TenantModule) TableName() string {
	return "tenant_modules"
}

func (TenantUser) TableName() string {
	return "tenant_users"
}

func (TenantRole) TableName() string {
	return "roles" // We reuse the roles table but map it to TenantRole struct
}

func (TenantPermission) TableName() string {
	return "permissions"
}

func (TenantAuditLog) TableName() string {
	return "audit_logs"
}

func (TenantType) TableName() string {
	return "tenant_types"
}

func (RoleType) TableName() string {
	return "role_types"
}

// Helper methods

// IsModuleEnabled checks if a module is enabled for the tenant
func (t *Tenant) IsModuleEnabled(moduleName string) bool {
	for _, module := range t.Modules {
		if module.ModuleName == moduleName && module.Enabled {
			return true
		}
	}
	return false
}

// GetModuleConfig gets the configuration for a specific module
func (t *Tenant) GetModuleConfig(moduleName string) map[string]interface{} {
	for _, module := range t.Modules {
		if module.ModuleName == moduleName && module.Enabled {
			return module.Config
		}
	}
	return nil
}

// HasPermission checks if a user has a specific permission in a tenant
func (tu *TenantUser) HasPermission(permission string) bool {
	// Check for wildcard permission
	for _, perm := range tu.Permissions {
		if perm == "*:*:*" || perm == permission {
			return true
		}
	}
	return false
}

// IsOwner checks if the user is the tenant owner
func (tu *TenantUser) IsOwner() bool {
	return tu.Role == "OWNER"
}

// IsAdmin checks if the user is a tenant admin or owner
func (tu *TenantUser) IsAdmin() bool {
	return tu.Role == "OWNER" || tu.Role == "ADMIN"
}
