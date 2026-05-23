package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"gorm.io/gorm"
)

type TradeActivities struct {
	db            *gorm.DB
	policyService *OPAPolicyService
}

func NewTradeActivities(db *gorm.DB, policy *OPAPolicyService) *TradeActivities {
	return &TradeActivities{db: db, policyService: policy}
}

// CheckTradeComplianceActivity verifies the trade against PRA 2014 rules
func (a *TradeActivities) CheckTradeComplianceActivity(ctx context.Context, instructionID uuid.UUID) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Checking compliance for trade", "instructionID", instructionID)

	var instruction models.PensionTradeInstruction
	if err := a.db.Preload("Lines").First(&instruction, "id = ?", instructionID).Error; err != nil {
		return err
	}

	// 1. Build Input for OPA
	// We need to aggregate the trade details. For simplicity, we check line by line or sum it up.
	// Assuming single line for MVP or checking the first line's asset.
	if len(instruction.Lines) == 0 {
		return errors.New("no lines in instruction")
	}

	// Fetch Fund and Asset info
	var fund models.PensionFund
	if err := a.db.First(&fund, instruction.FundID).Error; err != nil {
		return err
	}

	// Check each line
	for _, line := range instruction.Lines {
		var instrument models.PensionInstrument
		if err := a.db.Preload("AssetClass").First(&instrument, line.InstrumentID).Error; err != nil {
			return err
		}

		// Input Vector for Policy Engine
		input := map[string]interface{}{
			"fund_id":         fund.ID.String(),
			"fund_assets":     fund.NavBalance, // Current NAV
			"asset_class":     instrument.AssetClass.Name,
			"rating":          "AAA", // Mock: fetch actual rating
			"trade_amount":    line.Amount,
			"issuer":          instrument.Issuer,
			"variable_income": instrument.AssetClass.IsVariableIncome,
		}

		// Call Policy Engine
		// checking "PRE_TRADE_COMPLIANCE" rule or generally "investment_limits"
		decision, err := a.policyService.EvaluatePolicy(ctx, "data.pension.limits.allow", input, instruction.TenantID)
		if err != nil {
			logger.Error("Policy evaluation failed", "error", err)
			return err
		}

		if !decision.Allowed {
			logger.Warn("Trade blocked by policy", "violations", decision.Violations)
			// Create a summary of violations
			var violationMsgs []string
			for _, v := range decision.Violations {
				violationMsgs = append(violationMsgs, v.Message)
			}
			return errors.New("Compliance Violation: " + strings.Join(violationMsgs, "; ")) // Fail the activity
		}
	}

	return nil
}

// ExecuteSettlementActivity updates balances/positions
func (a *TradeActivities) ExecuteSettlementActivity(ctx context.Context, instructionID uuid.UUID, userID uuid.UUID) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		var instruction models.PensionTradeInstruction
		if err := tx.Preload("Lines").First(&instruction, "id = ?", instructionID).Error; err != nil {
			return err
		}

		if instruction.Status == "SETTLED" {
			return nil // Idempotency
		}

		// Update Status
		if err := tx.Model(&instruction).Updates(map[string]interface{}{
			"status":        "SETTLED",
			"authorized_by": userID,
			"updated_at":    time.Now(),
		}).Error; err != nil {
			return err
		}

		// Update Holdings (Simplified)
		for _, line := range instruction.Lines {
			var holding models.PensionPortfolioHolding
			err := tx.Where("fund_id = ? AND instrument_id = ?", instruction.FundID, line.InstrumentID).First(&holding).Error

			if instruction.InstructionType == "BUY" {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// New Holding
					holding = models.PensionPortfolioHolding{
						ID:           uuid.New(),
						FundID:       instruction.FundID,
						InstrumentID: line.InstrumentID,
						Quantity:     0,
						AverageCost:  0,
					}
				}
				// Weighted Avg Cost Logic (Simplified)
				totalCost := (holding.Quantity * holding.AverageCost) + line.Amount
				newQuantity := holding.Quantity + line.Quantity
				holding.AverageCost = totalCost / newQuantity
				holding.Quantity = newQuantity
				holding.MarketValue = newQuantity * holding.MarketValue // indicative

				tx.Save(&holding)

				// Decrease Cash? (Assuming Fund has a Cash position, skipping for brevity)

			} else if instruction.InstructionType == "SELL" {
				if err == nil {
					holding.Quantity -= line.Quantity
					if holding.Quantity < 0 {
						return errors.New("insufficient holdings")
					}
					tx.Save(&holding)
				}
			}
		}

		return nil
	})
}
