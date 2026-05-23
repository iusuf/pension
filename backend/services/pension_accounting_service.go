package services

import (
	"encoding/json"
	"errors"
	"time"

	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// PensionAccountingService handles financial accounting operations
type PensionAccountingService struct {
	db *gorm.DB
}

func NewPensionAccountingService(db *gorm.DB) *PensionAccountingService {
	return &PensionAccountingService{db: db}
}

// ==========================================
// CHART OF ACCOUNTS
// ==========================================

// CreateAccount creates a new GL account
func (s *PensionAccountingService) CreateAccount(account *models.PensionChartOfAccounts) error {
	return s.db.Create(account).Error
}

// GetAccounts returns all GL accounts
func (s *PensionAccountingService) GetAccounts() ([]models.PensionChartOfAccounts, error) {
	var accounts []models.PensionChartOfAccounts
	err := s.db.Order("code ASC").Find(&accounts).Error
	return accounts, err
}

// GetAccountsByType returns accounts of a specific type
func (s *PensionAccountingService) GetAccountsByType(accountType string) ([]models.PensionChartOfAccounts, error) {
	var accounts []models.PensionChartOfAccounts
	err := s.db.Where("account_type = ?", accountType).Order("code ASC").Find(&accounts).Error
	return accounts, err
}

// ==========================================
// JOURNAL ENTRIES
// ==========================================

// JournalLineInput is used when creating a journal entry
type JournalLineInput struct {
	AccountID    uuid.UUID `json:"account_id"`
	DebitAmount  float64   `json:"debit_amount"`
	CreditAmount float64   `json:"credit_amount"`
	Description  string    `json:"description"`
}

// CreateJournalEntry creates a double-entry journal with validation
func (s *PensionAccountingService) CreateJournalEntry(
	fundID uuid.UUID,
	referenceType string,
	referenceID *uuid.UUID,
	description string,
	lines []JournalLineInput,
) (*models.PensionJournalEntry, error) {
	// Validate debits = credits
	var totalDebit, totalCredit float64
	for _, line := range lines {
		totalDebit += line.DebitAmount
		totalCredit += line.CreditAmount
	}

	if totalDebit != totalCredit {
		return nil, errors.New("journal entry is not balanced: total debits must equal total credits")
	}

	now := time.Now()
	entry := &models.PensionJournalEntry{
		FundID:        fundID,
		EntryDate:     now,
		PostingDate:   now,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		Description:   description,
		TotalDebit:    totalDebit,
		TotalCredit:   totalCredit,
		Status:        "posted",
		PostedAt:      &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Start transaction
	tx := s.db.Begin()

	if err := tx.Create(entry).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create journal lines
	for _, lineInput := range lines {
		line := models.PensionJournalLine{
			JournalEntryID: entry.ID,
			AccountID:      lineInput.AccountID,
			DebitAmount:    lineInput.DebitAmount,
			CreditAmount:   lineInput.CreditAmount,
			Description:    lineInput.Description,
			CreatedAt:      now,
		}
		if err := tx.Create(&line).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// Update GL balance
		if err := s.updateGLBalance(tx, fundID, lineInput.AccountID, lineInput.DebitAmount, lineInput.CreditAmount); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	tx.Commit()

	// Reload with lines
	s.db.Preload("Lines").Preload("Lines.Account").First(entry, "id = ?", entry.ID)
	return entry, nil
}

// updateGLBalance updates the GL balance for an account
func (s *PensionAccountingService) updateGLBalance(tx *gorm.DB, fundID, accountID uuid.UUID, debit, credit float64) error {
	var gl models.PensionFundGL
	result := tx.Where("fund_id = ? AND account_id = ?", fundID, accountID).First(&gl)

	now := time.Now()
	if result.Error == gorm.ErrRecordNotFound {
		// Create new GL record
		gl = models.PensionFundGL{
			FundID:     fundID,
			AccountID:  accountID,
			Balance:    debit - credit, // Debits increase, credits decrease (for asset accounts)
			LastPosted: &now,
		}
		return tx.Create(&gl).Error
	}

	// Update existing balance
	gl.Balance += (debit - credit)
	gl.LastPosted = &now
	return tx.Save(&gl).Error
}

// GetJournalEntries returns journal entries for a fund
func (s *PensionAccountingService) GetJournalEntries(fundID uuid.UUID, startDate, endDate time.Time) ([]models.PensionJournalEntry, error) {
	var entries []models.PensionJournalEntry
	err := s.db.
		Preload("Lines").
		Preload("Lines.Account").
		Where("fund_id = ? AND entry_date >= ? AND entry_date <= ?", fundID, startDate, endDate).
		Order("entry_date DESC").
		Find(&entries).Error
	return entries, err
}

// ==========================================
// TRIAL BALANCE
// ==========================================

// GenerateTrialBalance generates a trial balance for a fund at a specific date
func (s *PensionAccountingService) GenerateTrialBalance(fundID uuid.UUID, balanceDate time.Time, userID *uuid.UUID) (*models.PensionTrialBalance, error) {
	var glBalances []models.PensionFundGL
	s.db.Preload("Account").Where("fund_id = ?", fundID).Find(&glBalances)

	var totalDebits, totalCredits float64
	snapshot := make([]map[string]interface{}, 0)

	for _, gl := range glBalances {
		entry := map[string]interface{}{
			"account_code": gl.Account.Code,
			"account_name": gl.Account.Name,
			"account_type": gl.Account.AccountType,
			"balance":      gl.Balance,
		}

		// Asset and Expense accounts have normal debit balance
		// Liability, Equity, Income accounts have normal credit balance
		if gl.Account.AccountType == "Asset" || gl.Account.AccountType == "Expense" {
			if gl.Balance >= 0 {
				entry["debit"] = gl.Balance
				entry["credit"] = 0.0
				totalDebits += gl.Balance
			} else {
				entry["debit"] = 0.0
				entry["credit"] = -gl.Balance
				totalCredits += -gl.Balance
			}
		} else {
			if gl.Balance >= 0 {
				entry["debit"] = 0.0
				entry["credit"] = gl.Balance
				totalCredits += gl.Balance
			} else {
				entry["debit"] = -gl.Balance
				entry["credit"] = 0.0
				totalDebits += -gl.Balance
			}
		}

		snapshot = append(snapshot, entry)
	}

	now := time.Now()
	tb := &models.PensionTrialBalance{
		FundID:       fundID,
		BalanceDate:  balanceDate,
		TotalDebits:  totalDebits,
		TotalCredits: totalCredits,
		IsBalanced:   totalDebits == totalCredits,
		GeneratedBy:  userID,
		GeneratedAt:  now,
		Snapshot:     datatypes.JSON(mustMarshal(snapshot)),
		CreatedAt:    now,
	}

	if err := s.db.Create(tb).Error; err != nil {
		return nil, err
	}

	return tb, nil
}

// GetTrialBalance retrieves a trial balance by ID
func (s *PensionAccountingService) GetTrialBalance(id uuid.UUID) (*models.PensionTrialBalance, error) {
	var tb models.PensionTrialBalance
	err := s.db.Preload("Fund").First(&tb, "id = ?", id).Error
	return &tb, err
}

// ==========================================
// AUTOMATED POSTING HELPERS
// ==========================================

// PostTradeToGL creates journal entries for a trade
func (s *PensionAccountingService) PostTradeToGL(fundID uuid.UUID, tradeType string, assetAccountID, cashAccountID uuid.UUID, amount float64, description string) error {
	lines := []JournalLineInput{}

	if tradeType == "BUY" {
		// Debit Asset, Credit Cash
		lines = append(lines, JournalLineInput{AccountID: assetAccountID, DebitAmount: amount, CreditAmount: 0, Description: "Asset acquisition"})
		lines = append(lines, JournalLineInput{AccountID: cashAccountID, DebitAmount: 0, CreditAmount: amount, Description: "Cash outflow for purchase"})
	} else if tradeType == "SELL" {
		// Debit Cash, Credit Asset
		lines = append(lines, JournalLineInput{AccountID: cashAccountID, DebitAmount: amount, CreditAmount: 0, Description: "Cash inflow from sale"})
		lines = append(lines, JournalLineInput{AccountID: assetAccountID, DebitAmount: 0, CreditAmount: amount, Description: "Asset disposal"})
	}

	_, err := s.CreateJournalEntry(fundID, "Trade", nil, description, lines)
	return err
}

// PostValuationToGL creates journal entries for valuation changes
func (s *PensionAccountingService) PostValuationToGL(fundID uuid.UUID, assetAccountID, unrealizedGainAccountID uuid.UUID, gainOrLoss float64, description string) error {
	lines := []JournalLineInput{}

	if gainOrLoss >= 0 {
		// Gain: Debit Asset, Credit Unrealized Gain
		lines = append(lines, JournalLineInput{AccountID: assetAccountID, DebitAmount: gainOrLoss, CreditAmount: 0, Description: "Unrealized gain"})
		lines = append(lines, JournalLineInput{AccountID: unrealizedGainAccountID, DebitAmount: 0, CreditAmount: gainOrLoss, Description: "Unrealized gain income"})
	} else {
		// Loss: Debit Unrealized Loss, Credit Asset
		loss := -gainOrLoss
		lines = append(lines, JournalLineInput{AccountID: unrealizedGainAccountID, DebitAmount: loss, CreditAmount: 0, Description: "Unrealized loss expense"})
		lines = append(lines, JournalLineInput{AccountID: assetAccountID, DebitAmount: 0, CreditAmount: loss, Description: "Unrealized loss"})
	}

	_, err := s.CreateJournalEntry(fundID, "Valuation", nil, description, lines)
	return err
}

// Helper to marshal JSON
func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
