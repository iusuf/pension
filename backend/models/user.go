package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	Email             string    `gorm:"uniqueIndex;not null" json:"email"`
	Status            string    `gorm:"default:'PENDING'" json:"status"` // PENDING, ACTIVE, SUSPENDED
	Name              string    `json:"name"`
	FirstName         string    `json:"first_name,omitempty"`
	LastName          string    `json:"last_name,omitempty"`
	Password          string    `gorm:"type:varchar(255)" json:"-"` // Hashed password, omit from JSON
	PasswordHash      string    `gorm:"column:password_hash;type:varchar(255)" json:"-"`
	GoogleID          *string   `gorm:"uniqueIndex" json:"google_id,omitempty"`
	Avatar            string    `json:"avatar,omitempty"`
	EmailVerified     bool      `gorm:"default:false" json:"email_verified"`
	MFAEnabled        bool      `gorm:"default:false" json:"mfa_enabled"`
	MFASecret         string    `gorm:"type:varchar(255)" json:"-"`                     // Encrypted/Hidden
	Timezone          string    `gorm:"type:varchar(50);default:'UTC'" json:"timezone"` // IANA timezone preference
	DateFormat        string    `gorm:"type:varchar(20);default:'DD/MM/YYYY'" json:"date_format"`
	PreferredCurrency *string   `gorm:"type:varchar(3)" json:"preferred_currency"` // Optional override of app default
	TenantID          uuid.UUID `gorm:"type:uuid;index" json:"tenant_id,omitempty"`
	// Deprecated: Use Roles many2many relation instead. This field is kept for backwards compatibility.
	Role      string         `gorm:"default:'user'" json:"role,omitempty"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	Roles     []Role         `gorm:"many2many:user_roles;" json:"roles,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Email Verification
	VerificationToken     string     `gorm:"type:varchar(255);index" json:"-"`
	VerificationExpiresAt *time.Time `json:"-"`

	// Associations
	TenantUsers []TenantUser `gorm:"foreignKey:UserID" json:"tenant_users,omitempty"`
}

// DeviceToken stores push notification tokens for mobile devices
type DeviceToken struct {
	ID         uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	UserID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Token      string         `gorm:"not null;uniqueIndex" json:"token"`
	Platform   string         `gorm:"type:varchar(20)" json:"platform"` // ios, android
	DeviceName string         `gorm:"type:varchar(100)" json:"device_name"`
	IsActive   bool           `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
