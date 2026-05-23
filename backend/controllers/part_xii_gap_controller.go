package controllers

import (
	"fmt"
	"net/http"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PartXIIGapController handles Part XII gap closure endpoints
type PartXIIGapController struct {
	service *services.PartXIIGapService
}

// NewPartXIIGapController creates a new controller
func NewPartXIIGapController() *PartXIIGapController {
	return &PartXIIGapController{
		service: services.NewPartXIIGapService(),
	}
}

// ==========================================
// SEC RATING AGENCIES
// ==========================================

// GetRatingAgencies returns all SEC-registered rating agencies
func (c *PartXIIGapController) GetRatingAgencies(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	agencies, err := c.service.GetApprovedRatingAgencies(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, agencies)
}

// ExportRatingAgencies exports agencies to CSV for reporting
func (c *PartXIIGapController) ExportRatingAgencies(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	agencies, err := c.service.GetApprovedRatingAgencies(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generate CSV
	csvContent := "ID,Name,Code,Created At\n"
	for _, a := range agencies {
		csvContent += fmt.Sprintf("%s,%s,%s,%s\n", a.ID, a.AgencyName, a.AgencyCode, a.CreatedAt.Format("2006-01-02"))
	}

	ctx.Header("Content-Disposition", "attachment; filename=rating_agencies.csv")
	ctx.Data(http.StatusOK, "text/csv", []byte(csvContent))
}

// ValidateRatingAgencyRequest validates a rating agency
type ValidateRatingAgencyRequest struct {
	AgencyCode string `json:"agency_code" binding:"required"`
}

// ValidateRatingAgency checks if agency is SEC-registered
func (c *PartXIIGapController) ValidateRatingAgency(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req ValidateRatingAgencyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "agency_code required"})
		return
	}

	valid, message, err := c.service.ValidateRatingAgency(tenantID.(uuid.UUID), req.AgencyCode)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"valid":   valid,
		"message": message,
	})
}

// CreateRatingAgency adds a new SEC-registered agency
func (c *PartXIIGapController) CreateRatingAgency(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var agency models.SECRatingAgency
	if err := ctx.ShouldBindJSON(&agency); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	agency.ID = uuid.New()
	agency.TenantID = tenantID.(uuid.UUID)

	db := database.GetDB()
	// Create Rating Agency
	if err := db.Create(&agency).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Audit Log
	userID, _ := ctx.Get("user_id")
	if uid, ok := userID.(uuid.UUID); ok {
		services.LogActivity(uid, "CREATE_RATING_AGENCY", "compliance", "POST", ctx.ClientIP(), ctx.Request.UserAgent(), 201, "Created agency: "+agency.AgencyName)
	}

	ctx.JSON(http.StatusCreated, agency)
}

// ==========================================
// EXCHANGE LISTINGS
// ==========================================

// GetRegisteredExchanges returns all ISA-registered exchanges
func (c *PartXIIGapController) GetRegisteredExchanges(ctx *gin.Context) {
	db := database.GetDB()

	var exchanges []models.RegisteredExchange
	if err := db.Where("is_active = ?", true).Order("exchange_name").Find(&exchanges).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, exchanges)
}

// ValidateListingRequest validates instrument listing
type ValidateListingRequest struct {
	InstrumentID string `json:"instrument_id" binding:"required"`
	Category     string `json:"category" binding:"required"`
}

// ValidateListing checks if an instrument is properly listed
func (c *PartXIIGapController) ValidateListing(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req ValidateListingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	instrumentID, _ := uuid.Parse(req.InstrumentID)
	valid, message, err := c.service.ValidateListing(tenantID.(uuid.UUID), instrumentID, req.Category)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"valid":            valid,
		"message":          message,
		"requires_listing": contains(c.service.CategoriesRequiringListing(), req.Category),
	})
}

func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

// CreateListing adds a listing record for an instrument
func (c *PartXIIGapController) CreateListing(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	userID, _ := ctx.Get("user_id")

	var listing models.ExchangeListing
	if err := ctx.ShouldBindJSON(&listing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	listing.ID = uuid.New()
	listing.TenantID = tenantID.(uuid.UUID)
	now := time.Now()
	listing.VerifiedAt = &now
	listing.VerifiedBy = func() *uuid.UUID { id := userID.(uuid.UUID); return &id }()
	listing.VerificationSource = "MANUAL"

	db := database.GetDB()
	if err := db.Create(&listing).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Audit Log
	if uid, ok := userID.(uuid.UUID); ok {
		services.LogActivity(uid, "CREATE_LISTING", "compliance", "POST", ctx.ClientIP(), ctx.Request.UserAgent(), 201, "Created listing for instrument: "+listing.InstrumentID.String())
	}

	ctx.JSON(http.StatusCreated, listing)
}

// ==========================================
// RELATED PARTY RELATIONSHIPS
// ==========================================

// CreateRelationshipRequest creates a related party relationship
type CreateRelationshipRequest struct {
	PersonName    string  `json:"person_name" binding:"required"`
	PersonType    string  `json:"person_type" binding:"required"`
	RelatedToName string  `json:"related_to_name" binding:"required"`
	RelatedToType string  `json:"related_to_type" binding:"required"`
	RelationType  string  `json:"relation_type" binding:"required"`
	OwnershipPct  float64 `json:"ownership_pct"`
}

// CreateRelationship creates a related party relationship
func (c *PartXIIGapController) CreateRelationship(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateRelationshipRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	rel := &models.RelatedPartyRelationship{
		TenantID:      tenantID.(uuid.UUID),
		PersonName:    req.PersonName,
		PersonType:    req.PersonType,
		RelatedToName: req.RelatedToName,
		RelatedToType: req.RelatedToType,
		RelationType:  req.RelationType,
		OwnershipPct:  req.OwnershipPct,
	}

	if err := c.service.AddRelatedPartyRelationship(rel); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, rel)
}

// GetRelationships returns related party relationships
func (c *PartXIIGapController) GetRelationships(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	db := database.GetDB()
	var rels []models.RelatedPartyRelationship
	query := db.Where("tenant_id = ? AND is_active = ?", tenantID.(uuid.UUID), true)

	if relType := ctx.Query("type"); relType != "" {
		query = query.Where("relation_type = ?", relType)
	}

	if err := query.Order("person_name").Find(&rels).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, rels)
}

// CheckTransactionRequest validates a transaction
type CheckTransactionRequest struct {
	PFAID            string `json:"pfa_id" binding:"required"`
	CounterpartyName string `json:"counterparty_name" binding:"required"`
	TransactionType  string `json:"transaction_type" binding:"required"` // SALE or PURCHASE
}

// CheckTransaction validates sale/purchase against related parties
func (c *PartXIIGapController) CheckTransaction(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CheckTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	pfaID, _ := uuid.Parse(req.PFAID)
	valid, violations, err := c.service.CheckRelatedPartyTransaction(
		tenantID.(uuid.UUID), pfaID, req.CounterpartyName, req.TransactionType)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"valid":      valid,
		"violations": violations,
	})
}

// ==========================================
// PENCOM CIRCULARS
// ==========================================

// GetCirculars returns active PenCom circulars
func (c *PartXIIGapController) GetCirculars(ctx *gin.Context) {
	category := ctx.Query("category")

	circulars, err := c.service.GetActiveCirculars(category)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, circulars)
}

// GetPendingCirculars returns circulars needing policy updates
func (c *PartXIIGapController) GetPendingCirculars(ctx *gin.Context) {
	circulars, err := c.service.GetPendingCirculars()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, circulars)
}

// CreateCircular creates a new PenCom circular
func (c *PartXIIGapController) CreateCircular(ctx *gin.Context) {
	var circular models.PenComCircular
	if err := ctx.ShouldBindJSON(&circular); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	circular.ID = uuid.New()

	db := database.GetDB()
	if err := db.Create(&circular).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, circular)
}

// ==========================================
// OFFSHORE APPROVALS
// ==========================================

// GetOffshoreLimit returns the current offshore limit for a fund type
func (c *PartXIIGapController) GetOffshoreLimit(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	fundType := ctx.Param("fund_type")

	limit, approval, err := c.service.GetCurrentOffshoreLimit(tenantID.(uuid.UUID), fundType)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{
		"fund_type":     fundType,
		"current_limit": limit,
		"is_override":   approval != nil,
	}

	if approval != nil {
		response["approval"] = approval
	}

	ctx.JSON(http.StatusOK, response)
}

// ==========================================
// SEED DATA
// ==========================================

// SeedData seeds default rating agencies and exchanges
func (c *PartXIIGapController) SeedData(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	if err := c.service.SeedDefaultData(tenantID.(uuid.UUID)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Default data seeded successfully"})
}

// ==========================================
// ELIGIBLE ENTITIES (ISSUERS)
// ==========================================

// GetEligibleEntities returns all pension eligible entities
func (c *PartXIIGapController) GetEligibleEntities(ctx *gin.Context) {
	db := database.GetDB()

	var entities []models.PensionEligibleEntity
	if err := db.Order("name").Find(&entities).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, entities)
}

// CreateEligibleEntity creates a new eligible entity
func (c *PartXIIGapController) CreateEligibleEntity(ctx *gin.Context) {
	var entity models.PensionEligibleEntity
	if err := ctx.ShouldBindJSON(&entity); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	entity.ID = uuid.New()
	// Set defaults if needed
	if entity.Sector == "" {
		entity.Sector = "CORPORATE"
	}

	db := database.GetDB()
	if err := db.Create(&entity).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Audit Log
	userID, _ := ctx.Get("user_id")
	if uid, ok := userID.(uuid.UUID); ok {
		services.LogActivity(uid, "CREATE_ELIGIBLE_ENTITY", "compliance", "POST", ctx.ClientIP(), ctx.Request.UserAgent(), 201, "Created entity: "+entity.Name)
	}

	ctx.JSON(http.StatusCreated, entity)
}
