package services

import (
	"strconv"
	"sync"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// ==========================================
// PENCOM CONFIGURATION SERVICE
// Database-driven config with caching and fallback to defaults
// ==========================================

// PencomConfigService manages PENCOM configuration values
type PencomConfigService struct {
	cache      map[string]int
	cacheMutex sync.RWMutex
	cacheTime  time.Time
	cacheTTL   time.Duration
}

var pencomConfigInstance *PencomConfigService
var pencomConfigOnce sync.Once

// GetPencomConfigService returns singleton instance
func GetPencomConfigService() *PencomConfigService {
	pencomConfigOnce.Do(func() {
		pencomConfigInstance = &PencomConfigService{
			cache:    make(map[string]int),
			cacheTTL: 5 * time.Minute, // Cache for 5 minutes
		}
	})
	return pencomConfigInstance
}

// GetInt retrieves an integer configuration value
// Falls back to default if not in database
func (s *PencomConfigService) GetInt(key string) int {
	// Check cache first
	s.cacheMutex.RLock()
	if time.Since(s.cacheTime) < s.cacheTTL {
		if val, ok := s.cache[key]; ok {
			s.cacheMutex.RUnlock()
			return val
		}
	}
	s.cacheMutex.RUnlock()

	// Query database for current effective config
	db := database.GetDB()
	var config models.PencomConfiguration
	now := time.Now()

	err := db.Where("config_key = ? AND effective_from <= ? AND (effective_to IS NULL OR effective_to > ?)",
		key, now, now).
		Order("effective_from DESC").
		First(&config).Error

	var value int
	if err != nil {
		// Fallback to defaults
		defaults := models.DefaultPencomConfigs()
		if def, ok := defaults[key]; ok {
			value = def.Value
		}
	} else {
		// Parse value from database
		value, _ = strconv.Atoi(config.ConfigValue)
	}

	// Update cache
	s.cacheMutex.Lock()
	s.cache[key] = value
	s.cacheTime = time.Now()
	s.cacheMutex.Unlock()

	return value
}

// InvalidateCache clears the config cache
func (s *PencomConfigService) InvalidateCache() {
	s.cacheMutex.Lock()
	s.cache = make(map[string]int)
	s.cacheTime = time.Time{}
	s.cacheMutex.Unlock()
}

// ==========================================
// CONVENIENCE METHODS
// ==========================================

// PlannedVacancyNoticeDays returns required notice days for planned exits
func (s *PencomConfigService) PlannedVacancyNoticeDays() int {
	return s.GetInt(models.ConfigKeyPlannedVacancyNoticeDays)
}

// SuddenVacancyNoticeDays returns max days to notify after sudden exit
func (s *PencomConfigService) SuddenVacancyNoticeDays() int {
	return s.GetInt(models.ConfigKeySuddenVacancyNoticeDays)
}

// ActingAppointmentMonths returns max months for acting appointments
func (s *PencomConfigService) ActingAppointmentMonths() int {
	return s.GetInt(models.ConfigKeyActingAppointmentMonths)
}

// EnforcementGraceDays returns days to vacate after rejection
func (s *PencomConfigService) EnforcementGraceDays() int {
	return s.GetInt(models.ConfigKeyEnforcementGraceDays)
}

// MinReferencesRequired returns minimum verified references needed
func (s *PencomConfigService) MinReferencesRequired() int {
	return s.GetInt(models.ConfigKeyMinReferencesRequired)
}

// ==========================================
// CRUD OPERATIONS
// ==========================================

// SetConfig creates or updates a configuration value
func (s *PencomConfigService) SetConfig(key string, value int, userID uuid.UUID, reason string) error {
	db := database.GetDB()
	now := time.Now()

	// Expire any existing current config
	db.Model(&models.PencomConfiguration{}).
		Where("config_key = ? AND effective_to IS NULL", key).
		Update("effective_to", now)

	// Get default metadata
	defaults := models.DefaultPencomConfigs()
	def := defaults[key]

	// Create new config
	config := &models.PencomConfiguration{
		ConfigKey:     key,
		ConfigValue:   strconv.Itoa(value),
		DataType:      "int",
		Description:   def.Description,
		RegulatoryRef: def.Ref,
		EffectiveFrom: now,
		CreatedBy:     userID,
		ChangeReason:  reason,
	}

	if err := db.Create(config).Error; err != nil {
		return err
	}

	// Invalidate cache
	s.InvalidateCache()
	return nil
}

// GetAllConfigs returns all current configurations
func (s *PencomConfigService) GetAllConfigs() ([]models.PencomConfiguration, error) {
	db := database.GetDB()
	var configs []models.PencomConfiguration
	now := time.Now()

	err := db.Where("effective_from <= ? AND (effective_to IS NULL OR effective_to > ?)", now, now).
		Order("config_key ASC").
		Find(&configs).Error

	return configs, err
}

// GetConfigHistory returns history of a specific configuration
func (s *PencomConfigService) GetConfigHistory(key string) ([]models.PencomConfiguration, error) {
	db := database.GetDB()
	var configs []models.PencomConfiguration

	err := db.Where("config_key = ?", key).
		Order("effective_from DESC").
		Find(&configs).Error

	return configs, err
}

// SeedDefaults inserts all default configurations if they don't exist
func (s *PencomConfigService) SeedDefaults(userID uuid.UUID) error {
	db := database.GetDB()
	defaults := models.DefaultPencomConfigs()
	now := time.Now()

	for key, def := range defaults {
		// Check if config already exists
		var count int64
		db.Model(&models.PencomConfiguration{}).Where("config_key = ?", key).Count(&count)
		if count > 0 {
			continue
		}

		config := &models.PencomConfiguration{
			ConfigKey:     key,
			ConfigValue:   strconv.Itoa(def.Value),
			DataType:      "int",
			Description:   def.Description,
			RegulatoryRef: def.Ref,
			EffectiveFrom: now,
			CreatedBy:     userID,
			ChangeReason:  "Initial seed from GL/APPT/01 defaults",
		}

		if err := db.Create(config).Error; err != nil {
			return err
		}
	}

	s.InvalidateCache()
	return nil
}
