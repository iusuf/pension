package services

import (
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// LogLogin records a login attempt
func LogLogin(userID uuid.UUID, loginType, ipAddress, userAgent string, success bool, failReason string) error {
	db := database.GetDB()

	loginHistory := models.LoginHistory{
		UserID:     userID,
		LoginType:  loginType,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		Success:    success,
		FailReason: failReason,
	}

	return db.Create(&loginHistory).Error
}

// LogActivity records user activity
func LogActivity(userID uuid.UUID, action, resource, method, ipAddress, userAgent string, statusCode int, details string) error {
	db := database.GetDB()

	auditLog := models.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		Method:     method,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		StatusCode: statusCode,
		Details:    details,
	}

	return db.Create(&auditLog).Error
}

// GetUserLoginHistory retrieves login history for a user
func GetUserLoginHistory(userID uuid.UUID, limit int) ([]models.LoginHistory, error) {
	db := database.GetDB()

	var history []models.LoginHistory
	err := db.Where("user_id = ?", userID).
		Order("login_at DESC").
		Limit(limit).
		Find(&history).Error

	return history, err
}

// GetAllLoginHistory retrieves all login history (admin only)
func GetAllLoginHistory(limit int) ([]models.LoginHistory, error) {
	db := database.GetDB()

	var history []models.LoginHistory
	err := db.Preload("User").
		Order("login_at DESC").
		Limit(limit).
		Find(&history).Error

	return history, err
}

// GetUserActivity retrieves activity logs for a user
func GetUserActivity(userID uuid.UUID, limit int) ([]models.AuditLog, error) {
	db := database.GetDB()

	var logs []models.AuditLog
	err := db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error

	return logs, err
}

// GetAllActivity retrieves all activity logs (admin only)
func GetAllActivity(limit int) ([]models.AuditLog, error) {
	db := database.GetDB()

	var logs []models.AuditLog
	err := db.Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error

	return logs, err
}

// LogAuditAction logs a specific action with context details
func LogAuditAction(userID uuid.UUID, action string, details map[string]interface{}) error {
	db := database.GetDB()

	// Convert details map to JSON string
	detailsJSON := ""
	if len(details) > 0 {
		// Simple string representation for now
		for k, v := range details {
			detailsJSON += k + "=" + toString(v) + "; "
		}
	}

	auditLog := models.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   "employee",
		Method:     "API",
		Details:    detailsJSON,
		StatusCode: 200,
	}

	return db.Create(&auditLog).Error
}

// Helper to convert interface{} to string
func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case []string:
		result := "["
		for i, s := range val {
			if i > 0 {
				result += ","
			}
			result += s
		}
		result += "]"
		return result
	default:
		return ""
	}
}
