package services

import (
	"context"
	"math/rand"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"gorm.io/gorm"
)

type ValuationActivities struct {
	db *gorm.DB
}

func NewValuationActivities(db *gorm.DB) *ValuationActivities {
	return &ValuationActivities{db: db}
}

// FetchActiveFundsActivity retrieves all funds requiring valuation
func (a *ValuationActivities) FetchActiveFundsActivity(ctx context.Context) ([]models.PensionFund, error) {
	var funds []models.PensionFund
	// In reality, might filter by status = 'Active'
	if err := a.db.Find(&funds).Error; err != nil {
		return nil, err
	}
	return funds, nil
}

// FetchAssetPricesActivity retrieves market prices for assets held by the fund
// For MVP, this mock generates random slight variations or uses static prices.
func (a *ValuationActivities) FetchAssetPricesActivity(ctx context.Context, fundID uuid.UUID) (map[string]float64, error) {
	// 1. Get Holdings
	var holdings []models.PensionPortfolioHolding
	if err := a.db.Where("fund_id = ?", fundID).Find(&holdings).Error; err != nil {
		return nil, err
	}

	prices := make(map[string]float64)
	for _, holding := range holdings {
		// Mock Price Fetching:
		// Real impl: query Oracle/Market Data Service with holding.InstrumentID
		// Here: usage holding.MarketValue / Quantity as base, or random

		// Let's assume a base price of 100-200 for demo if new
		mockPrice := 150.0 + (rand.Float64() * 10.0)
		prices[holding.InstrumentID.String()] = mockPrice
	}

	return prices, nil
}

// CalculateNAVActivity computes the Net Asset Value
func (a *ValuationActivities) CalculateNAVActivity(ctx context.Context, fundID uuid.UUID, prices map[string]float64) (float64, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Calculating NAV", "fundID", fundID)

	var fund models.PensionFund
	if err := a.db.First(&fund, "id = ?", fundID).Error; err != nil {
		return 0, err
	}

	var holdings []models.PensionPortfolioHolding
	if err := a.db.Where("fund_id = ?", fundID).Find(&holdings).Error; err != nil {
		return 0, err
	}

	totalAssets := 0.0

	// Sum Asset Values
	for _, h := range holdings {
		price, ok := prices[h.InstrumentID.String()]
		if !ok {
			// Fallback to existing avg cost or log warning
			price = h.AverageCost
		}
		marketValue := h.Quantity * price
		totalAssets += marketValue
	}

	// Add Cash (Mocked logic, assuming fund has a cash balance field or separate Cash asset)
	// For MVP, using NavBalance as previous cash+assets roughly.
	// Let's rely on calculated TotalAssets for the Update.

	// Liabilities (Fees, Expenses) - Mocked 0.05% daily
	liabilities := totalAssets * 0.0005

	netAssetValue := totalAssets - liabilities

	// Guard against zero units
	// unitPrice := netAssetValue / fund.TotalUnits (if unitized)

	return netAssetValue, nil
}

// PersistNAVActivity saves the calculated NAV to history and updates the Fund
func (a *ValuationActivities) PersistNAVActivity(ctx context.Context, fundID uuid.UUID, nav float64) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		// 1. Update Fund
		if err := tx.Model(&models.PensionFund{}).Where("id = ?", fundID).Update("nav_balance", nav).Error; err != nil {
			return err
		}

		// 2. Insert Price History (assuming a model exists, or we create one)
		// Skipping model definition check for brevity, assuming standard audit pattern
		// logger.Info("Persisted NAV", "nav", nav)

		return nil
	})
}
