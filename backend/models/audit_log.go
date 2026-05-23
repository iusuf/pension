package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog represents a record of user activity
type AuditLog struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action     string    `gorm:"not null" json:"action"` // e.g., "login", "logout", "view_page", "api_call"
	Resource   string    `json:"resource"`               // e.g., "/dashboard", "/api/files"
	Method     string    `json:"method"`                 // e.g., "GET", "POST"
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	StatusCode int       `json:"status_code"`
	Details    string    `gorm:"type:text" json:"details"` // Additional JSON details
	CreatedAt  time.Time `json:"created_at"`
}

// LoginHistory represents user login records
type LoginHistory struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	LoginType  string    `gorm:"not null" json:"login_type"` // "email", "google"
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	Success    bool      `gorm:"default:true" json:"success"`
	FailReason string    `json:"fail_reason,omitempty"`
	LoginAt    time.Time `gorm:"autoCreateTime" json:"login_at"`
}
