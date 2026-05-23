package controllers

import (
	"encoding/json"
	"net/http"
	"pensionapp/backend/database"
	"pensionapp/backend/middleware"
	"pensionapp/backend/models"

	"github.com/gin-gonic/gin"
)

// PensionAdminController handles pension module admin endpoints
type PensionAdminController struct{}

// NewPensionAdminController creates a new PensionAdminController
func NewPensionAdminController() *PensionAdminController {
	return &PensionAdminController{}
}

// PensionAdminStats represents admin dashboard statistics
type PensionAdminStats struct {
	TotalFunds       int64   `json:"totalFunds"`
	TotalMembers     int64   `json:"totalMembers"`
	ComplianceScore  float64 `json:"complianceScore"`
	PendingApprovals int64   `json:"pendingApprovals"`
}

// GetStats returns pension admin dashboard statistics
func (c *PensionAdminController) GetStats(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Tenant context required"})
		return
	}

	db := database.GetDB()
	var stats PensionAdminStats

	// Count funds for this tenant
	db.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Count(&stats.TotalFunds)

	// Count contributors/members
	db.Model(&models.PensionContributor{}).Where("tenant_id = ?", tenantID).Count(&stats.TotalMembers)

	// Count pending approvals (trade instructions with PENDING status)
	db.Model(&models.PensionTradeInstruction{}).
		Where("tenant_id = ? AND status = ?", tenantID, "PENDING").
		Count(&stats.PendingApprovals)

	// Calculate compliance score (simplified: % of funds without violations)
	var totalFunds, compliantFunds int64
	db.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Count(&totalFunds)

	// Count funds with no active violations
	db.Model(&models.PensionFund{}).
		Where("tenant_id = ?", tenantID).
		Where("id NOT IN (SELECT fund_id FROM pension_limit_violations WHERE status = 'ACTIVE')").
		Count(&compliantFunds)

	if totalFunds > 0 {
		stats.ComplianceScore = float64(compliantFunds) / float64(totalFunds) * 100
	} else {
		stats.ComplianceScore = 100 // Default to 100% if no funds
	}

	ctx.JSON(http.StatusOK, stats)
}

// PensionModuleSettings represents configurable settings
type PensionModuleSettings struct {
	DefaultFundType             string  `json:"defaultFundType"`
	AutoApproveThreshold        float64 `json:"autoApproveThreshold"`
	RequireBoardApproval        bool    `json:"requireBoardApproval"`
	MinContributionPercent      float64 `json:"minContributionPercent"`
	MaxContributionPercent      float64 `json:"maxContributionPercent"`
	AllowVoluntaryContributions bool    `json:"allowVoluntaryContributions"`
	RetirementAge               int     `json:"retirementAge"`
	EarlyWithdrawalPenalty      float64 `json:"earlyWithdrawalPenalty"`
}

// GetSettings returns pension module settings
func (c *PensionAdminController) GetSettings(ctx *gin.Context) {
	db := database.GetDB()

	// Try to load from PensionSystemConfig using Key/Value
	var config models.PensionSystemConfig
	if err := db.Where("key = ?", "pension_module_settings").First(&config).Error; err != nil {
		// Return defaults if not found
		ctx.JSON(http.StatusOK, PensionModuleSettings{
			DefaultFundType:             "BALANCED",
			AutoApproveThreshold:        1000000,
			RequireBoardApproval:        true,
			MinContributionPercent:      8,
			MaxContributionPercent:      30,
			AllowVoluntaryContributions: true,
			RetirementAge:               60,
			EarlyWithdrawalPenalty:      25,
		})
		return
	}

	// Parse JSON value
	var settings PensionModuleSettings
	if err := json.Unmarshal([]byte(config.Value), &settings); err != nil {
		ctx.JSON(http.StatusOK, PensionModuleSettings{
			DefaultFundType:             "BALANCED",
			AutoApproveThreshold:        1000000,
			RequireBoardApproval:        true,
			MinContributionPercent:      8,
			MaxContributionPercent:      30,
			AllowVoluntaryContributions: true,
			RetirementAge:               60,
			EarlyWithdrawalPenalty:      25,
		})
		return
	}

	ctx.JSON(http.StatusOK, settings)
}

// UpdateSettings updates pension module settings
func (c *PensionAdminController) UpdateSettings(ctx *gin.Context) {
	var settings PensionModuleSettings
	if err := ctx.ShouldBindJSON(&settings); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	// Serialize to JSON
	jsonBytes, err := json.Marshal(settings)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to serialize settings"})
		return
	}

	// Upsert config using Key/Value
	var existing models.PensionSystemConfig
	if err := db.Where("key = ?", "pension_module_settings").First(&existing).Error; err != nil {
		// Create new
		config := models.PensionSystemConfig{
			Key:         "pension_module_settings",
			Value:       string(jsonBytes),
			Description: "Pension module configuration settings",
		}
		if err := db.Create(&config).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save settings"})
			return
		}
	} else {
		// Update existing
		existing.Value = string(jsonBytes)
		if err := db.Save(&existing).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update settings"})
			return
		}
	}

	ctx.JSON(http.StatusOK, settings)
}

// ComplianceLimit represents an investment limit for frontend display
type ComplianceLimit struct {
	ID               string  `json:"id"`
	AssetClass       string  `json:"assetClass"`
	Description      string  `json:"description"`
	MaxPercent       float64 `json:"maxPercent"`
	WarningThreshold float64 `json:"warningThreshold"`
	IsActive         bool    `json:"isActive"`
}

// GetComplianceLimits returns investment limits configuration
func (c *PensionAdminController) GetComplianceLimits(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Tenant context required"})
		return
	}

	db := database.GetDB()

	// Get limits from PensionInvestmentLimit table with asset class preloaded
	var limits []models.PensionInvestmentLimit
	if err := db.Preload("AssetClass").
		Where("tenant_id = ? OR tenant_id IS NULL", tenantID).
		Order("created_at").Find(&limits).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch limits"})
		return
	}

	// Convert to response format
	response := make([]ComplianceLimit, 0, len(limits))
	for _, l := range limits {
		assetClassName := ""
		if l.AssetClass.Name != "" {
			assetClassName = l.AssetClass.Name
		}
		response = append(response, ComplianceLimit{
			ID:               l.ID.String(),
			AssetClass:       assetClassName,
			Description:      l.Description,
			MaxPercent:       l.MaxPercent,
			WarningThreshold: l.MaxPercent * 0.8, // Default warning at 80% of max
			IsActive:         true,               // All limits are active by default
		})
	}

	// If no limits found, return defaults
	if len(response) == 0 {
		response = []ComplianceLimit{
			{ID: "1", AssetClass: "EQUITIES", Description: "Maximum allocation to equities", MaxPercent: 25, WarningThreshold: 20, IsActive: true},
			{ID: "2", AssetClass: "GOVERNMENT_BONDS", Description: "Minimum allocation to FGN bonds", MaxPercent: 100, WarningThreshold: 40, IsActive: true},
			{ID: "3", AssetClass: "CORPORATE_BONDS", Description: "Maximum allocation to corporate bonds", MaxPercent: 35, WarningThreshold: 30, IsActive: true},
			{ID: "4", AssetClass: "MONEY_MARKET", Description: "Maximum allocation to money market", MaxPercent: 35, WarningThreshold: 30, IsActive: true},
			{ID: "5", AssetClass: "REAL_ESTATE", Description: "Maximum allocation to real estate", MaxPercent: 20, WarningThreshold: 15, IsActive: true},
			{ID: "6", AssetClass: "PRIVATE_EQUITY", Description: "Maximum allocation to private equity", MaxPercent: 15, WarningThreshold: 10, IsActive: true},
			{ID: "7", AssetClass: "INFRASTRUCTURE", Description: "Maximum allocation to infrastructure", MaxPercent: 20, WarningThreshold: 15, IsActive: true},
		}
	}

	ctx.JSON(http.StatusOK, response)
}

// UpdateComplianceLimitsRequest is the request body for updating limits
type UpdateComplianceLimitsRequest struct {
	Limits []ComplianceLimit `json:"limits"`
}

// UpdateComplianceLimits stores limits as JSON config (actual PensionInvestmentLimit updates are complex)
func (c *PensionAdminController) UpdateComplianceLimits(ctx *gin.Context) {
	var req UpdateComplianceLimitsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.GetDB()

	// Store as config JSON for simplicity (complex updates would require asset class lookups)
	jsonBytes, err := json.Marshal(req.Limits)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to serialize limits"})
		return
	}

	var existing models.PensionSystemConfig
	if err := db.Where("key = ?", "pension_compliance_limits_override").First(&existing).Error; err != nil {
		config := models.PensionSystemConfig{
			Key:         "pension_compliance_limits_override",
			Value:       string(jsonBytes),
			Description: "Overridden compliance limits from admin",
		}
		if err := db.Create(&config).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save limits"})
			return
		}
	} else {
		existing.Value = string(jsonBytes)
		if err := db.Save(&existing).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update limits"})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Compliance limits updated successfully"})
}
