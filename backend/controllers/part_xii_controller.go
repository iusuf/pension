package controllers

import (
	"net/http"

	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PartXIIController handles Part XII investment compliance endpoints
type PartXIIController struct {
	service *services.PartXIIComplianceService
}

// NewPartXIIController creates a new controller instance
func NewPartXIIController() *PartXIIController {
	return &PartXIIController{
		service: services.NewPartXIIComplianceService(),
	}
}

// ==========================================
// COMPLIANCE CHECK ENDPOINTS
// ==========================================

// ValidateInvestmentRequest represents a validation request
type ValidateInvestmentRequest struct {
	FundID       string `json:"fund_id" binding:"required"`
	InstrumentID string `json:"instrument_id" binding:"required"`
	TradeID      string `json:"trade_id,omitempty"`
}

// ValidateInvestment validates an investment against Part XII rules
// @Summary Validate investment compliance
// @Tags Compliance
// @Param request body ValidateInvestmentRequest true "Validation Request"
// @Success 200 {object} models.PensionInvestmentCheck
// @Router /api/pension/compliance/validate [post]
func (c *PartXIIController) ValidateInvestment(ctx *gin.Context) {
	var req ValidateInvestmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	tenantID, exists := ctx.Get("tenant_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Tenant not identified"})
		return
	}

	fundID, err := uuid.Parse(req.FundID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund_id"})
		return
	}

	instrumentID, err := uuid.Parse(req.InstrumentID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instrument_id"})
		return
	}

	db := database.GetDB()
	var instrument models.PensionInstrument
	if err := db.Preload("Ratings").Where("id = ?", instrumentID).First(&instrument).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Instrument not found"})
		return
	}

	var trade *models.PensionTradeInstruction
	if req.TradeID != "" {
		tradeID, _ := uuid.Parse(req.TradeID)
		var t models.PensionTradeInstruction
		if err := db.Where("id = ?", tradeID).First(&t).Error; err == nil {
			trade = &t
		}
	}

	check, err := c.service.ValidateInvestment(ctx.Request.Context(), tenantID.(uuid.UUID), fundID, &instrument, trade)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, check)
}

// GetComplianceChecks returns compliance check history
// @Summary Get compliance check history
// @Tags Compliance
// @Param fund_id query string false "Filter by fund"
// @Param compliant query boolean false "Filter by compliance status"
// @Success 200 {array} models.PensionInvestmentCheck
// @Router /api/pension/compliance/checks [get]
func (c *PartXIIController) GetComplianceChecks(ctx *gin.Context) {
	tenantID, exists := ctx.Get("tenant_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Tenant not identified"})
		return
	}

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	if fundID := ctx.Query("fund_id"); fundID != "" {
		query = query.Where("fund_id = ?", fundID)
	}
	if compliant := ctx.Query("compliant"); compliant != "" {
		query = query.Where("is_compliant = ?", compliant == "true")
	}

	var checks []models.PensionInvestmentCheck
	if err := query.Order("checked_at desc").Limit(100).Find(&checks).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch checks"})
		return
	}

	ctx.JSON(http.StatusOK, checks)
}

// ==========================================
// RESTRICTED PARTY ENDPOINTS (Section 88-89)
// ==========================================

// AddRestrictedPartyRequest represents a restricted party addition
type AddRestrictedPartyRequest struct {
	PartyType    string `json:"party_type" binding:"required"` // SELF, SHAREHOLDER, DIRECTOR, etc.
	EntityName   string `json:"entity_name" binding:"required"`
	EntityID     string `json:"entity_id,omitempty"`
	Relationship string `json:"relationship,omitempty"`
	SectionRef   string `json:"section_ref"`
}

// AddRestrictedParty adds an entity to the restricted list
// @Summary Add restricted party
// @Tags Compliance
// @Param pfa_id path string true "PFA ID"
// @Param request body AddRestrictedPartyRequest true "Party Details"
// @Success 201 {object} models.PensionRestrictedParty
// @Router /api/pension/compliance/pfa/{pfa_id}/restricted-parties [post]
func (c *PartXIIController) AddRestrictedParty(ctx *gin.Context) {
	var req AddRestrictedPartyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	tenantID, _ := ctx.Get("tenant_id")
	pfaID, err := uuid.Parse(ctx.Param("pfa_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pfa_id"})
		return
	}

	party := models.PensionRestrictedParty{
		ID:           uuid.New(),
		TenantID:     tenantID.(uuid.UUID),
		PFAID:        pfaID,
		PartyType:    req.PartyType,
		EntityName:   req.EntityName,
		EntityID:     req.EntityID,
		Relationship: req.Relationship,
		SectionRef:   req.SectionRef,
		IsActive:     true,
	}

	db := database.GetDB()
	if err := db.Create(&party).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, party)
}

// GetRestrictedParties returns the restricted party list for a PFA
// @Summary Get restricted parties
// @Tags Compliance
// @Param pfa_id path string true "PFA ID"
// @Success 200 {array} models.PensionRestrictedParty
// @Router /api/pension/compliance/pfa/{pfa_id}/restricted-parties [get]
func (c *PartXIIController) GetRestrictedParties(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	pfaID, err := uuid.Parse(ctx.Param("pfa_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pfa_id"})
		return
	}

	db := database.GetDB()
	var parties []models.PensionRestrictedParty
	if err := db.Where("tenant_id = ? AND pfa_id = ? AND is_active = ?",
		tenantID.(uuid.UUID), pfaID, true).
		Order("party_type, entity_name").Find(&parties).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch parties"})
		return
	}

	ctx.JSON(http.StatusOK, parties)
}

// ==========================================
// PENALTY ENDPOINTS (Section 91)
// ==========================================

// GetPenalties returns pending penalties
// @Summary Get penalties
// @Tags Compliance
// @Param pfa_id query string false "Filter by PFA"
// @Param status query string false "Filter by status"
// @Success 200 {array} models.PensionInvestmentPenalty
// @Router /api/pension/compliance/penalties [get]
func (c *PartXIIController) GetPenalties(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	if pfaID := ctx.Query("pfa_id"); pfaID != "" {
		query = query.Where("pfa_id = ?", pfaID)
	}
	if status := ctx.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var penalties []models.PensionInvestmentPenalty
	if err := query.Order("violation_date desc").Find(&penalties).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch penalties"})
		return
	}

	ctx.JSON(http.StatusOK, penalties)
}

// ==========================================
// MORTGAGE EQUITY ENDPOINTS (Section 89.2)
// ==========================================

// MortgageEquityRequest represents a mortgage equity application
type MortgageEquityRequest struct {
	RSAAccountID    string  `json:"rsa_account_id" binding:"required"`
	PropertyAddress string  `json:"property_address" binding:"required"`
	PropertyValue   float64 `json:"property_value" binding:"required"`
	MortgageAmount  float64 `json:"mortgage_amount" binding:"required"`
	LenderName      string  `json:"lender_name" binding:"required"`
	RequestedEquity float64 `json:"requested_equity" binding:"required"`
}

// ApplyMortgageEquity submits a Section 89(2) application
// @Summary Apply for mortgage equity withdrawal
// @Tags Compliance
// @Param contributor_id path string true "Contributor ID"
// @Param request body MortgageEquityRequest true "Application"
// @Success 201 {object} models.PensionMortgageEquity
// @Router /api/pension/compliance/contributors/{contributor_id}/mortgage-equity [post]
func (c *PartXIIController) ApplyMortgageEquity(ctx *gin.Context) {
	var req MortgageEquityRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	tenantID, _ := ctx.Get("tenant_id")
	contributorID, err := uuid.Parse(ctx.Param("contributor_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contributor_id"})
		return
	}

	rsaAccountID, err := uuid.Parse(req.RSAAccountID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rsa_account_id"})
		return
	}

	// Get RSA balance
	db := database.GetDB()
	var rsaAccount models.PensionRSAAccount
	if err := db.Where("id = ?", rsaAccountID).First(&rsaAccount).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "RSA account not found"})
		return
	}

	// Check eligibility (configurable max %)
	check := c.service.CheckMortgageEquityEligibility(tenantID.(uuid.UUID), contributorID, rsaAccount.CurrentValue, req.RequestedEquity)
	if !check.IsCompliant {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":      "Not eligible for requested amount",
			"violations": check.Violations,
		})
		return
	}

	equityPct := (req.RequestedEquity / rsaAccount.CurrentValue) * 100
	application := models.PensionMortgageEquity{
		ID:               uuid.New(),
		TenantID:         tenantID.(uuid.UUID),
		ContributorID:    contributorID,
		RSAAccountID:     rsaAccountID,
		PropertyAddress:  req.PropertyAddress,
		PropertyValue:    req.PropertyValue,
		MortgageAmount:   req.MortgageAmount,
		LenderName:       req.LenderName,
		RSABalance:       rsaAccount.CurrentValue,
		RequestedEquity:  req.RequestedEquity,
		EquityPercentage: equityPct,
		Status:           "PENDING",
	}

	if err := db.Create(&application).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, application)
}

// GetMortgageApplications returns mortgage equity applications
// @Summary Get mortgage equity applications
// @Tags Compliance
// @Param status query string false "Filter by status"
// @Success 200 {array} models.PensionMortgageEquity
// @Router /api/pension/compliance/mortgage-applications [get]
func (c *PartXIIController) GetMortgageApplications(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	if status := ctx.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var applications []models.PensionMortgageEquity
	if err := query.Order("application_date desc").Find(&applications).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch applications"})
		return
	}

	ctx.JSON(http.StatusOK, applications)
}

// ==========================================
// DUE DILIGENCE ENDPOINTS (Section 90.2)
// ==========================================

// DueDiligenceRequest represents a due diligence record
type DueDiligenceRequest struct {
	InstrumentID       string `json:"instrument_id" binding:"required"`
	FundID             string `json:"fund_id" binding:"required"`
	ResearchCompleted  bool   `json:"research_completed"`
	ResearchNotes      string `json:"research_notes"`
	RiskAssessmentDone bool   `json:"risk_assessment_done"`
	RiskLevel          string `json:"risk_level"`
	RiskNotes          string `json:"risk_notes"`
	SECRatingUtilized  bool   `json:"sec_rating_utilized"`
	RatingAgencyName   string `json:"rating_agency_name"`
	RatingAgencySECReg string `json:"rating_agency_sec_reg"`
	RatingGrade        string `json:"rating_grade"`
	ISCMeetingRef      string `json:"isc_meeting_ref"`
}

// RecordDueDiligence records Section 90(2) compliance
// @Summary Record due diligence
// @Tags Compliance
// @Param request body DueDiligenceRequest true "Due Diligence"
// @Success 201 {object} models.PensionDueDiligence
// @Router /api/pension/compliance/due-diligence [post]
func (c *PartXIIController) RecordDueDiligence(ctx *gin.Context) {
	var req DueDiligenceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	tenantID, _ := ctx.Get("tenant_id")
	instrumentID, _ := uuid.Parse(req.InstrumentID)
	fundID, _ := uuid.Parse(req.FundID)

	dd := models.PensionDueDiligence{
		ID:                 uuid.New(),
		TenantID:           tenantID.(uuid.UUID),
		InstrumentID:       instrumentID,
		FundID:             fundID,
		ResearchCompleted:  req.ResearchCompleted,
		ResearchNotes:      req.ResearchNotes,
		RiskAssessmentDone: req.RiskAssessmentDone,
		RiskLevel:          req.RiskLevel,
		RiskNotes:          req.RiskNotes,
		SECRatingUtilized:  req.SECRatingUtilized,
		RatingAgencyName:   req.RatingAgencyName,
		RatingAgencySECReg: req.RatingAgencySECReg,
		RatingGrade:        req.RatingGrade,
		ISCMeetingRef:      req.ISCMeetingRef,
	}

	if err := c.service.RecordDueDiligence(&dd); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dd)
}
