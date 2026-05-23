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

// PensionAccountingController handles financial accounting endpoints
type PensionAccountingController struct {
	service *services.PensionAccountingService
}

func NewPensionAccountingController() *PensionAccountingController {
	return &PensionAccountingController{
		service: services.NewPensionAccountingService(database.DB),
	}
}

// ==========================================
// CHART OF ACCOUNTS
// ==========================================

// CreateAccount creates a new GL account
func (c *PensionAccountingController) CreateAccount(ctx *gin.Context) {
	var account models.PensionChartOfAccounts
	if err := ctx.ShouldBindJSON(&account); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.CreateAccount(&account); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, account)
}

// GetAccounts returns all GL accounts
func (c *PensionAccountingController) GetAccounts(ctx *gin.Context) {
	accountType := ctx.Query("type")

	var accounts []models.PensionChartOfAccounts
	var err error

	if accountType != "" {
		accounts, err = c.service.GetAccountsByType(accountType)
	} else {
		accounts, err = c.service.GetAccounts()
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, accounts)
}

// ==========================================
// JOURNAL ENTRIES
// ==========================================

// CreateJournalEntry creates a new journal entry
func (c *PensionAccountingController) CreateJournalEntry(ctx *gin.Context) {
	var request struct {
		FundID        uuid.UUID                   `json:"fund_id" binding:"required"`
		ReferenceType string                      `json:"reference_type"`
		ReferenceID   *uuid.UUID                  `json:"reference_id"`
		Description   string                      `json:"description"`
		Lines         []services.JournalLineInput `json:"lines" binding:"required,min=2"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entry, err := c.service.CreateJournalEntry(
		request.FundID,
		request.ReferenceType,
		request.ReferenceID,
		request.Description,
		request.Lines,
	)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, entry)
}

// GetJournalEntries returns journal entries for a fund
func (c *PensionAccountingController) GetJournalEntries(ctx *gin.Context) {
	fundID, err := uuid.Parse(ctx.Param("fundId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")

	var start, end time.Time
	if startDate != "" {
		start, _ = time.Parse("2006-01-02", startDate)
	} else {
		start = time.Now().AddDate(0, -1, 0) // Default: last month
	}

	if endDate != "" {
		end, _ = time.Parse("2006-01-02", endDate)
	} else {
		end = time.Now()
	}

	entries, err := c.service.GetJournalEntries(fundID, start, end)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, entries)
}

// ==========================================
// TRIAL BALANCE
// ==========================================

// GenerateTrialBalance generates a trial balance for a fund
func (c *PensionAccountingController) GenerateTrialBalance(ctx *gin.Context) {
	fundID, err := uuid.Parse(ctx.Param("fundId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fund ID"})
		return
	}

	balanceDate := ctx.Query("balance_date")
	var date time.Time
	if balanceDate != "" {
		date, _ = time.Parse("2006-01-02", balanceDate)
	} else {
		date = time.Now()
	}

	// Get user ID from context if available
	var userID *uuid.UUID
	if uid, exists := ctx.Get("user_id"); exists {
		if id, ok := uid.(uuid.UUID); ok {
			userID = &id
		}
	}

	tb, err := c.service.GenerateTrialBalance(fundID, date, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, tb)
}

// GetTrialBalance retrieves a trial balance by ID
func (c *PensionAccountingController) GetTrialBalance(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid trial balance ID"})
		return
	}

	tb, err := c.service.GetTrialBalance(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Trial balance not found"})
		return
	}

	ctx.JSON(http.StatusOK, tb)
}

// ==========================================
// SEED DATA
// ==========================================

// SeedChartOfAccounts creates standard chart of accounts for pension funds
func (c *PensionAccountingController) SeedChartOfAccounts(ctx *gin.Context) {
	accounts := []models.PensionChartOfAccounts{
		// Assets
		{Code: "1000", Name: "Cash and Bank", AccountType: "Asset", Level: 1, IsActive: true},
		{Code: "1100", Name: "Custodian Bank Account", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1200", Name: "Money Market Instruments", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1300", Name: "Government Bonds", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1400", Name: "Corporate Bonds", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1500", Name: "Quoted Equities", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1600", Name: "Real Estate Properties", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1700", Name: "Private Equity", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1800", Name: "Infrastructure Investments", AccountType: "Asset", Level: 2, IsActive: true},
		{Code: "1900", Name: "Accrued Interest Receivable", AccountType: "Asset", Level: 2, IsActive: true},

		// Liabilities
		{Code: "2000", Name: "Liabilities", AccountType: "Liability", Level: 1, IsActive: true},
		{Code: "2100", Name: "Contributions Payable to Custodian", AccountType: "Liability", Level: 2, IsActive: true},
		{Code: "2200", Name: "Fees Payable", AccountType: "Liability", Level: 2, IsActive: true},
		{Code: "2300", Name: "Benefits Payable", AccountType: "Liability", Level: 2, IsActive: true},

		// Equity
		{Code: "3000", Name: "Fund Net Assets", AccountType: "Equity", Level: 1, IsActive: true},
		{Code: "3100", Name: "Contributions Received", AccountType: "Equity", Level: 2, IsActive: true},
		{Code: "3200", Name: "Benefits Paid", AccountType: "Equity", Level: 2, IsActive: true},
		{Code: "3300", Name: "Net Investment Income", AccountType: "Equity", Level: 2, IsActive: true},

		// Income
		{Code: "4000", Name: "Investment Income", AccountType: "Income", Level: 1, IsActive: true},
		{Code: "4100", Name: "Interest Income - Bonds", AccountType: "Income", Level: 2, IsActive: true},
		{Code: "4200", Name: "Interest Income - Money Market", AccountType: "Income", Level: 2, IsActive: true},
		{Code: "4300", Name: "Dividend Income", AccountType: "Income", Level: 2, IsActive: true},
		{Code: "4400", Name: "Rental Income", AccountType: "Income", Level: 2, IsActive: true},
		{Code: "4500", Name: "Realized Capital Gains", AccountType: "Income", Level: 2, IsActive: true},
		{Code: "4600", Name: "Unrealized Capital Gains", AccountType: "Income", Level: 2, IsActive: true},

		// Expenses
		{Code: "5000", Name: "Fund Expenses", AccountType: "Expense", Level: 1, IsActive: true},
		{Code: "5100", Name: "PFA Administrative Fees", AccountType: "Expense", Level: 2, IsActive: true},
		{Code: "5200", Name: "Custodian Fees", AccountType: "Expense", Level: 2, IsActive: true},
		{Code: "5300", Name: "Transaction Costs", AccountType: "Expense", Level: 2, IsActive: true},
		{Code: "5400", Name: "Realized Capital Losses", AccountType: "Expense", Level: 2, IsActive: true},
		{Code: "5500", Name: "Unrealized Capital Losses", AccountType: "Expense", Level: 2, IsActive: true},
	}

	createdCount := 0
	for _, acc := range accounts {
		var existing models.PensionChartOfAccounts
		if err := database.DB.Where("code = ?", acc.Code).First(&existing).Error; err != nil {
			if err := database.DB.Create(&acc).Error; err == nil {
				createdCount++
			}
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":          "Chart of accounts seeded",
		"accounts_created": createdCount,
		"total_accounts":   len(accounts),
	})
}
