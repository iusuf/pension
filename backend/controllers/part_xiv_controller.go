package controllers

import (
	"net/http"

	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PartXIVController handles Part XIV offences and enforcement endpoints
type PartXIVController struct {
	service *services.PartXIVEnforcementService
}

// NewPartXIVController creates a new controller
func NewPartXIVController() *PartXIVController {
	return &PartXIVController{
		service: services.NewPartXIVEnforcementService(),
	}
}

// ==========================================
// OFFENCES
// ==========================================

// CreateOffenceRequest for recording an offence
type CreateOffenceRequest struct {
	OffenderID            string  `json:"offender_id" binding:"required"`
	OffenderType          string  `json:"offender_type" binding:"required"`
	OffenderName          string  `json:"offender_name"`
	OffenceType           string  `json:"offence_type" binding:"required"`
	OffenceDescription    string  `json:"offence_description"`
	SectionRef            string  `json:"section_ref"`
	MisappropriatedAmount float64 `json:"misappropriated_amount"`
}

// CreateOffence records a new offence
func (c *PartXIVController) CreateOffence(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateOffenceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	offenderID, _ := uuid.Parse(req.OffenderID)

	offence := &models.PensionOffence{
		TenantID:              tenantID.(uuid.UUID),
		OffenderID:            offenderID,
		OffenderType:          req.OffenderType,
		OffenderName:          req.OffenderName,
		OffenceType:           req.OffenceType,
		OffenceDescription:    req.OffenceDescription,
		SectionRef:            req.SectionRef,
		MisappropriatedAmount: req.MisappropriatedAmount,
	}

	if err := c.service.RecordOffence(offence); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, offence)
}

// GetOffences returns all offences
func (c *PartXIVController) GetOffences(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	offences, err := c.service.GetOffences(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, offences)
}

// GetOffence returns a single offence
func (c *PartXIVController) GetOffence(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	offence, err := c.service.GetOffence(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Offence not found"})
		return
	}

	ctx.JSON(http.StatusOK, offence)
}

// ==========================================
// PROSECUTIONS
// ==========================================

// CreateProsecutionRequest for initiating prosecution
type CreateProsecutionRequest struct {
	CaseNumber     string `json:"case_number" binding:"required"`
	CourtName      string `json:"court_name"`
	CourtType      string `json:"court_type"`
	Prosecutor     string `json:"prosecutor"`
	DefenseCounsel string `json:"defense_counsel"`
}

// InitiateProsecution starts legal proceedings
func (c *PartXIVController) InitiateProsecution(ctx *gin.Context) {
	offenceID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Offence ID"})
		return
	}

	var req CreateProsecutionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	prosecution := &models.PensionProsecution{
		OffenceID:      offenceID,
		CaseNumber:     req.CaseNumber,
		CourtName:      req.CourtName,
		CourtType:      req.CourtType,
		Prosecutor:     req.Prosecutor,
		DefenseCounsel: req.DefenseCounsel,
	}

	if err := c.service.InitiateProsecution(prosecution); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, prosecution)
}
