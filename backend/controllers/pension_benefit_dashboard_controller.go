package controllers

import (
	"net/http"
	"strconv"
	"pensionapp/backend/middleware"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PensionBenefitDashboardController struct {
	service *services.PensionBenefitDashboardService
}

func NewPensionBenefitDashboardController() *PensionBenefitDashboardController {
	return &PensionBenefitDashboardController{
		service: services.NewPensionBenefitDashboardService(),
	}
}

// GetBenefitSummary GET /pension/benefits-dashboard/summary
func (c *PensionBenefitDashboardController) GetBenefitSummary(ctx *gin.Context) {
	tenantID, _ := middleware.GetTenantID(ctx)
	result, err := c.service.GetBenefitSummary(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetApplications GET /pension/benefits-dashboard/applications
func (c *PensionBenefitDashboardController) GetApplications(ctx *gin.Context) {
	status := ctx.DefaultQuery("status", "all")
	appType := ctx.DefaultQuery("type", "all")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	result, err := c.service.GetApplications(status, appType, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetApplication GET /pension/benefits-dashboard/applications/:id
func (c *PensionBenefitDashboardController) GetApplication(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid application ID"})
		return
	}

	app, err := c.service.GetApplicationByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Application not found"})
		return
	}

	ctx.JSON(http.StatusOK, app)
}

// ApproveApplication POST /pension/benefits-dashboard/applications/:id/approve
func (c *PensionBenefitDashboardController) ApproveApplication(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid application ID"})
		return
	}

	if err := c.service.ApproveApplication(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Application approved", "status": "APPROVED"})
}

// RejectApplication POST /pension/benefits-dashboard/applications/:id/reject
func (c *PensionBenefitDashboardController) RejectApplication(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid application ID"})
		return
	}

	if err := c.service.RejectApplication(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Application rejected", "status": "REJECTED"})
}

// MarkAsPaid POST /pension/benefits-dashboard/applications/:id/mark-paid
func (c *PensionBenefitDashboardController) MarkAsPaid(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid application ID"})
		return
	}

	if err := c.service.MarkAsPaid(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Payout completed", "status": "PAID"})
}
