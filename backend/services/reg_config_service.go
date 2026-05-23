package services

import (
	"strconv"
	"sync"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// RegConfigService provides access to regulatory configuration
type RegConfigService struct {
	cache     map[string]map[string]string // tenantID -> configKey -> value
	cacheLock sync.RWMutex
	cacheTime time.Time
	cacheTTL  time.Duration
}

var regConfigInstance *RegConfigService
var regConfigOnce sync.Once

// GetRegConfigService returns the singleton instance
func GetRegConfigService() *RegConfigService {
	regConfigOnce.Do(func() {
		regConfigInstance = &RegConfigService{
			cache:    make(map[string]map[string]string),
			cacheTTL: 5 * time.Minute,
		}
	})
	return regConfigInstance
}

// GetConfig returns a config value for the tenant
func (s *RegConfigService) GetConfig(tenantID uuid.UUID, key string) string {
	s.cacheLock.RLock()
	tenantCache, exists := s.cache[tenantID.String()]
	cacheValid := time.Since(s.cacheTime) < s.cacheTTL
	s.cacheLock.RUnlock()

	if exists && cacheValid {
		if val, ok := tenantCache[key]; ok {
			return val
		}
	}

	// Load from database
	s.loadTenantConfig(tenantID)

	s.cacheLock.RLock()
	defer s.cacheLock.RUnlock()
	if tenantCache, exists := s.cache[tenantID.String()]; exists {
		if val, ok := tenantCache[key]; ok {
			return val
		}
	}

	// Return default
	return s.getDefault(key)
}

// GetConfigFloat returns a config value as float64
func (s *RegConfigService) GetConfigFloat(tenantID uuid.UUID, key string) float64 {
	val := s.GetConfig(tenantID, key)
	f, _ := strconv.ParseFloat(val, 64)
	return f
}

// GetConfigInt returns a config value as int
func (s *RegConfigService) GetConfigInt(tenantID uuid.UUID, key string) int {
	val := s.GetConfig(tenantID, key)
	i, _ := strconv.Atoi(val)
	return i
}

// loadTenantConfig loads all config for a tenant into cache
func (s *RegConfigService) loadTenantConfig(tenantID uuid.UUID) {
	db := database.GetDB()
	var configs []models.PensionRegConfig
	db.Where("tenant_id = ? AND is_active = ? AND effective_from <= ?",
		tenantID, true, time.Now()).
		Where("effective_to IS NULL OR effective_to > ?", time.Now()).
		Find(&configs)

	s.cacheLock.Lock()
	defer s.cacheLock.Unlock()

	tenantCache := make(map[string]string)
	for _, cfg := range configs {
		tenantCache[cfg.ConfigKey] = cfg.ConfigValue
	}
	s.cache[tenantID.String()] = tenantCache
	s.cacheTime = time.Now()
}

// InvalidateCache clears the cache
func (s *RegConfigService) InvalidateCache() {
	s.cacheLock.Lock()
	defer s.cacheLock.Unlock()
	s.cache = make(map[string]map[string]string)
}

// SetConfig updates a config value
func (s *RegConfigService) SetConfig(tenantID uuid.UUID, key, value string, updatedBy uuid.UUID) error {
	db := database.GetDB()

	var existing models.PensionRegConfig
	err := db.Where("tenant_id = ? AND config_key = ?", tenantID, key).First(&existing).Error

	if err != nil {
		// Create new
		config := models.PensionRegConfig{
			ID:            uuid.New(),
			TenantID:      tenantID,
			ConfigKey:     key,
			ConfigValue:   value,
			ValueType:     "STRING",
			EffectiveFrom: time.Now(),
			IsActive:      true,
			CreatedBy:     updatedBy,
			UpdatedBy:     updatedBy,
		}
		if err := db.Create(&config).Error; err != nil {
			return err
		}
	} else {
		// Update existing
		existing.ConfigValue = value
		existing.UpdatedBy = updatedBy
		if err := db.Save(&existing).Error; err != nil {
			return err
		}
	}

	s.InvalidateCache()
	return nil
}

// getDefault returns the hardcoded default for a key
func (s *RegConfigService) getDefault(key string) string {
	defaults := map[string]string{
		// Section 89(2)
		models.ConfigMortgageEquityMaxPct: "25",

		// Section 91
		models.ConfigDailyPenaltyAmount: "500000",

		// Section 87
		models.ConfigOffshoreLimitFundI:   "30",
		models.ConfigOffshoreLimitFundII:  "25",
		models.ConfigOffshoreLimitFundIII: "20",
		models.ConfigOffshoreLimitFundIV:  "10",
		models.ConfigOffshoreLimitFundV:   "0",
		models.ConfigOffshoreLimitFundVI:  "25",
		models.ConfigOffshoreLimitFundVII: "20",

		// Section 90
		models.ConfigMinRatingCorporateBonds:  "BBB-",
		models.ConfigMinRatingBankDeposits:    "A-",
		models.ConfigMinRatingCommercialPaper: "A1",
		models.ConfigMinRatingInfrastructure:  "BBB",

		// Variable Income
		models.ConfigVarIncomeFundI:   "95",
		models.ConfigVarIncomeFundII:  "75",
		models.ConfigVarIncomeFundIII: "50",
		models.ConfigVarIncomeFundIV:  "20",
		models.ConfigVarIncomeFundV:   "0",
		models.ConfigVarIncomeFundVI:  "95",
		models.ConfigVarIncomeFundVII: "75",

		// PE
		models.ConfigPESingleFundMaxPct: "5",
		models.ConfigPEAggregateMaxPct:  "35",

		// Concentration
		models.ConfigIssuerRatedMaxPct:   "10",
		models.ConfigIssuerUnratedMaxPct: "5",
		models.ConfigPerIssueMaxPct:      "25",

		// Infrastructure
		models.ConfigInfraProjectMinValue: "10000000000",
		models.ConfigInfraFundMinValue:    "20000000000",
		models.ConfigInfraLocalMinPct:     "30",

		// MBS
		models.ConfigMBSMinFaceValue:       "10000000000",
		models.ConfigMBSMinCollateralRatio: "1.0",
	}

	if val, ok := defaults[key]; ok {
		return val
	}
	return ""
}

// GetOffshoreLimitForFund returns offshore limit for a given fund type
func (s *RegConfigService) GetOffshoreLimitForFund(tenantID uuid.UUID, fundType string) float64 {
	keyMap := map[string]string{
		"FUND_I":   models.ConfigOffshoreLimitFundI,
		"FUND_II":  models.ConfigOffshoreLimitFundII,
		"FUND_III": models.ConfigOffshoreLimitFundIII,
		"FUND_IV":  models.ConfigOffshoreLimitFundIV,
		"FUND_V":   models.ConfigOffshoreLimitFundV,
		"FUND_VI":  models.ConfigOffshoreLimitFundVI,
		"FUND_VII": models.ConfigOffshoreLimitFundVII,
	}

	if key, ok := keyMap[fundType]; ok {
		return s.GetConfigFloat(tenantID, key)
	}
	return 0
}

// GetVariableIncomeLimitForFund returns variable income limit for a fund type
func (s *RegConfigService) GetVariableIncomeLimitForFund(tenantID uuid.UUID, fundType string) float64 {
	keyMap := map[string]string{
		"FUND_I":   models.ConfigVarIncomeFundI,
		"FUND_II":  models.ConfigVarIncomeFundII,
		"FUND_III": models.ConfigVarIncomeFundIII,
		"FUND_IV":  models.ConfigVarIncomeFundIV,
		"FUND_V":   models.ConfigVarIncomeFundV,
		"FUND_VI":  models.ConfigVarIncomeFundVI,
		"FUND_VII": models.ConfigVarIncomeFundVII,
	}

	if key, ok := keyMap[fundType]; ok {
		return s.GetConfigFloat(tenantID, key)
	}
	return 0
}

// SeedDefaultConfigs seeds the default regulatory configurations for a tenant
func (s *RegConfigService) SeedDefaultConfigs(tenantID, createdBy uuid.UUID) error {
	db := database.GetDB()
	defaults := models.DefaultRegConfigs()

	for _, cfg := range defaults {
		cfg.ID = uuid.New()
		cfg.TenantID = tenantID
		cfg.CreatedBy = createdBy
		cfg.UpdatedBy = createdBy

		// Only create if doesn't exist
		var existing models.PensionRegConfig
		if db.Where("tenant_id = ? AND config_key = ?", tenantID, cfg.ConfigKey).First(&existing).RowsAffected == 0 {
			if err := db.Create(&cfg).Error; err != nil {
				return err
			}
		}
	}

	s.InvalidateCache()
	return nil
}
