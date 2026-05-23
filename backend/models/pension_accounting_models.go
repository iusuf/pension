package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ==========================================
// PHASE 35: FINANCIAL ACCOUNTING MODELS
// ==========================================

// PensionChartOfAccounts represents GL account structure
type PensionChartOfAccounts struct {
	ID          uuid.UUID               `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string                  `gorm:"uniqueIndex;size:20" json:"code"`
	Name        string                  `gorm:"size:200;not null" json:"name"`
	AccountType string                  `gorm:"size:50;not null" json:"account_type"` // Asset, Liability, Equity, Income, Expense
	ParentID    *uuid.UUID              `gorm:"type:uuid" json:"parent_id"`
	Parent      *PensionChartOfAccounts `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Level       int                     `json:"level"`
	IsActive    bool                    `gorm:"default:true" json:"is_active"`
	Description string                  `gorm:"type:text" json:"description"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

// PensionFundGL represents the General Ledger for a specific pension fund
type PensionFundGL struct {
	ID         uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID     uuid.UUID              `gorm:"type:uuid;not null" json:"fund_id"`
	Fund       PensionFund            `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	AccountID  uuid.UUID              `gorm:"type:uuid;not null" json:"account_id"`
	Account    PensionChartOfAccounts `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	Balance    float64                `gorm:"type:numeric(20,4);default:0" json:"balance"`
	LastPosted *time.Time             `json:"last_posted"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

// PensionJournalEntry represents a double-entry accounting transaction
type PensionJournalEntry struct {
	ID             uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID         uuid.UUID            `gorm:"type:uuid;not null" json:"fund_id"`
	Fund           PensionFund          `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	EntryDate      time.Time            `gorm:"not null" json:"entry_date"`
	PostingDate    time.Time            `gorm:"not null" json:"posting_date"`
	ReferenceType  string               `gorm:"size:50" json:"reference_type"` // Trade, Valuation, Fee, Contribution, Withdrawal
	ReferenceID    *uuid.UUID           `gorm:"type:uuid" json:"reference_id"` // ID of the originating transaction
	Description    string               `gorm:"type:text" json:"description"`
	TotalDebit     float64              `gorm:"type:numeric(20,4)" json:"total_debit"`
	TotalCredit    float64              `gorm:"type:numeric(20,4)" json:"total_credit"`
	Status         string               `gorm:"size:20;default:'pending'" json:"status"` // pending, posted, reversed
	PostedBy       *uuid.UUID           `gorm:"type:uuid" json:"posted_by"`
	PostedAt       *time.Time           `json:"posted_at"`
	ReversedBy     *uuid.UUID           `gorm:"type:uuid" json:"reversed_by"`
	ReversedAt     *time.Time           `json:"reversed_at"`
	ReversalReason string               `gorm:"type:text" json:"reversal_reason"`
	Lines          []PensionJournalLine `gorm:"foreignKey:JournalEntryID" json:"lines"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

// PensionJournalLine represents a single debit or credit line in a journal entry
type PensionJournalLine struct {
	ID             uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	JournalEntryID uuid.UUID              `gorm:"type:uuid;not null" json:"journal_entry_id"`
	AccountID      uuid.UUID              `gorm:"type:uuid;not null" json:"account_id"`
	Account        PensionChartOfAccounts `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	DebitAmount    float64                `gorm:"type:numeric(20,4);default:0" json:"debit_amount"`
	CreditAmount   float64                `gorm:"type:numeric(20,4);default:0" json:"credit_amount"`
	Description    string                 `gorm:"size:500" json:"description"`
	Metadata       datatypes.JSON         `gorm:"type:jsonb" json:"metadata"` // Additional transaction details
	CreatedAt      time.Time              `json:"created_at"`
}

// PensionTrialBalance represents a snapshot of all GL balances at a point in time
type PensionTrialBalance struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID       uuid.UUID      `gorm:"type:uuid;not null" json:"fund_id"`
	Fund         PensionFund    `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	BalanceDate  time.Time      `gorm:"not null" json:"balance_date"`
	TotalDebits  float64        `gorm:"type:numeric(20,4)" json:"total_debits"`
	TotalCredits float64        `gorm:"type:numeric(20,4)" json:"total_credits"`
	IsBalanced   bool           `json:"is_balanced"`
	GeneratedBy  *uuid.UUID     `gorm:"type:uuid" json:"generated_by"`
	GeneratedAt  time.Time      `json:"generated_at"`
	Snapshot     datatypes.JSON `gorm:"type:jsonb" json:"snapshot"` // JSON array of account balances
	CreatedAt    time.Time      `json:"created_at"`
}

// PensionBankReconciliation for reconciling fund bank accounts
type PensionBankReconciliation struct {
	ID                 uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID             uuid.UUID   `gorm:"type:uuid;not null" json:"fund_id"`
	Fund               PensionFund `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	AccountID          uuid.UUID   `gorm:"type:uuid;not null" json:"account_id"`
	ReconciliationDate time.Time   `gorm:"not null" json:"reconciliation_date"`
	BookBalance        float64     `gorm:"type:numeric(20,4)" json:"book_balance"`
	BankBalance        float64     `gorm:"type:numeric(20,4)" json:"bank_balance"`
	Difference         float64     `gorm:"type:numeric(20,4)" json:"difference"`
	Status             string      `gorm:"size:20;default:'pending'" json:"status"` // pending, reconciled, discrepancy
	ReconciledBy       *uuid.UUID  `gorm:"type:uuid" json:"reconciled_by"`
	ReconciledAt       *time.Time  `json:"reconciled_at"`
	Notes              string      `gorm:"type:text" json:"notes"`
	CreatedAt          time.Time   `json:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at"`
}

// BeforeCreate hook for auto-generating UUIDs
func (p *PensionChartOfAccounts) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionFundGL) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionJournalEntry) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *PensionJournalLine) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}
