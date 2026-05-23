package controllers

import (
	"net/http"
	"strconv"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PensionComplianceDashboardController struct {
	service *services.PensionComplianceDashboardService
}

func NewPensionComplianceDashboardController() *PensionComplianceDashboardController {
	return &PensionComplianceDashboardController{
		service: services.NewPensionComplianceDashboardService(),
	}
}

// GetComplianceSummary GET /pension/compliance/summary
func (c *PensionComplianceDashboardController) GetComplianceSummary(ctx *gin.Context) {
	tenantIDStr := ctx.GetString("tenant_id")
	tenantID, _ := uuid.Parse(tenantIDStr)

	result, err := c.service.GetComplianceSummary(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetViolations GET /pension/compliance/violations
func (c *PensionComplianceDashboardController) GetViolations(ctx *gin.Context) {
	tenantIDStr := ctx.GetString("tenant_id")
	tenantID, _ := uuid.Parse(tenantIDStr)

	status := ctx.DefaultQuery("status", "all")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	result, err := c.service.GetViolations(tenantID, status, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// UpdateViolationStatus PUT /pension/compliance/violations/:id/status
func (c *PensionComplianceDashboardController) UpdateViolationStatus(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid violation ID"})
		return
	}

	var request struct {
		Status string `json:"status" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	validStatuses := map[string]bool{"OPEN": true, "REBALANCING": true, "RESOLVED": true}
	if !validStatuses[request.Status] {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status. Must be OPEN, REBALANCING, or RESOLVED"})
		return
	}

	if err := c.service.UpdateViolationStatus(id, request.Status); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Status updated", "status": request.Status})
}

// ReportToPencom POST /pension/compliance/violations/:id/report-pencom
func (c *PensionComplianceDashboardController) ReportToPencom(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid violation ID"})
		return
	}

	if err := c.service.ReportToPencom(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Marked as reported to PenCom"})
}

// ResolveViolation POST /pension/compliance/violations/:id/resolve
func (c *PensionComplianceDashboardController) ResolveViolation(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid violation ID"})
		return
	}

	if err := c.service.ResolveViolation(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Violation resolved"})
}
