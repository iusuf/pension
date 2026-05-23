package services

import (
	"errors"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PensionCorporateActionService struct {
	opService *PensionOperationService
}

func NewPensionCorporateActionService() *PensionCorporateActionService {
	return &PensionCorporateActionService{
		opService: NewPensionOperationService(),
	}
}

// CreateCorporateAction registers a new dividend/coupon event
func (s *PensionCorporateActionService) CreateCorporateAction(action models.PensionCorporateAction) (*models.PensionCorporateAction, error) {
	if err := database.DB.Create(&action).Error; err != nil {
		return nil, err
	}
	return &action, nil
}

// ProcessCorporateAction applies the income to relevant funds
func (s *PensionCorporateActionService) ProcessCorporateAction(actionID uuid.UUID) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var action models.PensionCorporateAction
		if err := tx.First(&action, actionID).Error; err != nil {
			return err
		}

		if action.Status == "PROCESSED" {
			return errors.New("action already processed")
		}

		// 1. Identify Funds holding the instrument
		// Ideally we check holdings at Record Date, but for MVP we take current holdings
		var holdings []models.PensionPortfolioHolding
		if err := tx.Where("instrument_id = ?", action.InstrumentID).Find(&holdings).Error; err != nil {
			return err
		}

		for _, holding := range holdings {
			incomeAmount := 0.0

			// 2. Calculate Income
			if action.ActionType == "CASH_DIVIDEND" {
				// Rate per unit
				incomeAmount = holding.Quantity * action.Rate
			} else if action.ActionType == "BOND_COUPON" {
				// Rate % of Face Value (Assuming MarketValue tracks FaceValue roughly or we store FaceValue separately?
				// In our model Quantity usually is Units. For Bonds, Quantity is Face Value units?
				// Standard: For Bonds, Quantity = Nominal/Face Value.
				// So Rate * Quantity is correct. E.g. 100,000 units * 10% = 10,000.
				// Let's assume Rate is decimal (0.10 for 10%) or we divide by 100.
				// Our Rate is float. Let's assume it is Annual % 10.0 => 0.10.
				// But usually DB stores 10.0 for 10%.
				// Let's stick to: Rate is in same unit logic as Price.
				// If Rate is percent, we div by 100.
				// Let's assume Rate is Amount Per Unit for simplicity or ensure input is correct.
				// Actually for coupons: (CouponRate/Frequency) * FaceValue.
				// For simplicity MVP: User inputs "Amount per unit" equivalent for the period.
				incomeAmount = holding.Quantity * action.Rate
			}

			if incomeAmount > 0 {
				// 3. Log Income
				log := models.PensionIncomeLog{
					FundID:       holding.FundID,
					ActionID:     &action.ID,
					Amount:       incomeAmount,
					DateReceived: time.Now(),
				}
				if err := tx.Create(&log).Error; err != nil {
					return err
				}

				// 4. Update Cash Balance
				// We use the helper from OpService (need to expose it or duplicate logic)
				// Since updateCashBalance is unexported (lower case), we can't call it directly from here
				// unless we change OpService.
				// Let's make `UpdateCashBalance` Public in OpService.
				// Step 4.1: I need to update OpService first to export UpdateCashBalance.
				// For now, I will use a direct logic here to avoid context switching too much
				// OR better: use SettleTrade logic? No, this is not a trade.

				// Let's duplicate the Cash Find logic for specific "Dividend Processing"
				// 1. Find the 'CASH' Asset Class
				var cashAssetClass models.PensionAssetClass
				if err := tx.Where("type = ?", "CASH").First(&cashAssetClass).Error; err != nil {
					return errors.New("system error: CASH asset class not defined")
				}

				var cashHolding models.PensionPortfolioHolding
				searchErr := tx.Joins("JOIN pension_instruments ON pension_instruments.id = pension_portfolio_holdings.instrument_id").
					Where("pension_portfolio_holdings.fund_id = ? AND pension_instruments.asset_class_id = ?", holding.FundID, cashAssetClass.ID).
					First(&cashHolding).Error

				if errors.Is(searchErr, gorm.ErrRecordNotFound) {
					// Create
					var cashInstrument models.PensionInstrument
					if err := tx.Where("asset_class_id = ?", cashAssetClass.ID).First(&cashInstrument).Error; err != nil {
						return errors.New("system error: no cash instrument defined")
					}
					cashHolding = models.PensionPortfolioHolding{
						FundID:       holding.FundID,
						InstrumentID: cashInstrument.ID,
						Quantity:     0,
						MarketValue:  0,
						AverageCost:  1.0,
					}
					if err := tx.Create(&cashHolding).Error; err != nil {
						return err
					}
				} else if searchErr != nil {
					return searchErr
				}

				cashHolding.MarketValue += incomeAmount
				cashHolding.Quantity += incomeAmount
				if err := tx.Save(&cashHolding).Error; err != nil {
					return err
				}
			}
		}

		// 5. Update Action Status
		action.Status = "PROCESSED"
		now := time.Now()
		action.ProcessedAt = &now
		return tx.Save(&action).Error
	})
}

// GetActions returns all corporate actions
func (s *PensionCorporateActionService) GetActions() ([]models.PensionCorporateAction, error) {
	var actions []models.PensionCorporateAction
	if err := database.DB.Preload("Instrument").Find(&actions).Error; err != nil {
		return nil, err
	}
	return actions, nil
}
