package controllers

import (
	"net/http"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PensionPortfolioController struct {
	service *services.PensionPortfolioService
}

func NewPensionPortfolioController() *PensionPortfolioController {
	return &PensionPortfolioController{
		service: services.NewPensionPortfolioService(),
	}
}

// GetPortfolioSummary GET /pension/portfolio/summary
func (c *PensionPortfolioController) GetPortfolioSummary(ctx *gin.Context) {
	// Get tenant ID from context
	tenantIDStr := ctx.GetString("tenant_id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		// Default to nil UUID if not set
		tenantID = uuid.Nil
	}

	result, err := c.service.GetPortfolioSummary(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetPortfolioHoldings GET /pension/portfolio/holdings/:fundId
func (c *PensionPortfolioController) GetPortfolioHoldings(ctx *gin.Context) {
	fundIDStr := ctx.Param("fundId")
	fundID, err := uuid.Parse(fundIDStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	result, err := c.service.GetPortfolioHoldings(fundID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetPortfolioAllocation GET /pension/portfolio/allocation/:fundId
func (c *PensionPortfolioController) GetPortfolioAllocation(ctx *gin.Context) {
	fundIDStr := ctx.Param("fundId")
	fundID, err := uuid.Parse(fundIDStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	result, err := c.service.GetPortfolioAllocation(fundID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
