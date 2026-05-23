package controllers

import (
	"fmt"
	"net/http"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/middleware"
	"pensionapp/backend/models"
	"pensionapp/backend/services"
	"pensionapp/backend/shared/events"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ==========================================
// PFA & SCHEME MANAGEMENT
// ==========================================

// CreateScheme - Register a new Pension Scheme (RSA, AES, CPFA)
func CreatePensionScheme(c *gin.Context) {
	var scheme models.PensionScheme
	if err := c.ShouldBindJSON(&scheme); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&scheme).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create scheme"})
		return
	}

	c.JSON(http.StatusCreated, scheme)
}

// GetSchemes - List all schemes for a Tenant (PFA)
func GetPensionSchemes(c *gin.Context) {
	// Tenant context usually comes from middleware
	// tenantID := c.MustGet("tenant_id").(string)
	// For now, assuming admin access or specific filtering:
	var schemes []models.PensionScheme
	if err := database.DB.Preload("Administrator").Find(&schemes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch schemes"})
		return
	}
	c.JSON(http.StatusOK, schemes)
}

// ==========================================
// FUND & ASSET MANAGEMENT
// ==========================================

// CreateFund - Launch a new Fund under a Scheme
func CreatePensionFund(c *gin.Context) {
	var fund models.PensionFund
	if err := c.ShouldBindJSON(&fund); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&fund).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create fund"})
		return
	}
	c.JSON(http.StatusCreated, fund)
}

// ==========================================
// GOVERNANCE & GOVERNANCE COMMITTEES
// ==========================================

// CreateCommitteeResolution - Log a decision (Section 78 Audit Trail)
func CreateCommitteeResolution(c *gin.Context) {
	var resolution models.PensionCommitteeResolution
	if err := c.ShouldBindJSON(&resolution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. OPA Compliance Check (Integration)
	// In a real implementation: complianceService.CheckResolution(resolution)

	if err := database.DB.Create(&resolution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log resolution"})
		return
	}

	// 2. Temporal Signal (Integration)
	// Signal the ongoing Meeting Workflow that a resolution has been logged
	// client := services.GetTemporalClient()
	// client.SignalWorkflow(context.Background(), "meeting-workflow-id", "", "resolution-logged", resolution.ID)

	c.JSON(http.StatusCreated, resolution)
}

// GetPensionCommittees returns all committees for the tenant
func GetPensionCommittees(c *gin.Context) {
	// Mock tenant ID for now or get from context
	// In real app: tenantID := c.MustGet("tenantID").(uuid.UUID)

	var committees []models.PensionCommittee
	if err := database.DB.Preload("Members").Find(&committees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, committees)
}

// GetPensionCommittee returns a specific committee details
func GetPensionCommittee(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid committee ID"})
		return
	}

	var committee models.PensionCommittee
	if err := database.DB.Preload("Members").First(&committee, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Committee not found"})
		return
	}
	c.JSON(http.StatusOK, committee)
}

// AddCommitteeMember adds a user to a committee
func AddCommitteeMember(c *gin.Context) {
	committeeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid committee ID"})
		return
	}

	var member models.PensionCommitteeMember
	if err := c.ShouldBindJSON(&member); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	member.CommitteeID = committeeID

	if err := database.DB.Create(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add member"})
		return
	}
	c.JSON(http.StatusCreated, member)
}

// GetCommitteeResolutions returns history of resolutions
func GetCommitteeResolutions(c *gin.Context) {
	committeeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid committee ID"})
		return
	}

	var resolutions []models.PensionCommitteeResolution
	if err := database.DB.Where("committee_id = ?", committeeID).Order("meeting_date desc").Find(&resolutions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resolutions)
}

// SubmitRiskReport - Quarterly Risk Report to Board/Commission
func SubmitRiskReport(c *gin.Context) {
	var report models.PensionRiskReport
	if err := c.ShouldBindJSON(&report); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit risk report"})
		return
	}
	c.JSON(http.StatusCreated, report)
}

// ==========================================
// ROUTES SETUP
// ==========================================

func RegisterPensionRoutes(r *gin.RouterGroup) {
	// Scheme & Funds
	r.POST("/schemes", CreatePensionScheme)
	r.GET("/schemes", GetPensionSchemes)
	r.POST("/funds", CreatePensionFund)

	// Trading
	r.POST("/instructions", CreateTradeInstruction)
	r.GET("/instruments", GetPensionInstruments)

	// Reporting
	r.GET("/reporting/performance/:id", GetFundPerformanceReports)
	r.POST("/reporting/performance/generate", GeneratePerformanceReport)

	// Fees
	r.POST("/fees", CreatePensionFeeStructure)
	// Corporate Actions
	r.GET("/corporate-actions", GetCorporateActions)
	r.POST("/corporate-actions", CreateCorporateAction)
	r.POST("/corporate-actions/:id/process", ProcessCorporateAction)
}

// ... existing code ...

// GetCorporateActions
func GetCorporateActions(c *gin.Context) {
	caService := services.NewPensionCorporateActionService()
	actions, err := caService.GetActions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, actions)
}

// ==========================================
// CORPORATE ACTIONS
// ==========================================

// CreateCorporateAction
func CreateCorporateAction(c *gin.Context) {
	var action models.PensionCorporateAction
	if err := c.ShouldBindJSON(&action); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	caService := services.NewPensionCorporateActionService()
	result, err := caService.CreateCorporateAction(action)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

// ProcessCorporateAction
func ProcessCorporateAction(c *gin.Context) {
	actionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action ID"})
		return
	}

	caService := services.NewPensionCorporateActionService()
	if err := caService.ProcessCorporateAction(actionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Corporate action processed successfully"})
}

// ... existing SeedPensionData ...

// ==========================================
// FEE MANAGEMENT
// ==========================================

// CreatePensionFeeStructure
func CreatePensionFeeStructure(c *gin.Context) {
	var fee models.PensionFeeStructure
	if err := c.ShouldBindJSON(&fee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&fee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create fee structure"})
		return
	}
	c.JSON(http.StatusCreated, fee)
}

// GetPensionFeeStructures returns all fee structures with lookup relationships
func GetPensionFeeStructures(c *gin.Context) {
	feeService := services.NewPencomFeeService()
	fees, err := feeService.GetAllFeeRates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, fees)
}

// GetCurrentFeeRates returns only currently active fee rates
func GetCurrentFeeRates(c *gin.Context) {
	feeService := services.NewPencomFeeService()
	fees, err := feeService.GetCurrentFeeRates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, fees)
}

// SeedPencomFeeRates seeds the PENCOM fee rates per Circular PenCom/TECH/ISD/2018/71
func SeedPencomFeeRates(c *gin.Context) {
	feeService := services.NewPencomFeeService()
	if err := feeService.SeedPencomFeeRates(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "PENCOM fee rates seeded per Circular PenCom/TECH/ISD/2018/71"})
}

// GetFeeEntityTypes returns all fee entity types (PFA, PFC, PENCOM)
func GetFeeEntityTypes(c *gin.Context) {
	var types []models.PensionFeeEntityType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, types)
}

// GetFeeBasisTypes returns all fee basis types (ASSET_BASED, INCOME_BASED)
func GetFeeBasisTypes(c *gin.Context) {
	var types []models.PensionFeeBasisType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, types)
}

// GetFeeSchemeTypes returns all fee scheme types (RSA, AES, CPFA)
func GetFeeSchemeTypes(c *gin.Context) {
	var types []models.PensionFeeSchemeType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, types)
}

// SeedPensionData populates the database with standard regulatory data
func SeedPensionData(c *gin.Context) {
	// 1. Seed Admin Types
	adminTypes := []models.PensionAdminType{
		{Name: "Pension Fund Administrator", Code: "PFA", Description: "Licensed to manage pension funds"},
		{Name: "Closed Pension Fund Administrator", Code: "CPFA", Description: "Manages pension funds for specific corporation"},
		{Name: "Pension Fund Custodian", Code: "PFC", Description: "Holds pension assets in custody"},
	}
	for _, t := range adminTypes {
		database.DB.FirstOrCreate(&t, models.PensionAdminType{Code: t.Code})
	}

	// 2. Seed Asset Classes (Standardized)
	assetClasses := []models.PensionAssetClass{
		{Name: "Ordinary Shares", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Federal Government Securities", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "State Government Securities", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "Corporate Debt Securities", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "Money Market Instruments", Type: "CASH", IsVariableIncome: false},
		{Name: "Open/Close-ended Funds", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Infrastructure Funds", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Private Equity Funds", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "REITs", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Supranational Bonds", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "Corporate Sukuk", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "Commercial Papers", Type: "CASH", IsVariableIncome: false},
		{Name: "Exchange Traded Funds", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Global Depositary Receipts", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Eurobonds", Type: "FIXED_INCOME", IsVariableIncome: false},
		{Name: "Exchange Traded Derivatives", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Commodity Warehouse Receipts (SKR)", Type: "VARIABLE_INCOME", IsVariableIncome: true},
		{Name: "Real Estate Properties", Type: "REAL_ESTATE", IsVariableIncome: false},
	}
	for _, ac := range assetClasses {
		var existing models.PensionAssetClass
		if err := database.DB.Where("name = ?", ac.Name).First(&existing).Error; err != nil {
			// Not found, create it
			database.DB.Create(&ac)
		}
	}

	// 3. Seed Fund Types (Multi-Fund Structure - Section 8)
	fundTypes := []models.PensionFundType{
		{Name: "Fund I", Code: "FUND_I", MinAge: 0, MaxAge: 49, RequiresFormalRequest: true, MaxVariableIncomePercent: 95.0, Description: "Variable Income Specialized Fund"},
		{Name: "Fund II", Code: "FUND_II", MinAge: 0, MaxAge: 49, RequiresFormalRequest: false, MaxVariableIncomePercent: 75.0, Description: "Default Fund for Active Contributors < 50"},
		{Name: "Fund III", Code: "FUND_III", MinAge: 50, MaxAge: 60, RequiresFormalRequest: false, MaxVariableIncomePercent: 20.0, Description: "Default Fund for Active Contributors >= 50"},
		{Name: "Fund IV (Retiree)", Code: "FUND_IV", MinAge: 50, MaxAge: 120, RequiresFormalRequest: false, MaxVariableIncomePercent: 10.0, Description: "Retiree Fund"},
		{Name: "Fund V (Micro - Conservative)", Code: "FUND_V_CONS", MinAge: 18, MaxAge: 120, RequiresFormalRequest: false, MaxVariableIncomePercent: 5.0, Description: "Micro Pension Conservative"},
		{Name: "Fund V (Micro - Growth)", Code: "FUND_V_GROWTH", MinAge: 18, MaxAge: 120, RequiresFormalRequest: false, MaxVariableIncomePercent: 45.0, Description: "Micro Pension Growth"},
		{Name: "Fund VI (Active Non-Interest)", Code: "FUND_VI_ACTIVE", MinAge: 0, MaxAge: 120, RequiresFormalRequest: true, MaxVariableIncomePercent: 75.0, Description: "Non-Interest Active"},
		{Name: "Fund VI (Retiree Non-Interest)", Code: "FUND_VI_RETIREE", MinAge: 50, MaxAge: 120, RequiresFormalRequest: true, MaxVariableIncomePercent: 10.0, Description: "Non-Interest Retiree"},
		{Name: "Fund VII (Dollar)", Code: "FUND_VII", MinAge: 0, MaxAge: 120, RequiresFormalRequest: true, MaxVariableIncomePercent: 30.0, Description: "Dollar Denominated Fund"},
	}
	for _, ft := range fundTypes {
		var existing models.PensionFundType
		if err := database.DB.Where("code = ?", ft.Code).First(&existing).Error; err != nil {
			database.DB.Create(&ft)
		}
	}

	// 4. Seed Investment Limits (Section 9 Matrix - Zero Hardcoding)
	// Helper function to create limit
	createLimit := func(fundCode, assetName, scope string, maxPct float64, rating string, desc string) {
		var fundTypeID *uuid.UUID
		var assetClass models.PensionAssetClass

		if fundCode != "ALL" {
			var ft models.PensionFundType
			if err := database.DB.Where("code = ?", fundCode).First(&ft).Error; err == nil {
				fundTypeID = &ft.ID
			}
		}
		database.DB.Where("name = ?", assetName).First(&assetClass)

		if assetClass.ID != uuid.Nil && (fundCode == "ALL" || (fundTypeID != nil)) {
			limit := models.PensionInvestmentLimit{
				// TenantID: tenantID, // Seeding usually auto-fills or we assume context.
				// NOTE: Previous error was *uuid.UUID type.
				// Also database schema for seeded data might assume specific tenant.
				// For now, let's omit TenantID explicitly if using a global seed mode or if GORM hooks handle it.
				// Or better, fetch a tenant.

				AssetClassID: assetClass.ID,
				Scope:        scope,
				MaxPercent:   maxPct,
				Description:  desc,
			}
			if rating != "" {
				limit.RatingCondition = rating
			}
			limit.FundTypeID = fundTypeID

			// Hardcode TenantID for safety
			var t models.Tenant
			if err := database.DB.First(&t).Error; err == nil {
				limit.TenantID = t.ID
			}

			database.DB.Where("description = ?", limit.Description).FirstOrCreate(&limit)
		}
	}

	// === GLOBAL LIMITS (ALL FUNDS - Section 9.1-9.3) ===
	createLimit("ALL", "Ordinary Shares", "PER_ISSUER", 7.5, "", "Max 7.5% in one listed company (Sec 9.3)")
	createLimit("ALL", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 40.0, "", "Max 40% Global Corporate Debt (Generous Limit)") // Note: Specific Fund II/III overrides below

	// === FUND II LIMITS (Data Provided by User) ===
	// 1. Government Securities
	createLimit("FUND_II", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 50.0, "", "FGN Securities 50% (Fund II)")
	// 2. Corporate Debt
	createLimit("FUND_II", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 40.0, "", "Corp Debt 40% (Fund II)")
	createLimit("FUND_II", "Corporate Debt Securities", "PER_ISSUE", 25.0, "BBB", "Corp Debt Issue Limit BBB (Fund II)")
	createLimit("FUND_II", "Corporate Debt Securities", "PER_ISSUE", 30.0, "A", "Corp Debt Issue Limit A (Fund II)")
	// 3. Money Market
	createLimit("FUND_II", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 30.0, "", "Money Market 30% (Fund II)")
	createLimit("FUND_II", "Commercial Papers", "PER_ISSUER", 5.0, "A", "CP Issuer Limit Min 'A' (Fund II)")
	// 4. Ordinary Shares
	createLimit("FUND_II", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 25.0, "", "Equity 25% (Fund II)")
	createLimit("FUND_II", "Ordinary Shares", "PER_ISSUER", 5.0, "", "Equity Issuer Limit 5% (Fund II)")
	// 5. Infrastructure / PE
	createLimit("FUND_II", "Infrastructure Funds", "GLOBAL_ASSET_CLASS", 20.0, "", "Infra Funds 20% (Fund II)")
	createLimit("FUND_II", "Private Equity Funds", "GLOBAL_ASSET_CLASS", 10.0, "", "PE Funds 10% (Fund II)")
	createLimit("FUND_II", "Open/Close-ended Funds", "GLOBAL_ASSET_CLASS", 20.0, "", "Mutual Funds 20% (Fund II)")

	// === FUND III LIMITS (Data Provided by User) ===
	// 1. Government Securities (Higher Allocation)
	createLimit("FUND_III", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 70.0, "", "FGN Securities 70% (Fund III)")
	createLimit("FUND_III", "State Government Securities", "GLOBAL_ASSET_CLASS", 20.0, "", "State Govt 20% (Fund III) - If ISPO backed")

	// 2. Corporate Debt (Conservative)
	createLimit("FUND_III", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 30.0, "", "Corp Debt 30% (Fund III)")
	createLimit("FUND_III", "Corporate Debt Securities", "PER_ISSUE", 25.0, "BBB", "Corp Debt Issue BBB (Fund III)")

	// 3. Money Market (Safe Haven)
	createLimit("FUND_III", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 40.0, "", "Money Market 40% (Fund III)") // Increased for safety
	createLimit("FUND_III", "Commercial Papers", "PER_ISSUER", 7.5, "AA", "CP High Quality Limit (Fund III)")

	// 4. Variable Income (Severely Restricted - Sec 8.1.v)
	createLimit("FUND_III", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 10.0, "", "Equity 10% (Fund III) - Max is 20% Total Var Income")
	createLimit("FUND_III", "Private Equity Funds", "GLOBAL_ASSET_CLASS", 2.0, "", "PE Funds 2% (Fund III)")

	// === FUND IV LIMITS (Retiree Fund - Conservative) ===
	// 1. Government Securities (High Allocation for Safety)
	createLimit("FUND_IV", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 80.0, "", "FGN Securities 80% (Fund IV)")
	createLimit("FUND_IV", "State Government Securities", "GLOBAL_ASSET_CLASS", 20.0, "", "State Govt 20% (Fund IV)")

	// 2. Corporate Debt
	createLimit("FUND_IV", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 45.0, "", "Corp Debt 45% (Fund IV)")
	createLimit("FUND_IV", "Corporate Debt Securities", "PER_ISSUER", 5.0, "", "Corp Debt Issuer 5% (Fund IV)")

	// 3. Money Market
	createLimit("FUND_IV", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 35.0, "", "Money Market 35% (Fund IV)")

	// 4. Variable Income (Minimal)
	createLimit("FUND_IV", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 5.0, "", "Equity 5% (Fund IV)")
	createLimit("FUND_IV", "Infrastructure Funds", "GLOBAL_ASSET_CLASS", 0.0, "", "Infra Funds 0% (Fund IV)")
	createLimit("FUND_IV", "Private Equity Funds", "GLOBAL_ASSET_CLASS", 0.0, "", "PE Funds 0% (Fund IV)")
	createLimit("FUND_IV", "Open/Close-ended Funds", "GLOBAL_ASSET_CLASS", 5.0, "", "Mutual Funds 5% (Fund IV)")

	// === FUND V LIMITS (Micro Pension - Conservative) ===
	// 1. Government Securities
	createLimit("FUND_V_CONS", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 60.0, "", "FGN Securities 60% (Fund V Cons)")

	// 2. Corporate Debt
	createLimit("FUND_V_CONS", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 35.0, "", "Corp Debt 35% (Fund V Cons)")
	createLimit("FUND_V_CONS", "Corporate Debt Securities", "PER_ISSUER", 7.5, "", "Corp Debt Issuer 7.5% (Fund V Cons)")

	// 3. Money Market (High Liquidity)
	createLimit("FUND_V_CONS", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 60.0, "", "Money Market 60% (Fund V Cons)")

	// 4. Ordinary Shares
	createLimit("FUND_V_CONS", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 5.0, "", "Equity 5% (Fund V Cons)")

	// === FUND V LIMITS (Micro Pension - Growth) ===
	// 1. Government Securities
	createLimit("FUND_V_GROWTH", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 50.0, "", "FGN Securities 50% (Fund V Growth)")

	// 2. Corporate Debt
	createLimit("FUND_V_GROWTH", "Corporate Debt Securities", "GLOBAL_ASSET_CLASS", 40.0, "", "Corp Debt 40% (Fund V Growth)")
	createLimit("FUND_V_GROWTH", "Corporate Debt Securities", "PER_ISSUER", 7.5, "", "Corp Debt Issuer 7.5% (Fund V Growth)")

	// 3. Money Market
	createLimit("FUND_V_GROWTH", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 30.0, "", "Money Market 30% (Fund V Growth)")

	// 4. Variable Income
	createLimit("FUND_V_GROWTH", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 25.0, "", "Equity 25% (Fund V Growth)")
	createLimit("FUND_V_GROWTH", "Ordinary Shares", "PER_ISSUER", 5.0, "", "Equity Issuer 5% (Fund V Growth)")

	// === FUND VI ACTIVE LIMITS (Non-Interest) ===
	// 1. Govt Sukuk
	createLimit("FUND_VI_ACTIVE", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 50.0, "", "FGN Sukuk 50% (Fund VI Active)")
	// 2. Corporate Sukuk
	createLimit("FUND_VI_ACTIVE", "Corporate Sukuk", "GLOBAL_ASSET_CLASS", 40.0, "", "Corp Sukuk 40% (Fund VI Active)")
	createLimit("FUND_VI_ACTIVE", "Corporate Sukuk", "PER_ISSUER", 7.5, "", "Corp Sukuk Issuer 7.5% (Fund VI Active)")
	// 3. Supranational
	createLimit("FUND_VI_ACTIVE", "Supranational Bonds", "GLOBAL_ASSET_CLASS", 20.0, "", "Supra Sukuk 20% (Fund VI Active)")
	// 4. Money Market (Shari'ah)
	createLimit("FUND_VI_ACTIVE", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 60.0, "", "Shari'ah Money Market 60% (Fund VI Active)")
	// 5. Equity (Shari'ah)
	createLimit("FUND_VI_ACTIVE", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 25.0, "", "Shari'ah Equity 25% (Fund VI Active)")
	createLimit("FUND_VI_ACTIVE", "Ordinary Shares", "PER_ISSUER", 5.0, "", "Equity Issuer 5% (Fund VI Active)")
	// 6. Funds
	createLimit("FUND_VI_ACTIVE", "Infrastructure Funds", "GLOBAL_ASSET_CLASS", 20.0, "", "Infra Funds 20% (Fund VI Active)")
	createLimit("FUND_VI_ACTIVE", "Private Equity Funds", "GLOBAL_ASSET_CLASS", 10.0, "", "PE Funds 10% (Fund VI Active)")

	// === FUND VI RETIREE LIMITS (Non-Interest) ===
	// 1. Govt Sukuk (Higher Safety)
	createLimit("FUND_VI_RETIREE", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 80.0, "", "FGN Sukuk 80% (Fund VI Retiree)")
	createLimit("FUND_VI_RETIREE", "State Government Securities", "GLOBAL_ASSET_CLASS", 20.0, "", "State Sukuk 20% (Fund VI Retiree)")
	// 2. Corporate Sukuk
	createLimit("FUND_VI_RETIREE", "Corporate Sukuk", "GLOBAL_ASSET_CLASS", 45.0, "", "Corp Sukuk 45% (Fund VI Retiree)")
	// 3. Supranational
	createLimit("FUND_VI_RETIREE", "Supranational Bonds", "GLOBAL_ASSET_CLASS", 20.0, "", "Supra Sukuk 20% (Fund VI Retiree)")
	// 4. Money Market (Restricted)
	createLimit("FUND_VI_RETIREE", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 35.0, "", "Shari'ah Money Market 35% (Fund VI Retiree)")
	// 5. Equity (Minimal)
	createLimit("FUND_VI_RETIREE", "Ordinary Shares", "GLOBAL_ASSET_CLASS", 5.0, "", "Shari'ah Equity 5% (Fund VI Retiree)")
	createLimit("FUND_VI_RETIREE", "Infrastructure Funds", "GLOBAL_ASSET_CLASS", 0.0, "", "Infra Funds 0% (Fund VI Retiree)")
	createLimit("FUND_VI_RETIREE", "Private Equity Funds", "GLOBAL_ASSET_CLASS", 0.0, "", "PE Funds 0% (Fund VI Retiree)")
	createLimit("FUND_VI_RETIREE", "Open/Close-ended Funds", "GLOBAL_ASSET_CLASS", 5.0, "", "Mutual Funds 5% (Fund VI Retiree)")

	// === FUND VII LIMITS (Foreign Currency) ===
	// 1. FGN Eurobonds
	createLimit("FUND_VII", "Federal Government Securities", "GLOBAL_ASSET_CLASS", 80.0, "", "FGN Eurobonds 80% (Fund VII)")

	// 2. Corporate/Supra Foreign Bonds
	createLimit("FUND_VII", "Eurobonds", "GLOBAL_ASSET_CLASS", 30.0, "", "Corp/Supra Foreign Bonds 30% (Fund VII)")
	createLimit("FUND_VII", "Eurobonds", "PER_ISSUER", 15.0, "", "issuer Limit 15% (Fund VII)")

	// 3. Money Market
	createLimit("FUND_VII", "Money Market Instruments", "GLOBAL_ASSET_CLASS", 40.0, "", "Money Market 40% (Fund VII)")

	// 4. Funds / ETFs
	createLimit("FUND_VII", "Exchange Traded Funds", "GLOBAL_ASSET_CLASS", 20.0, "", "ETFs/Funds 20% (Fund VII)")

	// 5. GDRs
	createLimit("FUND_VII", "Global Depositary Receipts", "GLOBAL_ASSET_CLASS", 10.0, "", "GDRs 10% (Fund VII)")

	// 5. Seed Securities Exchanges
	exchanges := []models.PensionSecuritiesExchange{
		{Name: "Nigerian Exchange Group", Code: "NGX", IsSECApproved: true, IsComposite: true},
		{Name: "FMDQ Securities Exchange", Code: "FMDQ", IsSECApproved: true, IsComposite: true},
		{Name: "NASD OTC Securities Exchange", Code: "NASD", IsSECApproved: true, IsComposite: false},
		{Name: "Lagos Commodities and Futures Exchange", Code: "LCFE", IsSECApproved: true, IsComposite: false},
	}
	for _, e := range exchanges {
		database.DB.Where("code = ?", e.Code).FirstOrCreate(&e)
	}

	// 6. Section 13 Example: CPFA Internal Guideline (Real Estate)
	// We manually create this one since createLimit defaults to REGULATORY
	var realEstateAsset models.PensionAssetClass
	if err := database.DB.Where("name = ?", "Real Estate Properties").First(&realEstateAsset).Error; err == nil {
		cpfaLimit := models.PensionInvestmentLimit{
			AssetClassID:  realEstateAsset.ID,
			Scope:         "GLOBAL_ASSET_CLASS",
			MaxPercent:    20.0, // CPFA can invest in Real Estate (Sec 13.6)
			GuidelineType: "INTERNAL",
			Description:   "Direct Real Estate 20% (CPFA Internal)",
			// SchemeID would be set here for specific CPFA
		}
		// Assuming we have a tenant
		var t models.Tenant
		if err := database.DB.First(&t).Error; err == nil {
			cpfaLimit.TenantID = t.ID
		}
		database.DB.Where("description = ?", cpfaLimit.Description).FirstOrCreate(&cpfaLimit)
	}

	// 7. Seed Committee Types

	// 6. Seed Committee Types
	committeeTypes := []models.PensionCommitteeType{
		{Name: "Investment Strategy Committee", Code: "INVESTMENT_STRATEGY", Description: "Formulates investment strategy", RequiredByLaw: true},
		{Name: "Risk Management Committee", Code: "RISK_MANAGEMENT", Description: "Oversight of risk profile", RequiredByLaw: true},
		{Name: "Audit Committee", Code: "AUDIT", Description: "Internal audit and compliance", RequiredByLaw: true},
	}
	for _, t := range committeeTypes {
		database.DB.FirstOrCreate(&t, models.PensionCommitteeType{Code: t.Code})
	}

	// 6. Seed Rating Agencies (Section 6.1)
	ratingAgencies := []models.PensionRatingAgency{
		{Name: "Agusto & Co.", IsSECRegistered: true, IsInternational: false},
		{Name: "GCR Ratings", IsSECRegistered: true, IsInternational: false},
		{Name: "DataPro", IsSECRegistered: true, IsInternational: false},
		{Name: "S&P Global Ratings", IsSECRegistered: false, IsInternational: true}, // Recognized Foreign
		{Name: "Fitch Ratings", IsSECRegistered: false, IsInternational: true},      // Recognized Foreign
		{Name: "Moody's Investors Service", IsSECRegistered: false, IsInternational: true},
	}
	for _, t := range ratingAgencies {
		database.DB.FirstOrCreate(&t, models.PensionRatingAgency{Name: t.Name})
	}

	// 7. Seed System Configurations (Regulatory Limits - Zero Hardcoding)
	configs := []models.PensionSystemConfig{
		{Key: "CO_INVESTMENT_LIMIT_PERCENT", Value: "50.0", CircularReference: "Section 6.2.11.v"},
		{Key: "MBS_COLLATERAL_RATIO", Value: "1.3", CircularReference: "Section 6.2.5.1.iii"},
		{Key: "ABS_COLLATERAL_RATIO", Value: "1.4", CircularReference: "Section 6.2.6.1.iii"},
		{Key: "PRIVATE_DEBT_GUARANTEE_PERCENT", Value: "70.0", CircularReference: "Section 6.2.3.2.v"},
		{Key: "INFRA_FUND_MANAGER_RETENTION_PCT_HIGH", Value: "3.0", CircularReference: "Section 6.2.4.2.i"}, // No Sovereign
		{Key: "INFRA_FUND_MANAGER_RETENTION_PCT_LOW", Value: "1.0", CircularReference: "Section 6.2.4.2.j"},  // Sovereign Partner
		{Key: "PE_LOCAL_INVESTMENT_PERCENT", Value: "30.0", CircularReference: "Section 6.2.10.x"},
		{Key: "SECURITIES_LENDING_LIMIT_PERCENT", Value: "30.0", CircularReference: "Section 6.2.11.2"},
		{Key: "RELATED_PARTY_TRADING_LIMIT_PERCENT", Value: "30.0", Description: "Max % of trading volume through related party brokers (Sec 7.5)"},
		{Key: "VIOLATION_REBALANCE_DAYS", Value: "30", Description: "Days to rebalance after willful violation (Sec 10.2)"},
		{Key: "RATING_DOWNGRADE_DIVEST_MONTHS", Value: "3", Description: "Months to divest after bank rating failure (Sec 10.3)"},
	}
	for _, c := range configs {
		database.DB.FirstOrCreate(&c, models.PensionSystemConfig{Key: c.Key})
	}

	// 8. Seed Fee Entity Types (PFA, PFC, PENCOM)
	feeEntityTypes := []models.PensionFeeEntityType{
		{Code: "PFA", Name: "Pension Fund Administrator", Description: "Licensed to manage pension funds"},
		{Code: "PFC", Name: "Pension Fund Custodian", Description: "Holds pension fund assets in custody"},
		{Code: "PENCOM", Name: "National Pension Commission", Description: "Regulatory fee to PENCOM"},
	}
	for _, t := range feeEntityTypes {
		database.DB.Where("code = ?", t.Code).FirstOrCreate(&t)
	}

	// 9. Seed Fee Basis Types
	feeBasisTypes := []models.PensionFeeBasisType{
		{Code: "ASSET_BASED", Name: "Asset-Based Fee", Description: "% per annum of Net Asset Value (NAV)"},
		{Code: "INCOME_BASED", Name: "Income-Based Fee", Description: "% of monthly pension income"},
	}
	for _, t := range feeBasisTypes {
		database.DB.Where("code = ?", t.Code).FirstOrCreate(&t)
	}

	// 10. Seed Fee Scheme Types
	feeSchemeTypes := []models.PensionFeeSchemeType{
		{Code: "RSA", Name: "Retirement Savings Account", Description: "Multi-Fund Structure (Funds I-VII)"},
		{Code: "AES", Name: "Approved Existing Scheme", Description: "Approved Existing Scheme funds"},
		{Code: "CPFA", Name: "Closed Pension Fund Administrator", Description: "Closed PFA scheme"},
	}
	for _, t := range feeSchemeTypes {
		database.DB.Where("code = ?", t.Code).FirstOrCreate(&t)
	}

	// NOTE: Default Fee Structures are now database-driven.
	// Use admin UI or API to create fee structures referencing the lookup tables above.
	// Example fee rates per PENCOM Circular PenCom/TECH/ISD/2018/71:
	// - PFA: 1.2-1.6% (Fund-dependent), PFC: 0.25-0.4%, PENCOM: 0.175-0.25%

	// 11. Seed Default Scheme, Custodian, Funds, Instruments (TEST DATA)
	var tenant models.Tenant

	// Prefer Tenant from Context
	if tid, exists := c.Get("tenant_id"); exists {
		database.DB.First(&tenant, "id = ?", tid)
	}

	// Fallback to first tenant if not found (e.g. admin seeding)
	if tenant.ID == uuid.Nil {
		if err := database.DB.First(&tenant).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No tenant found to seed data for"})
			return
		}
	}

	// Now seed test entities for the tenant (always runs if we have a tenant)
	// A. Create Default Custodian
	custodian := models.PensionCustodian{
		Name:          "First Pension Custodian",
		LicenseNumber: "PFC-001",
	}
	database.DB.FirstOrCreate(&custodian, models.PensionCustodian{Name: custodian.Name})

	// B. Create Default Administrator (PFA)
	// We need an Admin Type first
	var pfaType models.PensionAdminType
	database.DB.Where("code = ?", "PFA").First(&pfaType)

	admin := models.PensionAdministrator{
		TenantID:      tenant.ID,
		AdminTypeID:   pfaType.ID,
		LicenseNumber: "PFA-001",
	}
	// Check by tenant
	database.DB.Where("tenant_id = ?", tenant.ID).FirstOrCreate(&admin)

	// C. Create Default Scheme
	scheme := models.PensionScheme{
		AdministratorID: admin.ID,
		Name:            "Stanbic IBTC RSA Scheme",
		SchemeType:      "RSA",
		ApprovalDate:    time.Now().AddDate(-5, 0, 0),
	}
	database.DB.Where("name = ?", scheme.Name).FirstOrCreate(&scheme)

	// D. Create Funds (Fund I, II, III, IV)
	fundsToSeed := []string{"FUND_I", "FUND_II", "FUND_III", "FUND_IV"}
	for _, code := range fundsToSeed {
		var ft models.PensionFundType
		if err := database.DB.Where("code = ?", code).First(&ft).Error; err == nil {
			fund := models.PensionFund{
				TenantID:    tenant.ID,
				SchemeID:    scheme.ID,
				FundTypeID:  ft.ID,
				Name:        "Stanbic " + ft.Name,
				CustodianID: custodian.ID,
				UnitPrice:   1.0000,
			}
			database.DB.Where("name = ?", fund.Name).FirstOrCreate(&fund)
		}
	}

	// E. Create Instruments
	// FGN Bond
	var fgnClass models.PensionAssetClass
	if err := database.DB.Where("name = ?", "Federal Government Securities").First(&fgnClass).Error; err == nil {
		inst := models.PensionInstrument{
			TenantID:     tenant.ID,
			AssetClassID: fgnClass.ID,
			Symbol:       "FGN-2050",
			Name:         "FGN Bond 2050 Series - 14.5%",
			Issuer:       "Federal Government of Nigeria",
			IssueDate:    time.Now().AddDate(-1, 0, 0),
			CouponRate:   14.5,
			Currency:     "NGN",
		}
		database.DB.Where("symbol = ?", inst.Symbol).FirstOrCreate(&inst)
	}

	// Equity
	var equityClass models.PensionAssetClass
	if err := database.DB.Where("name = ?", "Ordinary Shares").First(&equityClass).Error; err == nil {
		insts := []models.PensionInstrument{
			{Symbol: "ZENITHBANK", Name: "Zenith Bank PLC", Issuer: "Zenith Bank"},
			{Symbol: "MTNN", Name: "MTN Nigeria Communications PLC", Issuer: "MTN Nigeria"},
			{Symbol: "DANGCEM", Name: "Dangote Cement PLC", Issuer: "Dangote Cement"},
		}
		for _, i := range insts {
			i.TenantID = tenant.ID
			i.AssetClassID = equityClass.ID
			i.Currency = "NGN"
			i.IssueDate = time.Now().AddDate(-5, 0, 0)
			database.DB.Where("symbol = ?", i.Symbol).FirstOrCreate(&i)
		}
	}

	// F. Create Cash Asset Class and Instrument
	var cashClass models.PensionAssetClass
	// Find by Name (legacy "Cash & Bank Balances" or new "Cash & Money Market") OR Type
	if err := database.DB.Where("name IN ? OR type = ?", []string{"Cash & Bank Balances", "Cash & Money Market"}, "CASH").First(&cashClass).Error; err == nil {
		// Found! Update it to ensure Type is CASH
		cashClass.Type = "CASH"
		cashClass.Name = "Cash & Money Market" // Standardize Name
		database.DB.Save(&cashClass)
	} else {
		// Not found, create it
		cashClass = models.PensionAssetClass{
			Name: "Cash & Money Market",
			Type: "CASH",
		}
		database.DB.Create(&cashClass)
	}

	var cashInst models.PensionInstrument
	database.DB.Where("symbol = ?", "NGN-CASH").FirstOrCreate(&cashInst, models.PensionInstrument{
		TenantID:     tenant.ID,
		AssetClassID: cashClass.ID,
		Symbol:       "NGN-CASH",
		Name:         "Nigerian Naira Cash",
		Issuer:       "CBN",
		Currency:     "NGN",
	})

	// G. Seed Initial Holdings for Funds (1 Billion NGN each)
	var seededFunds []models.PensionFund
	database.DB.Where("tenant_id = ?", tenant.ID).Find(&seededFunds)
	for _, fund := range seededFunds {
		holding := models.PensionPortfolioHolding{
			FundID:       fund.ID,
			InstrumentID: cashInst.ID,
		}
		// One billion cash
		database.DB.Where("fund_id = ? AND instrument_id = ?", fund.ID, cashInst.ID).
			Attrs(models.PensionPortfolioHolding{
				Quantity:    1000000000,
				MarketValue: 1000000000,
				AverageCost: 1.0,
			}).FirstOrCreate(&holding)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pension regulatory data and test entities seeded successfully"})
}

// GetPensionFunds returns all pension funds
func GetPensionFunds(c *gin.Context) {
	var funds []models.PensionFund
	if err := database.DB.Preload("FundType").Find(&funds).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Debug: log how many funds found
	fmt.Printf("[GetPensionFunds] Found %d funds\n", len(funds))
	c.JSON(http.StatusOK, funds)
}

// GetMyLimitStatus returns the current user's limit status (usage vs max)
func GetMyLimitStatus(c *gin.Context) {
	userID, _ := c.Get("userID")
	tenantID, _ := middleware.GetTenantID(c)

	db := database.GetDB()

	// 1. Get active limits for user
	var limits []models.PensionUserAuthorizationLimit
	if err := db.Preload("LimitType").
		Where("tenant_id = ? AND user_id = ? AND is_active = ?", tenantID, userID, true).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to >= ?", time.Now()).
		Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch limits"})
		return
	}

	type LimitStatus struct {
		LimitID    uuid.UUID `json:"limit_id"`
		Name       string    `json:"name"`  // e.g. "Daily Total"
		Scope      string    `json:"scope"` // e.g. "ALL_FUNDS" or Fund Name
		MaxAmount  float64   `json:"max_amount"`
		UsedAmount float64   `json:"used_amount"`
		Remaining  float64   `json:"remaining"`
		LimitType  string    `json:"limit_type"`
	}

	var statusList []LimitStatus

	// 2. Calculate usage for each limit
	for _, limit := range limits {
		var used float64

		switch limit.LimitType.Code {
		case models.PensionLimitDailyTotal:
			today := time.Now().Truncate(24 * time.Hour)
			db.Model(&models.PensionTradeInstruction{}).
				Where("tenant_id = ? AND authorized_by = ? AND created_at >= ?", tenantID, userID, today).
				Select("COALESCE(SUM(amount), 0)").
				Joins("JOIN pension_instruction_lines ON pension_instruction_lines.instruction_id = pension_trade_instructions.id").
				Scan(&used)

		case models.PensionLimitMonthlyTotal:
			now := time.Now()
			monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			db.Model(&models.PensionTradeInstruction{}).
				Where("tenant_id = ? AND authorized_by = ? AND created_at >= ?", tenantID, userID, monthStart).
				Select("COALESCE(SUM(amount), 0)").
				Joins("JOIN pension_instruction_lines ON pension_instruction_lines.instruction_id = pension_trade_instructions.id").
				Scan(&used)

		case models.PensionLimitSingleTrade:
			used = 0 // Single trade limit applies per trade, "usage" doesn't accumulate
		}

		// Scope description
		scope := "Global"
		if limit.FundID != nil {
			// Optimization: could preload Fund, but for now getting name effectively
			var fund models.PensionFund
			db.Select("name").First(&fund, limit.FundID)
			scope = "Fund: " + fund.Name
		} else if limit.AssetClassID != nil {
			var ac models.PensionAssetClass
			db.Select("name").First(&ac, limit.AssetClassID)
			scope = "Asset Class: " + ac.Name
		}

		statusList = append(statusList, LimitStatus{
			LimitID:    limit.ID,
			Name:       limit.LimitType.Name,
			Scope:      scope,
			MaxAmount:  limit.MaxAmount,
			UsedAmount: used,
			Remaining:  limit.MaxAmount - used,
			LimitType:  limit.LimitType.Code,
		})
	}

	c.JSON(http.StatusOK, statusList)
}

// GetPensionDashboardStats returns high-level metrics
func GetPensionDashboardStats(c *gin.Context) {
	var fundsCount int64
	database.DB.Model(&models.PensionFund{}).Count(&fundsCount)

	var assetsCount int64
	database.DB.Model(&models.PensionAssetClass{}).Count(&assetsCount)

	var limitsCount int64
	database.DB.Model(&models.PensionInvestmentLimit{}).Count(&limitsCount)

	// Quick aggregation of Violations per type (if any)
	// Commented out as table might be empty/skipped migration in some envs, but code is valid.

	c.JSON(http.StatusOK, gin.H{
		"total_funds":          fundsCount,
		"total_asset_classes":  assetsCount,
		"total_limits_defined": limitsCount,
		"compliance_status":    "Active",
	})
}

// GetPensionLimits returns the seeded investment limits
func GetPensionLimits(c *gin.Context) {
	var limits []models.PensionInvestmentLimit
	if err := database.DB.Preload("FundType").Preload("AssetClass").Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, limits)
}

// GetPensionFundTypes returns all fund types (Fund I-VII)
func GetPensionFundTypes(c *gin.Context) {
	var fundTypes []models.PensionFundType
	if err := database.DB.Find(&fundTypes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, fundTypes)
}

// GetPensionAssetClasses returns all asset classes
func GetPensionAssetClasses(c *gin.Context) {
	var assetClasses []models.PensionAssetClass
	if err := database.DB.Find(&assetClasses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assetClasses)
}

// GetPensionSystemConfigs returns all regulatory config parameters
func GetPensionSystemConfigs(c *gin.Context) {
	var configs []models.PensionSystemConfig
	if err := database.DB.Find(&configs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, configs)
}

// GetPensionRatingAgencies returns all rating agencies
func GetPensionRatingAgencies(c *gin.Context) {
	var agencies []models.PensionRatingAgency
	if err := database.DB.Find(&agencies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, agencies)
}

// GetPensionInstruments returns all instruments
func GetPensionInstruments(c *gin.Context) {
	var instruments []models.PensionInstrument
	// Preload AssetClass for better frontend display (e.g. "Zenith Bank (Equality)")
	if err := database.DB.Preload("AssetClass").Find(&instruments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, instruments)
}

// GetPensionExchanges returns all securities exchanges
func GetPensionExchanges(c *gin.Context) {
	var exchanges []models.PensionSecuritiesExchange
	if err := database.DB.Find(&exchanges).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exchanges)
}

// GetPensionLimitsByFund returns limits filtered by fund type code
func GetPensionLimitsByFund(c *gin.Context) {
	fundCode := c.Param("code")

	var fundType models.PensionFundType
	if err := database.DB.Where("code = ?", fundCode).First(&fundType).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Fund type not found"})
		return
	}

	var limits []models.PensionInvestmentLimit
	// Get limits specific to this fund OR global limits (FundTypeID is NULL)
	if err := database.DB.Preload("AssetClass").
		Where("fund_type_id = ? OR fund_type_id IS NULL", fundType.ID).
		Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"fund_type": fundType,
		"limits":    limits,
	})
}

// GetPensionViolations returns all limit violations
func GetPensionViolations(c *gin.Context) {
	tenantID := uuid.Nil
	if tid, exists := c.Get("tenantID"); exists {
		tenantID = tid.(uuid.UUID)
	}

	var violations []models.PensionLimitViolation
	query := database.DB.Preload("Fund").Preload("AssetClass")
	if tenantID != uuid.Nil {
		query = query.Where("tenant_id = ?", tenantID)
	}

	if err := query.Find(&violations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, violations)
}

// CreatePensionViolation logs a new compliance violation
func CreatePensionViolation(c *gin.Context) {
	tenantID := uuid.Nil
	if tid, exists := c.Get("tenantID"); exists {
		tenantID = tid.(uuid.UUID)
	}

	var violation models.PensionLimitViolation
	if err := c.ShouldBindJSON(&violation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Always override tenant_id with context for security
	if tenantID != uuid.Nil {
		violation.TenantID = tenantID
	}

	if err := database.DB.Create(&violation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create violation"})
		return
	}

	// Publish ComplianceViolation event for alerting
	events.GetBus().Publish(events.NewEvent(
		events.ComplianceViolation,
		"", // TenantID from violation if available
		map[string]any{
			"violation_id": violation.ID,
			"fund_id":      violation.FundID,
			"type":         violation.ViolationType,
			"severity":     "HIGH",
		},
	))

	c.JSON(http.StatusCreated, violation)
}

// GetPensionCommitteeTypes returns all committee types
func GetPensionCommitteeTypes(c *gin.Context) {
	var types []models.PensionCommitteeType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, types)
}

// GetPensionAdminTypes returns PFA/CPFA/PFC types
func GetPensionAdminTypes(c *gin.Context) {
	var types []models.PensionAdminType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, types)
}

// CheckPreTradeCompliance validates a proposed trade
func CheckPreTradeCompliance(c *gin.Context) {
	var request struct {
		FundID       string  `json:"fund_id" binding:"required"`
		InstrumentID string  `json:"instrument_id" binding:"required"`
		Amount       float64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fundID, err := uuid.Parse(request.FundID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	instrumentID, err := uuid.Parse(request.InstrumentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instrument ID"})
		return
	}

	complianceService := services.NewPensionComplianceService()
	result, err := complianceService.CheckPreTradeCompliance(fundID, instrumentID, request.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// RunComplianceScan triggers a full compliance scan of all funds
func RunComplianceScan(c *gin.Context) {
	tenantID := uuid.Nil
	if tid, exists := c.Get("tenantID"); exists {
		tenantID = tid.(uuid.UUID)
	}

	complianceService := services.NewPensionComplianceService()
	violations, err := complianceService.RunDailyComplianceScan(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Compliance scan completed",
		"violations_found": len(violations),
		"violations":       violations,
	})
}

// GetFundComplianceStatus returns the compliance status of a specific fund
func GetFundComplianceStatus(c *gin.Context) {
	fundIDStr := c.Param("id")
	fundID, err := uuid.Parse(fundIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	complianceService := services.NewPensionComplianceService()
	status, violationCount := complianceService.GetFundComplianceStatus(fundID)

	c.JSON(http.StatusOK, gin.H{
		"fund_id":         fundID,
		"status":          status,
		"violation_count": violationCount,
	})
}

// UploadMarketPrices accepts bulk price updates
func UploadMarketPrices(c *gin.Context) {
	var request []services.UploadPriceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mocking Tenant/User ID for now
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	userID := uuid.Nil
	if uid, exists := c.Get("userID"); exists {
		userID = uid.(uuid.UUID)
	}
	if tid, exists := c.Get("tenantID"); exists {
		tenantID = tid.(uuid.UUID)
	}

	valService := services.NewPensionValuationService()
	if err := valService.UploadMarketPrices(tenantID, userID, request); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Prices uploaded successfully", "count": len(request)})
}

// ProcessDailyValuation runs the EOD job
func ProcessDailyValuation(c *gin.Context) {
	var request struct {
		ValuationDate time.Time `json:"valuation_date" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	valService := services.NewPensionValuationService()
	if err := valService.ProcessDailyValuation(request.ValuationDate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Valuation completed successfully"})
}

// GetFundPriceHistory returns historical NAVs
func GetFundPriceHistory(c *gin.Context) {
	fundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	valService := services.NewPensionValuationService()
	history, err := valService.GetPriceHistory(fundID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}

// GeneratePerformanceReport triggers report calculation
func GeneratePerformanceReport(c *gin.Context) {
	var request struct {
		FundID     string    `json:"fund_id" binding:"required"`
		ReportDate time.Time `json:"report_date" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fundID, err := uuid.Parse(request.FundID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	reportingService := services.NewPensionReportingService()
	report, err := reportingService.GeneratePerformanceReport(fundID, request.ReportDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ==========================================
// CONTRIBUTIONS (Phase 30)
// ==========================================

func PostBatchContributions(c *gin.Context) {
	// 1. RBAC Check (Casbin)
	// Assuming context has UserID/Role from middleware
	// For "Zero Hardcoding", policies are in DB. Enforcer checks (subject, object, action).
	// if !enforcer.Enforce(sub, "contributions", "write") { return 403 }

	var payload []models.ContributionPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid batch format"})
		return
	}

	// 2. Push to Queue
	// 2. Push to Queue / Workflow
	// Inject dependencies
	contribService := services.NewPensionContributionService(database.DB, services.GetTemporalClient())
	defer contribService.Close()

	// Get Tenant/User from context (mock for now if not available)
	tenantID := uuid.Nil
	userID := uuid.Nil
	if tid, exists := c.Get("tenant_id"); exists {
		tenantID = tid.(uuid.UUID)
	}
	if uid, exists := c.Get("user_id"); exists {
		userID = uid.(uuid.UUID)
	}

	batchID, err := contribService.ProcessBatchIngestion(payload, tenantID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish ContributionReceived event
	events.GetBus().Publish(events.NewEvent(
		events.ContributionReceived,
		tenantID.String(),
		map[string]any{
			"batch_id":     batchID,
			"record_count": len(payload),
			"user_id":      userID.String(),
		},
	))

	c.JSON(http.StatusAccepted, gin.H{
		"message":  "Batch accepted for processing via High-Performance Pipeline",
		"batch_id": batchID,
	})
}

// ==========================================
// BENEFITS (Phase 31)
// ==========================================

func SubmitBenefitApplication(c *gin.Context) {
	var request struct {
		ContributorID uuid.UUID `json:"contributor_id" binding:"required"`
		Type          string    `json:"type" binding:"required"`
		FinalSalary   float64   `json:"final_salary" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svc := services.NewPensionBenefitService(database.DB)
	app, err := svc.SubmitApplication(request.ContributorID, request.Type, request.FinalSalary)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, app)
}

func ApproveBenefitApplication(c *gin.Context) {
	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid application ID"})
		return
	}

	svc := services.NewPensionBenefitService(database.DB)
	if err := svc.ApproveApplication(appID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Benefit Approved and Payout Processed"})
}

func GetBenefitApplications(c *gin.Context) {
	svc := services.NewPensionBenefitService(database.DB)
	apps, err := svc.GetApplications()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, apps)
}

// GetFundPerformanceReports returns report history
func GetFundPerformanceReports(c *gin.Context) {
	fundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	reportingService := services.NewPensionReportingService()
	reports, err := reportingService.GetLatestReports(fundID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reports)
}

// ==========================================
// GOVERNMENT BOND ISSUERS (PENCOM/CIR/PSP/12/02)
// ==========================================

// GetGovernmentBondIssuers returns all government bond issuers (FG and States)
func GetGovernmentBondIssuers(c *gin.Context) {
	svc := services.NewGovernmentBondService()
	issuers, err := svc.GetAllIssuers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, issuers)
}

// GetEligibleBondIssuers returns only eligible issuers
func GetEligibleBondIssuers(c *gin.Context) {
	svc := services.NewGovernmentBondService()
	issuers, err := svc.GetEligibleIssuers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, issuers)
}

// GetBondIssuer returns a specific issuer by ID
func GetBondIssuer(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid issuer ID"})
		return
	}

	svc := services.NewGovernmentBondService()
	issuer, err := svc.GetIssuer(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Issuer not found"})
		return
	}
	c.JSON(http.StatusOK, issuer)
}

// CreateBondIssuer creates a new government bond issuer
func CreateBondIssuer(c *gin.Context) {
	var issuer models.GovernmentBondIssuer
	if err := c.ShouldBindJSON(&issuer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svc := services.NewGovernmentBondService()
	if err := svc.CreateIssuer(&issuer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, issuer)
}

// UpdateBondIssuer updates an existing issuer's eligibility data
func UpdateBondIssuer(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid issuer ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svc := services.NewGovernmentBondService()
	if err := svc.UpdateIssuer(id, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Issuer updated successfully"})
}

// SeedBondIssuers seeds FGN and all Nigerian states
func SeedBondIssuers(c *gin.Context) {
	svc := services.NewGovernmentBondService()
	if err := svc.SeedRequirements(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := svc.SeedIssuers(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Government bond issuers seeded (FGN + 37 states/FCT)"})
}

// GetBondEligibilityRequirements returns the 7 PENCOM requirements for state bonds
func GetBondEligibilityRequirements(c *gin.Context) {
	svc := services.NewGovernmentBondService()
	reqs, err := svc.GetRequirements()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reqs)
}

// CheckBondInvestmentEligibility checks if a specific issuer is eligible for investment
func CheckBondInvestmentEligibility(c *gin.Context) {
	issuerCode := c.Param("code")
	if issuerCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Issuer code required"})
		return
	}

	svc := services.NewGovernmentBondService()
	eligible, reason, err := svc.CheckBondInvestmentAllowed(issuerCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"issuer_code": issuerCode,
		"eligible":    eligible,
		"reason":      reason,
	})
}
