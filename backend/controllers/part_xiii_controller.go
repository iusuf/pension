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

// PartXIIIController handles Part XIII supervision and examination endpoints
type PartXIIIController struct {
	service *services.PartXIIISupervisionService
}

// NewPartXIIIController creates a new controller
func NewPartXIIIController() *PartXIIIController {
	db := database.GetDB()
	lookupService := services.NewLookupService(db)
	return &PartXIIIController{
		service: services.NewPartXIIISupervisionService(lookupService),
	}
}

// ==========================================
// EXAMINATIONS
// ==========================================

// CreateExaminationRequest for scheduling an examination
type CreateExaminationRequest struct {
	EntityID           string `json:"entity_id" binding:"required"`
	EntityType         string `json:"entity_type" binding:"required"`
	ExaminationType    string `json:"examination_type" binding:"required"`
	Scope              string `json:"scope"`
	Year               int    `json:"year" binding:"required"`
	ScheduledStartDate string `json:"scheduled_start_date" binding:"required"`
	ScheduledEndDate   string `json:"scheduled_end_date" binding:"required"`
	AuthorizationRef   string `json:"authorization_ref"`
}

// CreateExamination schedules a new examination
func (c *PartXIIIController) CreateExamination(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	userID, _ := ctx.Get("user_id")

	var req CreateExaminationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	entityID, _ := uuid.Parse(req.EntityID)
	startDate, _ := time.Parse("2006-01-02", req.ScheduledStartDate)
	endDate, _ := time.Parse("2006-01-02", req.ScheduledEndDate)

	exam := &models.PensionExamination{
		TenantID:           tenantID.(uuid.UUID),
		EntityID:           entityID,
		EntityType:         req.EntityType,
		ExaminationType:    req.ExaminationType,
		Scope:              req.Scope,
		Year:               req.Year,
		ScheduledStartDate: startDate,
		ScheduledEndDate:   endDate,
		AuthorizedBy:       userID.(uuid.UUID),
		AuthorizationRef:   req.AuthorizationRef,
		AuthorizationDate:  time.Now(),
	}

	if err := c.service.ScheduleExamination(exam); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, exam)
}

// GetExaminations returns examinations
func (c *PartXIIIController) GetExaminations(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	if status := ctx.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if year := ctx.Query("year"); year != "" {
		query = query.Where("year = ?", year)
	}
	if entityID := ctx.Query("entity_id"); entityID != "" {
		query = query.Where("entity_id = ?", entityID)
	}

	var exams []models.PensionExamination
	if err := query.Preload("Assignments").Preload("Findings").
		Order("scheduled_start_date DESC").Find(&exams).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, exams)
}

// GetExamination returns a single examination
func (c *PartXIIIController) GetExamination(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	db := database.GetDB()
	var exam models.PensionExamination
	if err := db.Preload("Assignments.Examiner").Preload("Findings.Responses").
		Where("id = ?", id).First(&exam).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Examination not found"})
		return
	}

	ctx.JSON(http.StatusOK, exam)
}

// StartExamination marks an examination as in progress
func (c *PartXIIIController) StartExamination(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	if err := c.service.StartExamination(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Examination started"})
}

// CompleteExaminationRequest for completing an examination
type CompleteExaminationRequest struct {
	ReportPath string `json:"report_path" binding:"required"`
}

// CompleteExamination marks an examination as completed
func (c *PartXIIIController) CompleteExamination(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	var req CompleteExaminationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "report_path required"})
		return
	}

	if err := c.service.CompleteExamination(id, req.ReportPath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Examination completed, 30-day response deadline set"})
}

// GetExaminationsDue returns entities needing annual examination
func (c *PartXIIIController) GetExaminationsDue(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	results, err := c.service.GetExaminationsDue(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}

// ==========================================
// EXAMINERS
// ==========================================

// CreateExaminer creates a new examiner
func (c *PartXIIIController) CreateExaminer(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	var examiner models.PensionExaminer
	if err := ctx.ShouldBindJSON(&examiner); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	examiner.TenantID = tenantID.(uuid.UUID)

	if err := c.service.AppointExaminer(&examiner); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, examiner)
}

// GetExaminers returns all active examiners
func (c *PartXIIIController) GetExaminers(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	examiners, err := c.service.GetActiveExaminers(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, examiners)
}

// AssignExaminerRequest for assigning examiner to examination
type AssignExaminerRequest struct {
	ExaminerID    string `json:"examiner_id" binding:"required"`
	Role          string `json:"role" binding:"required"`
	AssignedAreas string `json:"assigned_areas"`
}

// AssignExaminer assigns an examiner to an examination
func (c *PartXIIIController) AssignExaminer(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	examID, _ := uuid.Parse(ctx.Param("id"))

	var req AssignExaminerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	examinerID, _ := uuid.Parse(req.ExaminerID)

	assignment := &models.ExaminationAssignment{
		ExaminationID: examID,
		ExaminerID:    examinerID,
		Role:          req.Role,
		AssignedBy:    userID.(uuid.UUID),
		AssignedAreas: req.AssignedAreas,
	}

	if err := c.service.AssignExaminer(assignment); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, assignment)
}

// ==========================================
// FINDINGS
// ==========================================

// CreateFinding records a finding
func (c *PartXIIIController) CreateFinding(ctx *gin.Context) {
	var finding models.ExaminationFinding
	if err := ctx.ShouldBindJSON(&finding); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := c.service.RecordFinding(&finding); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, finding)
}

// GetFindings returns findings for an examination
func (c *PartXIIIController) GetFindings(ctx *gin.Context) {
	examID, _ := uuid.Parse(ctx.Query("examination_id"))

	findings, err := c.service.GetPendingFindings(examID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, findings)
}

// GetOverdueFindings returns findings past their deadline
func (c *PartXIIIController) GetOverdueFindings(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	findings, err := c.service.GetOverdueFindings(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, findings)
}

// SubmitResponseRequest for submitting a response
type SubmitResponseRequest struct {
	ResponseText           string `json:"response_text" binding:"required"`
	ActionPlan             string `json:"action_plan"`
	ProposedCompletionDate string `json:"proposed_completion_date"`
	BoardMeetingRef        string `json:"board_meeting_ref"`
	BoardMeetingDate       string `json:"board_meeting_date"`
	BoardResolution        string `json:"board_resolution"`
}

// SubmitResponse submits a response to a finding
func (c *PartXIIIController) SubmitResponse(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	findingID, _ := uuid.Parse(ctx.Param("id"))

	var req SubmitResponseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Get finding to get examination ID
	db := database.GetDB()
	var finding models.ExaminationFinding
	if err := db.Where("id = ?", findingID).First(&finding).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Finding not found"})
		return
	}

	response := &models.ExaminationResponse{
		FindingID:       findingID,
		ExaminationID:   finding.ExaminationID,
		ResponseText:    req.ResponseText,
		ActionPlan:      req.ActionPlan,
		BoardMeetingRef: req.BoardMeetingRef,
		BoardResolution: req.BoardResolution,
		SubmittedBy:     userID.(uuid.UUID),
	}

	if req.ProposedCompletionDate != "" {
		if t, err := time.Parse("2006-01-02", req.ProposedCompletionDate); err == nil {
			response.ProposedCompletionDate = &t
		}
	}

	if req.BoardMeetingDate != "" {
		if t, err := time.Parse("2006-01-02", req.BoardMeetingDate); err == nil {
			response.BoardMeetingDate = &t
		}
	}

	if err := c.service.SubmitResponse(response); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, response)
}

// ==========================================
// INTERVENTIONS
// ==========================================

// CreateIntervention creates an intervention order
func (c *PartXIIIController) CreateIntervention(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")
	userID, _ := ctx.Get("user_id")

	var intervention models.PenComIntervention
	if err := ctx.ShouldBindJSON(&intervention); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Validate trigger
	valid, msg := c.service.ValidateInterventionTrigger(intervention.TriggerType)
	if !valid {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	intervention.TenantID = tenantID.(uuid.UUID)
	intervention.IssuedBy = userID.(uuid.UUID)

	if err := c.service.InitiateIntervention(&intervention); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, intervention)
}

// GetInterventions returns interventions
func (c *PartXIIIController) GetInterventions(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	if status := ctx.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if entityID := ctx.Query("entity_id"); entityID != "" {
		query = query.Where("entity_id = ?", entityID)
	}

	var interventions []models.PenComIntervention
	if err := query.Order("order_date DESC").Find(&interventions).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, interventions)
}

// ImplementIntervention marks an intervention as implemented
func (c *PartXIIIController) ImplementIntervention(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	if err := c.service.ImplementIntervention(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Intervention implemented"})
}

// LiftInterventionRequest for lifting an intervention
type LiftInterventionRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// LiftIntervention lifts an intervention
func (c *PartXIIIController) LiftIntervention(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	var req LiftInterventionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "reason required"})
		return
	}

	if err := c.service.LiftIntervention(id, req.Reason); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Intervention lifted"})
}

// ==========================================
// EXAMINER DASHBOARD
// ==========================================

// GetExaminerDashboard returns stats for the examiner dashboard
func (c *PartXIIIController) GetExaminerDashboard(ctx *gin.Context) {
	tenantID, _ := ctx.Get("tenant_id")

	stats, err := c.service.GetExaminerDashboardStats(tenantID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, stats)
}

// ==========================================
// ENFORCEMENT
// ==========================================

// TriggerEnforcement enforces an intervention order
func (c *PartXIIIController) TriggerEnforcement(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	if err := c.service.EnforceIntervention(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Intervention enforced"})
}
