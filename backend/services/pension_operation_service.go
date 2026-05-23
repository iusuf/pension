package services

import (
	"errors"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PensionOperationService struct{}

func NewPensionOperationService() *PensionOperationService {
	return &PensionOperationService{}
}

// AuthorizeTradeInstruction marks an instruction as authorized
func (s *PensionOperationService) AuthorizeTradeInstruction(instructionID uuid.UUID, userID uuid.UUID) (*models.PensionTradeInstruction, error) {
	var instruction models.PensionTradeInstruction

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&instruction, instructionID).Error; err != nil {
			return err
		}

		if instruction.Status != "PENDING_AUTH" {
			return errors.New("instruction is not pending authorization")
		}

		instruction.Status = "AUTHORIZED"
		instruction.AuthorizedBy = userID
		instruction.UpdatedAt = time.Now()

		if err := tx.Save(&instruction).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &instruction, nil
}

// SettleTrade executes the trade and updates holdings
func (s *PensionOperationService) SettleTrade(instructionID uuid.UUID) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var instruction models.PensionTradeInstruction
		if err := tx.Preload("Lines").First(&instruction, instructionID).Error; err != nil {
			return err
		}

		if instruction.Status != "AUTHORIZED" {
			return errors.New("instruction must be authorized before settlement")
		}

		// Phase 28: Cash Check & Movement
		// Calculate Total Trade Amount
		totalAmount := 0.0
		for _, line := range instruction.Lines {
			totalAmount += line.Amount
		}

		if err := s.updateCashBalance(tx, instruction.FundID, totalAmount, instruction.InstructionType); err != nil {
			return err
		}

		// Process each line
		for _, line := range instruction.Lines {
			// Use instruction.FundID as the fund context
			if err := s.processLine(tx, instruction.InstructionType, line, instruction.FundID); err != nil {
				return err
			}
		}

		// Update instruction status
		instruction.Status = "SETTLED"
		instruction.UpdatedAt = time.Now()
		if err := tx.Save(&instruction).Error; err != nil {
			return err
		}

		return nil
	})
}

// processLine updates the portfolio holding for a specific line item
func (s *PensionOperationService) processLine(tx *gorm.DB, typeStr string, line models.PensionInstructionLine, fundID uuid.UUID) error {
	// Find or Create Holding
	var holding models.PensionPortfolioHolding
	err := tx.Where("fund_id = ? AND instrument_id = ?", fundID, line.InstrumentID).First(&holding).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if typeStr == "SELL" {
			return errors.New("cannot sell instrument not held in portfolio")
		}
		holding = models.PensionPortfolioHolding{
			FundID:       fundID,
			InstrumentID: line.InstrumentID,
			Quantity:     0,
			AverageCost:  0,
			MarketValue:  0,
		}
	} else if err != nil {
		return err
	}

	// Execution Price (assuming PriceLimit as execution price for now)
	execPrice := line.PriceLimit

	// Update Logic
	if typeStr == "BUY" {
		// Weighted Average Cost Calculation
		totalCost := (holding.Quantity * holding.AverageCost) + (line.Quantity * execPrice)
		newQuantity := holding.Quantity + line.Quantity

		if newQuantity > 0 {
			holding.AverageCost = totalCost / newQuantity
		}

		holding.Quantity = newQuantity
		holding.MarketValue = newQuantity * execPrice
	} else if typeStr == "SELL" {
		if holding.Quantity < line.Quantity {
			return errors.New("insufficient quantity to sell")
		}
		// Average Cost doesn't change on Sell
		holding.Quantity -= line.Quantity
		holding.MarketValue = holding.Quantity * execPrice
	}

	if holding.Quantity == 0 {
		return tx.Delete(&holding).Error
	}

	return tx.Save(&holding).Error
}

// updateCashBalance manages the cash flow for the trade
func (s *PensionOperationService) updateCashBalance(tx *gorm.DB, fundID uuid.UUID, totalAmount float64, typeStr string) error {
	// 1. Find the 'CASH' Asset Class
	var cashAssetClass models.PensionAssetClass
	if err := tx.Where("type = ?", "CASH").First(&cashAssetClass).Error; err != nil {
		return errors.New("system error: CASH asset class not defined")
	}

	// 2. Find a Holding of this Fund which is 'CASH'
	// We join with Instrument to check AssetClassID
	var cashHolding models.PensionPortfolioHolding
	err := tx.Joins("JOIN pension_instruments ON pension_instruments.id = pension_portfolio_holdings.instrument_id").
		Where("pension_portfolio_holdings.fund_id = ? AND pension_instruments.asset_class_id = ?", fundID, cashAssetClass.ID).
		First(&cashHolding).Error

	if typeStr == "BUY" {
		// DEDUCT CASH
		if err != nil {
			return errors.New("insufficient cash: no cash account found")
		}
		if cashHolding.MarketValue < totalAmount {
			return errors.New("insufficient cash balance for trade")
		}
		cashHolding.MarketValue -= totalAmount
		cashHolding.Quantity -= totalAmount // For Cash, Qty = Value usually
	} else if typeStr == "SELL" {
		// ADD CASH
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Need to create a Cash Holding.
			// But we need a valid Cash Instrument ID.
			// Find 'Money Market Instruments' or similar generic cash instrument
			var cashInstrument models.PensionInstrument
			if err := tx.Where("asset_class_id = ?", cashAssetClass.ID).First(&cashInstrument).Error; err != nil {
				return errors.New("system error: no cash instrument defined to deposit proceeds")
			}

			cashHolding = models.PensionPortfolioHolding{
				FundID:       fundID,
				InstrumentID: cashInstrument.ID,
				Quantity:     0,
				MarketValue:  0,
				AverageCost:  1.0, // Currency is unit 1
			}
			// Create it first so we can save update later
			if err := tx.Create(&cashHolding).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		cashHolding.MarketValue += totalAmount
		cashHolding.Quantity += totalAmount
	}

	return tx.Save(&cashHolding).Error
}
