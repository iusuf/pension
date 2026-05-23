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

// PenComController handles PenCom regulatory submission endpoints
type PenComController struct {
	xmlService  *services.PenComXMLService
	jsonService *services.PenComJSONService
}

// NewPenComController creates a new controller instance
func NewPenComController() *PenComController {
	return &PenComController{
		xmlService:  services.NewPenComXMLService(),
		jsonService: services.NewPenComJSONService(),
	}
}

// GenerateReportRequest represents a report generation request
type GenerateReportRequest struct {
	ReportType   string `json:"report_type" binding:"required"`   // RMAR, MPR
	ReportPeriod string `json:"report_period" binding:"required"` // YYYY-MM
	Format       string `json:"format"`                           // xml (default), json
}

// GenerateReport generates a new regulatory report
// @Summary Generate PenCom Report
// @Tags PenCom
// @Param request body GenerateReportRequest true "Report Request"
// @Success 200 {object} models.PenComSubmission
// @Router /api/pension/pencom/generate [post]
func (c *PenComController) GenerateReport(ctx *gin.Context) {
	var req GenerateReportRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Parse report period
	reportMonth, err := time.Parse("2006-01", req.ReportPeriod)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report_period format (use YYYY-MM)"})
		return
	}

	// Get tenant ID from context (set by auth middleware)
	tenantID, exists := ctx.Get("tenant_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Tenant not identified"})
		return
	}

	// Default to XML format
	format := req.Format
	if format == "" {
		format = "xml"
	}

	var submission *models.PenComSubmission

	// Handle JSON format
	if format == "json" {
		var jsonContent string
		switch req.ReportType {
		case "RMAR":
			jsonContent, _, err = c.jsonService.GenerateRMARJSON(tenantID.(uuid.UUID), reportMonth)
		case "MPR":
			jsonContent, _, err = c.jsonService.GenerateMPRJSON(tenantID.(uuid.UUID), reportMonth)
		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Unknown report type. Use RMAR or MPR"})
			return
		}
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Save JSON submission
		submission, err = c.jsonService.SaveJSONSubmission(tenantID.(uuid.UUID), req.ReportType, req.ReportPeriod, jsonContent)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, submission)
		return
	}

	// Handle XML format (default)
	switch req.ReportType {
	case "RMAR":
		submission, err = c.xmlService.GenerateRMAR(tenantID.(uuid.UUID), reportMonth)
	case "MPR":
		submission, err = c.xmlService.GenerateMPR(tenantID.(uuid.UUID), reportMonth)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Unknown report type. Use RMAR or MPR"})
		return
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, submission)
}

// ListSubmissions returns all submissions for the tenant
// @Summary List PenCom Submissions
// @Tags PenCom
// @Param status query string false "Filter by status"
// @Param report_type query string false "Filter by report type"
// @Success 200 {array} models.PenComSubmission
// @Router /api/pension/pencom/submissions [get]
func (c *PenComController) ListSubmissions(ctx *gin.Context) {
	tenantID, exists := ctx.Get("tenant_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Tenant not identified"})
		return
	}

	db := database.GetDB()
	query := db.Where("tenant_id = ?", tenantID.(uuid.UUID))

	// Apply filters
	if status := ctx.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if reportType := ctx.Query("report_type"); reportType != "" {
		query = query.Where("submission_type = ?", reportType)
	}

	var submissions []models.PenComSubmission
	if err := query.Order("created_at desc").Find(&submissions).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch submissions"})
		return
	}

	// Don't return full XML in list view
	for i := range submissions {
		submissions[i].XMLContent = ""
	}

	ctx.JSON(http.StatusOK, submissions)
}

// GetSubmission returns a single submission with XML content
// @Summary Get PenCom Submission
// @Tags PenCom
// @Param id path string true "Submission ID"
// @Success 200 {object} models.PenComSubmission
// @Router /api/pension/pencom/submissions/{id} [get]
func (c *PenComController) GetSubmission(ctx *gin.Context) {
	id := ctx.Param("id")
	submissionID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission ID"})
		return
	}

	db := database.GetDB()
	var submission models.PenComSubmission
	if err := db.Where("id = ?", submissionID).First(&submission).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Submission not found"})
		return
	}

	ctx.JSON(http.StatusOK, submission)
}

// DownloadXML returns the XML content as a downloadable file
// @Summary Download PenCom XML
// @Tags PenCom
// @Param id path string true "Submission ID"
// @Produce application/xml
// @Success 200 {file} binary
// @Router /api/pension/pencom/submissions/{id}/download [get]
func (c *PenComController) DownloadXML(ctx *gin.Context) {
	id := ctx.Param("id")
	submissionID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission ID"})
		return
	}

	db := database.GetDB()
	var submission models.PenComSubmission
	if err := db.Where("id = ?", submissionID).First(&submission).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Submission not found"})
		return
	}

	filename := submission.SubmissionType + "_" + submission.ReportPeriod + ".xml"

	ctx.Header("Content-Type", "application/xml")
	ctx.Header("Content-Disposition", "attachment; filename="+filename)
	ctx.String(http.StatusOK, submission.XMLContent)
}

// ValidateSubmissionRequest validates a submission
// @Summary Validate PenCom Submission
// @Tags PenCom
// @Param id path string true "Submission ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/pension/pencom/submissions/{id}/validate [post]
func (c *PenComController) ValidateSubmission(ctx *gin.Context) {
	id := ctx.Param("id")
	submissionID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission ID"})
		return
	}

	isValid, errors, err := c.xmlService.ValidateSubmission(submissionID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"is_valid": isValid,
		"errors":   errors,
	})
}

// SubmitRequest represents a submit to PenCom request
type SubmitRequest struct {
	PenComReference string `json:"pencom_reference"` // Optional: reference from manual submission
}

// MarkAsSubmitted marks a submission as sent to PenCom
// @Summary Mark Submission as Sent
// @Tags PenCom
// @Param id path string true "Submission ID"
// @Param request body SubmitRequest true "Submit Request"
// @Success 200 {object} map[string]interface{}
// @Router /api/pension/pencom/submissions/{id}/submit [post]
func (c *PenComController) MarkAsSubmitted(ctx *gin.Context) {
	id := ctx.Param("id")
	submissionID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission ID"})
		return
	}

	var req SubmitRequest
	ctx.ShouldBindJSON(&req)

	// Get user ID from context
	userID, _ := ctx.Get("user_id")
	uid, _ := userID.(uuid.UUID)

	if err := c.xmlService.MarkAsSubmitted(submissionID, uid, req.PenComReference); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Submission marked as sent to PenCom",
		"status":  "SUBMITTED",
	})
}

// GetTemplates returns available XML templates
// @Summary List XML Templates
// @Tags PenCom
// @Success 200 {array} models.PenComXMLTemplate
// @Router /api/pension/pencom/templates [get]
func (c *PenComController) GetTemplates(ctx *gin.Context) {
	db := database.GetDB()

	var templates []models.PenComXMLTemplate
	if err := db.Where("is_active = ?", true).Order("template_code").Find(&templates).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch templates"})
		return
	}

	ctx.JSON(http.StatusOK, templates)
}
