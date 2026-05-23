package controllers

import (
	"net/http"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PartXVController handles Part XV miscellaneous endpoints
type PartXVController struct {
	service *services.PartXVService
}

// NewPartXVController creates a new controller
func NewPartXVController() *PartXVController {
	db := database.GetDB()
	lookupService := services.NewLookupService(db)
	return &PartXVController{
		service: services.NewPartXVService(lookupService),
	}
}

// ==========================================
// DISPUTES
// ==========================================

// CreateDisputeRequest for filing a dispute
type CreateDisputeRequest struct {
	ComplainantID   string `json:"complainant_id" binding:"required"`
	ComplainantType string `json:"complainant_type" binding:"required"`
	RespondentID    string `json:"respondent_id" binding:"required"`
	RespondentType  string `json:"respondent_type" binding:"required"`
	Category        string `json:"category" binding:"required"`
	Subject         string `json:"subject" binding:"required"`
	Description     string `json:"description" binding:"required"`
}

// FileDispute files a new dispute
func (c *PartXVController) FileDispute(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateDisputeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	complainantID, _ := uuid.Parse(req.ComplainantID)
	respondentID, _ := uuid.Parse(req.RespondentID)

	dispute := &models.PensionDispute{
		TenantID:        tenantID.(uuid.UUID),
		ComplainantID:   complainantID,
		ComplainantType: req.ComplainantType,
		RespondentID:    respondentID,
		RespondentType:  req.RespondentType,
		Category:        req.Category,
		Subject:         req.Subject,
		Description:     req.Description,
	}

	if err := c.service.FileDispute(dispute); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dispute)
}

// GetDisputes returns disputes
func (c *PartXVController) GetDisputes(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	disputes, err := c.service.GetDisputes(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, disputes)
}

// ReviewDisputeRequest for reviewing a dispute
type ReviewDisputeRequest struct {
	Decision       string `json:"decision" binding:"required"`
	ResolutionType string `json:"resolution_type" binding:"required"`
}

// ReviewDispute resolves a dispute
func (c *PartXVController) ReviewDispute(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	disputeID, _ := uuid.Parse(ctx.Param("id"))

	var req ReviewDisputeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := c.service.ReviewDispute(disputeID, userID.(uuid.UUID), req.Decision, req.ResolutionType); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Dispute reviewed and resolved"})
}

// EscalateToArbitrationRequest for escalation
type EscalateToArbitrationRequest struct {
	ArbitrationBody string `json:"arbitration_body"`
	ArbitratorName  string `json:"arbitrator_name"`
	Venue           string `json:"venue"`
}

// EscalateToArbitration escalates a dispute
func (c *PartXVController) EscalateToArbitration(ctx *gin.Context) {
	disputeID, _ := uuid.Parse(ctx.Param("id"))

	var req EscalateToArbitrationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	arbitration := &models.ArbitrationCase{
		DisputeID:       disputeID,
		ArbitrationBody: req.ArbitrationBody,
		ArbitratorName:  req.ArbitratorName,
		Venue:           req.Venue,
	}

	if err := c.service.EscalateToArbitration(arbitration); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, arbitration)
}

// ==========================================
// CONFIDENTIALITY
// ==========================================

// CreateViolationRequest for recording violation
type CreateViolationRequest struct {
	ViolatorID          string `json:"violator_id" binding:"required"`
	ViolatorType        string `json:"violator_type" binding:"required"`
	InfoDisclosed       string `json:"info_disclosed" binding:"required"`
	Recipient           string `json:"recipient" binding:"required"`
	WasLegalRequirement bool   `json:"was_legal_requirement"`
}

// ReportViolation records a confidentiality violation
func (c *PartXVController) ReportViolation(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateViolationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	violatorID, _ := uuid.Parse(req.ViolatorID)

	violation := &models.ConfidentialityViolation{
		TenantID:            tenantID.(uuid.UUID),
		ViolatorID:          violatorID,
		ViolatorType:        req.ViolatorType,
		InfoDisclosed:       req.InfoDisclosed,
		Recipient:           req.Recipient,
		WasLegalRequirement: req.WasLegalRequirement,
	}

	if err := c.service.ReportConfidentialityViolation(violation); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, violation)
}

// ==========================================
// LEGAL SUITS (Sections 108-111)
// ==========================================

// CreateNoticeRequest for pre-action notice
type CreateNoticeRequest struct {
	PlaintiffName    string `json:"plaintiff_name" binding:"required"`
	PlaintiffAddress string `json:"plaintiff_address" binding:"required"`
	AgentName        string `json:"agent_name"`
	CauseOfAction    string `json:"cause_of_action" binding:"required"`
	ClaimDetails     string `json:"claim_details" binding:"required"`
	ReliefSought     string `json:"relief_sought" binding:"required"`
}

// FileNotice files a pre-action notice
func (c *PartXVController) FileNotice(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateNoticeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	notice := &models.PreActionNotice{
		TenantID:         tenantID.(uuid.UUID),
		PlaintiffName:    req.PlaintiffName,
		PlaintiffAddress: req.PlaintiffAddress,
		AgentName:        req.AgentName,
		CauseOfAction:    req.CauseOfAction,
		ClaimDetails:     req.ClaimDetails,
		ReliefSought:     req.ReliefSought,
	}

	if err := c.service.FilePreActionNotice(notice); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, notice)
}

// CreateSuitRequest for registering a suit
type CreateSuitRequest struct {
	PreActionNoticeID string    `json:"pre_action_notice_id" binding:"required"`
	CaseNumber        string    `json:"case_number" binding:"required"`
	CourtName         string    `json:"court_name" binding:"required"`
	CauseDate         time.Time `json:"cause_date" binding:"required"`
}

// RegisterSuit registers a suit against the Commission
func (c *PartXVController) RegisterSuit(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var req CreateSuitRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	noticeID, _ := uuid.Parse(req.PreActionNoticeID)

	suit := &models.CommissionLegalCase{
		TenantID:          tenantID.(uuid.UUID),
		PreActionNoticeID: noticeID,
		CaseNumber:        req.CaseNumber,
		CourtName:         req.CourtName,
		CauseDate:         req.CauseDate,
	}

	if err := c.service.RegisterLegalSuit(suit); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Helper to check validation status and return appropriate code
	if suit.IsBarredByStatute || suit.IsPrematureFiling {
		ctx.JSON(http.StatusConflict, suit) // 409 Conflict if statute barred
	} else {
		ctx.JSON(http.StatusCreated, suit)
	}
}
