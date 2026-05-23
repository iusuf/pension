package controllers

import (
	"net/http"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ContributorPortalController handles RSA holder self-service requests
type ContributorPortalController struct{}

// NewContributorPortalController creates a new controller instance
func NewContributorPortalController() *ContributorPortalController {
	return &ContributorPortalController{}
}

// GetMyBalanceRequest represents the request for getting contributor balance
type GetMyBalanceRequest struct {
	PencomID string `json:"pencom_id" binding:"required"` // RSA PIN
}

// BalanceResponse represents the response for GetMyBalance
type BalanceResponse struct {
	ContributorID   uuid.UUID           `json:"contributor_id"`
	FullName        string              `json:"full_name"`
	PencomID        string              `json:"pencom_id"`
	TotalBalance    float64             `json:"total_balance"`
	TotalUnits      float64             `json:"total_units"`
	FundAllocations []FundAllocationDTO `json:"fund_allocations"`
	LastUpdated     time.Time           `json:"last_updated"`
}

// FundAllocationDTO represents a single fund allocation
type FundAllocationDTO struct {
	FundID    uuid.UUID `json:"fund_id"`
	FundName  string    `json:"fund_name"`
	FundType  string    `json:"fund_type"`
	Units     float64   `json:"units"`
	UnitPrice float64   `json:"unit_price"`
	Balance   float64   `json:"balance"`
}

// GetMyBalance returns the current RSA balance for a contributor
// @Summary Get RSA balance
// @Tags Contributor Portal
// @Param request body GetMyBalanceRequest true "PenCom ID"
// @Success 200 {object} BalanceResponse
// @Router /api/pension/portal/balance [post]
func (c *ContributorPortalController) GetMyBalance(ctx *gin.Context) {
	var req GetMyBalanceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "PenCom ID is required"})
		return
	}

	db := database.GetDB()

	// Find contributor by PenCom ID (RSA PIN)
	var contributor models.PensionContributor
	if err := db.Where("pencom_id = ?", req.PencomID).First(&contributor).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Contributor not found"})
		return
	}

	// Get all RSA accounts for this contributor
	var rsaAccounts []models.PensionRSAAccount
	if err := db.Where("contributor_id = ?", contributor.ID).Find(&rsaAccounts).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch RSA accounts"})
		return
	}

	// Build response
	var totalBalance float64
	var totalUnits float64
	allocations := make([]FundAllocationDTO, 0, len(rsaAccounts))

	for _, rsa := range rsaAccounts {
		// Get fund details with FundType
		var fund models.PensionFund
		db.Preload("FundType").Where("id = ?", rsa.FundID).First(&fund)

		// Get latest unit price for this fund
		var priceHistory models.PensionFundPriceHistory
		db.Where("fund_id = ?", rsa.FundID).Order("valuation_date desc").First(&priceHistory)

		unitPrice := priceHistory.UnitPrice
		if unitPrice == 0 {
			unitPrice = rsa.UnitPrice // Fallback to stored unit price
		}
		balance := rsa.TotalUnits * unitPrice

		fundTypeCode := ""
		if fund.FundType.Code != "" {
			fundTypeCode = fund.FundType.Code
		}

		allocations = append(allocations, FundAllocationDTO{
			FundID:    rsa.FundID,
			FundName:  fund.Name,
			FundType:  fundTypeCode,
			Units:     rsa.TotalUnits,
			UnitPrice: unitPrice,
			Balance:   balance,
		})

		totalBalance += balance
		totalUnits += rsa.TotalUnits
	}

	response := BalanceResponse{
		ContributorID:   contributor.ID,
		FullName:        contributor.FirstName + " " + contributor.LastName,
		PencomID:        contributor.PencomID,
		TotalBalance:    totalBalance,
		TotalUnits:      totalUnits,
		FundAllocations: allocations,
		LastUpdated:     time.Now(),
	}

	ctx.JSON(http.StatusOK, response)
}

// ContributionHistoryRequest represents the request for contribution history
type ContributionHistoryRequest struct {
	PencomID string `json:"pencom_id" binding:"required"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// ContributionRecordDTO represents a single contribution record
type ContributionRecordDTO struct {
	ID           uuid.UUID `json:"id"`
	ValueDate    time.Time `json:"value_date"`
	Amount       float64   `json:"amount"`
	UnitsCreated float64   `json:"units_created"`
	UnitPrice    float64   `json:"unit_price"`
	FundID       uuid.UUID `json:"fund_id"`
	Status       string    `json:"status"`
}

// ContributionHistoryResponse represents paginated contribution history
type ContributionHistoryResponse struct {
	Contributions []ContributionRecordDTO `json:"contributions"`
	Total         int64                   `json:"total"`
	Page          int                     `json:"page"`
	PageSize      int                     `json:"page_size"`
}

// GetMyContributions returns the contribution history for a contributor
// @Summary Get contribution history
// @Tags Contributor Portal
// @Param request body ContributionHistoryRequest true "Request"
// @Success 200 {object} ContributionHistoryResponse
// @Router /api/pension/portal/contributions [post]
func (c *ContributorPortalController) GetMyContributions(ctx *gin.Context) {
	var req ContributionHistoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "PenCom ID is required"})
		return
	}

	// Default pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	db := database.GetDB()

	// Find contributor by PenCom ID
	var contributor models.PensionContributor
	if err := db.Where("pencom_id = ?", req.PencomID).First(&contributor).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Contributor not found"})
		return
	}

	// Count total contributions
	var total int64
	db.Model(&models.PensionContributionLog{}).Where("contributor_id = ?", contributor.ID).Count(&total)

	// Get paginated contributions
	var contributions []models.PensionContributionLog
	offset := (req.Page - 1) * req.PageSize
	if err := db.Where("contributor_id = ?", contributor.ID).
		Order("value_date desc").
		Offset(offset).
		Limit(req.PageSize).
		Find(&contributions).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch contributions"})
		return
	}

	// Build response
	records := make([]ContributionRecordDTO, 0, len(contributions))
	for _, contrib := range contributions {
		records = append(records, ContributionRecordDTO{
			ID:           contrib.ID,
			ValueDate:    contrib.ValueDate,
			Amount:       contrib.Amount,
			UnitsCreated: contrib.UnitsCreated,
			UnitPrice:    contrib.UnitPrice,
			FundID:       contrib.FundID,
			Status:       contrib.Status,
		})
	}

	response := ContributionHistoryResponse{
		Contributions: records,
		Total:         total,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	ctx.JSON(http.StatusOK, response)
}

// StatementRequest represents the request for generating a statement
type StatementRequest struct {
	PencomID  string `json:"pencom_id" binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
}

// GetMyStatement generates a PDF statement for the contributor
// @Summary Download RSA statement
// @Tags Contributor Portal
// @Param request body StatementRequest true "Request"
// @Success 200 {file} binary "PDF Statement"
// @Router /api/pension/portal/statement [post]
func (c *ContributorPortalController) GetMyStatement(ctx *gin.Context) {
	var req StatementRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format (use YYYY-MM-DD)"})
		return
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format (use YYYY-MM-DD)"})
		return
	}

	db := database.GetDB()

	// Find contributor by PenCom ID
	var contributor models.PensionContributor
	if err := db.Where("pencom_id = ?", req.PencomID).First(&contributor).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Contributor not found"})
		return
	}

	// Get contributions in date range
	var contributions []models.PensionContributionLog
	if err := db.Where("contributor_id = ? AND value_date BETWEEN ? AND ?", contributor.ID, startDate, endDate).
		Order("value_date asc").
		Find(&contributions).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch contributions"})
		return
	}

	// For now, return JSON; PDF generation can be added
	// TODO: Integrate PDF generation library
	ctx.JSON(http.StatusOK, gin.H{
		"contributor": gin.H{
			"name":      contributor.FirstName + " " + contributor.LastName,
			"pencom_id": contributor.PencomID,
		},
		"period": gin.H{
			"start": req.StartDate,
			"end":   req.EndDate,
		},
		"contributions_count": len(contributions),
		"message":             "PDF generation not yet implemented. Use /contributions for detailed history.",
	})
}

// FundSwitchRequest represents a request to switch funds
type FundSwitchRequest struct {
	PencomID    string    `json:"pencom_id" binding:"required"`
	FromFundID  uuid.UUID `json:"from_fund_id" binding:"required"`
	ToFundID    uuid.UUID `json:"to_fund_id" binding:"required"`
	SwitchAll   bool      `json:"switch_all"`
	UnitsToMove float64   `json:"units_to_move"`
	Reason      string    `json:"reason"`
}

// RequestFundSwitch submits a fund switch request
// @Summary Request fund switch
// @Tags Contributor Portal
// @Param request body FundSwitchRequest true "Request"
// @Success 200 {object} map[string]interface{}
// @Router /api/pension/portal/fund-switch [post]
func (c *ContributorPortalController) RequestFundSwitch(ctx *gin.Context) {
	var req FundSwitchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	db := database.GetDB()

	// Find contributor by PenCom ID
	var contributor models.PensionContributor
	if err := db.Where("pencom_id = ?", req.PencomID).First(&contributor).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Contributor not found"})
		return
	}

	// Verify from fund exists and contributor has holdings
	var fromAccount models.PensionRSAAccount
	if err := db.Where("contributor_id = ? AND fund_id = ?", contributor.ID, req.FromFundID).First(&fromAccount).Error; err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Source fund not found in your RSA accounts"})
		return
	}

	// Verify units to move
	unitsToMove := req.UnitsToMove
	if req.SwitchAll {
		unitsToMove = fromAccount.TotalUnits
	}
	if unitsToMove <= 0 || unitsToMove > fromAccount.TotalUnits {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid units to move"})
		return
	}

	// Verify destination fund exists
	var toFund models.PensionFund
	if err := db.Where("id = ?", req.ToFundID).First(&toFund).Error; err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Destination fund not found"})
		return
	}

	// Age-based validation for fund eligibility (Section 9)
	// TODO: Check contributor age against fund type eligibility

	// Create fund switch request (store in DB or trigger workflow)
	// For now, just return success placeholder
	requestID := uuid.New()

	ctx.JSON(http.StatusOK, gin.H{
		"request_id":    requestID,
		"status":        "PENDING",
		"from_fund":     req.FromFundID,
		"to_fund":       req.ToFundID,
		"units_to_move": unitsToMove,
		"message":       "Fund switch request submitted. You will be notified once processed.",
	})
}
