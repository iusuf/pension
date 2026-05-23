package controllers

import (
	"net/http"

	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PensionBenefitController handles benefit calculation and application endpoints
type PensionBenefitController struct {
	service *services.PensionBenefitService
}

func NewPensionBenefitController(db *gorm.DB) *PensionBenefitController {
	return &PensionBenefitController{
		service: services.NewPensionBenefitService(db),
	}
}

// CalculateDeathBenefit calculates death benefit for a contributor
// POST /pension/benefits/death/calculate
func (c *PensionBenefitController) CalculateDeathBenefit(ctx *gin.Context) {
	var req services.DeathBenefitRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CalculateDeathBenefit(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// CalculateTemporaryAccess calculates 25% temporary access for job loss
// POST /pension/benefits/temporary-access/calculate
func (c *PensionBenefitController) CalculateTemporaryAccess(ctx *gin.Context) {
	var req services.TemporaryAccessRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CalculateTemporaryAccess(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// CalculateVCWithdrawal calculates Voluntary Contribution withdrawal with tax
// POST /pension/benefits/vc/calculate
func (c *PensionBenefitController) CalculateVCWithdrawal(ctx *gin.Context) {
	var req services.VCWithdrawalRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CalculateVCWithdrawal(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// CalculateEnBloc calculates en-bloc (total) withdrawal
// POST /pension/benefits/enbloc/calculate
func (c *PensionBenefitController) CalculateEnBloc(ctx *gin.Context) {
	var req services.EnBlocRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CalculateEnBloc(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
