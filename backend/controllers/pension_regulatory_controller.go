package controllers

import (
	"net/http"

	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PensionRegulatoryController handles regulatory reporting endpoints
type PensionRegulatoryController struct {
	service *services.PensionRegulatoryService
}

func NewPensionRegulatoryController() *PensionRegulatoryController {
	return &PensionRegulatoryController{
		service: services.NewPensionRegulatoryService(database.DB),
	}
}

// ==========================================
// REPORT TYPES
// ==========================================

// GetReportTypes returns all active report types
func (c *PensionRegulatoryController) GetReportTypes(ctx *gin.Context) {
	types, err := c.service.GetReportTypes()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, types)
}

// SeedReportTypes creates standard PenCom report types
func (c *PensionRegulatoryController) SeedReportTypes(ctx *gin.Context) {
	reportTypes := []models.PensionReportType{
		{
			Code:          "RMDS",
			Name:          "Registration Member Data Submission",
			Description:   "Monthly submission of new member registrations to PenCom",
			Regulator:     "PenCom",
			Frequency:     "Monthly",
			DueDayOffset:  7,
			FileFormat:    "Excel",
			SchemaVersion: "2.0",
			IsActive:      true,
		},
		{
			Code:          "MPR",
			Name:          "Monthly Performance Report",
			Description:   "Monthly fund performance and NAV report",
			Regulator:     "PenCom",
			Frequency:     "Monthly",
			DueDayOffset:  15,
			FileFormat:    "Excel",
			SchemaVersion: "3.1",
			IsActive:      true,
		},
		{
			Code:          "QPR",
			Name:          "Quarterly Performance Report",
			Description:   "Quarterly fund performance and asset allocation report",
			Regulator:     "PenCom",
			Frequency:     "Quarterly",
			DueDayOffset:  30,
			FileFormat:    "Excel",
			SchemaVersion: "2.0",
			IsActive:      true,
		},
		{
			Code:          "AAR",
			Name:          "Asset Allocation Report",
			Description:   "Weekly asset allocation compliance report",
			Regulator:     "PenCom",
			Frequency:     "Weekly",
			DueDayOffset:  3,
			FileFormat:    "XML",
			SchemaVersion: "1.5",
			IsActive:      true,
		},
		{
			Code:          "CRR",
			Name:          "Contribution Remittance Report",
			Description:   "Monthly employer contribution remittance tracking",
			Regulator:     "PenCom",
			Frequency:     "Monthly",
			DueDayOffset:  10,
			FileFormat:    "Excel",
			SchemaVersion: "1.0",
			IsActive:      true,
		},
		{
			Code:          "BPR",
			Name:          "Benefit Payment Report",
			Description:   "Monthly benefit payments and withdrawals",
			Regulator:     "PenCom",
			Frequency:     "Monthly",
			DueDayOffset:  10,
			FileFormat:    "Excel",
			SchemaVersion: "1.0",
			IsActive:      true,
		},
	}

	createdCount := 0
	for _, rt := range reportTypes {
		var existing models.PensionReportType
		if err := database.DB.Where("code = ?", rt.Code).First(&existing).Error; err != nil {
			if err := database.DB.Create(&rt).Error; err == nil {
				createdCount++
			}
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":       "Report types seeded",
		"types_created": createdCount,
		"total_types":   len(reportTypes),
	})
}

// ==========================================
// REPORT GENERATION
// ==========================================

// GenerateRMDSReport generates a new RMDS report
func (c *PensionRegulatoryController) GenerateRMDSReport(ctx *gin.Context) {
	var request struct {
		ReportingPeriod string `json:"reporting_period" binding:"required"` // e.g., "2024-12"
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	report, err := c.service.GenerateRMDSReport(request.ReportingPeriod)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, report)
}

// GenerateMPRReport generates a new MPR report
func (c *PensionRegulatoryController) GenerateMPRReport(ctx *gin.Context) {
	var request struct {
		FundID          string `json:"fund_id" binding:"required"`
		ReportingPeriod string `json:"reporting_period" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fundID, err := uuid.Parse(request.FundID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	report, err := c.service.GenerateMPRReport(fundID, request.ReportingPeriod)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, report)
}

// GetReports returns all reports with optional filters
func (c *PensionRegulatoryController) GetReports(ctx *gin.Context) {
	status := ctx.Query("status")
	reportType := ctx.Query("type")

	reports, err := c.service.GetReports(status, reportType)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, reports)
}

// ==========================================
// REPORT ACTIONS
// ==========================================

// ValidateReport runs validation on a report
func (c *PensionRegulatoryController) ValidateReport(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	errors, err := c.service.ValidateReport(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"valid":  len(errors) == 0,
		"errors": errors,
	})
}

// SubmitReport submits a validated report to regulator
func (c *PensionRegulatoryController) SubmitReport(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	// Get user ID from context
	userID := uuid.New() // Would normally get from auth context

	if err := c.service.SubmitReport(id, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Report submitted successfully"})
}

// ExportReportExcel exports a report to Excel
func (c *PensionRegulatoryController) ExportReportExcel(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	data, err := c.service.ExportReportToExcel(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	ctx.Header("Content-Disposition", "attachment; filename=report.xlsx")
	ctx.Data(http.StatusOK, "application/octet-stream", data)
}

// ExportReportXML exports a report to XML
func (c *PensionRegulatoryController) ExportReportXML(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	data, err := c.service.ExportReportToXML(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Header("Content-Type", "application/xml")
	ctx.Header("Content-Disposition", "attachment; filename=report.xml")
	ctx.Data(http.StatusOK, "application/xml", data)
}
