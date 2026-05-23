package controllers

import (
	"net/http"
	"strconv"
	"pensionapp/backend/middleware"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PensionValuationDashboardController struct {
	service *services.PensionValuationDashboardService
}

func NewPensionValuationDashboardController() *PensionValuationDashboardController {
	return &PensionValuationDashboardController{
		service: services.NewPensionValuationDashboardService(),
	}
}

// GetValuationSummary GET /pension/valuation/summary
func (c *PensionValuationDashboardController) GetValuationSummary(ctx *gin.Context) {
	tenantID, _ := middleware.GetTenantID(ctx)
	result, err := c.service.GetValuationSummary(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetValuationHistory GET /pension/valuation/history
func (c *PensionValuationDashboardController) GetValuationHistory(ctx *gin.Context) {
	fundIDStr := ctx.Query("fund_id")
	var fundID uuid.UUID
	if fundIDStr != "" {
		var err error
		fundID, err = uuid.Parse(fundIDStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
			return
		}
	}

	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "30"))
	if days < 1 || days > 365 {
		days = 30
	}

	result, err := c.service.GetValuationHistory(fundID, days)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetMarketPrices GET /pension/valuation/prices
func (c *PensionValuationDashboardController) GetMarketPrices(ctx *gin.Context) {
	result, err := c.service.GetMarketPrices()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
