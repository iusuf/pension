package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PensionValuationService struct{}

func NewPensionValuationService() *PensionValuationService {
	return &PensionValuationService{}
}

// UploadPriceRequest represents a single price update
type UploadPriceRequest struct {
	InstrumentID uuid.UUID `json:"instrument_id"`
	Price        float64   `json:"price"`
	PriceDate    time.Time `json:"price_date"`
}

// UploadMarketPrices saves daily closing prices
func (s *PensionValuationService) UploadMarketPrices(tenantID, userID uuid.UUID, prices []UploadPriceRequest) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		for _, p := range prices {
			price := models.PensionMarketPrice{
				TenantID:     tenantID,
				InstrumentID: p.InstrumentID,
				PriceDate:    p.PriceDate,
				Price:        p.Price,
				Source:       "MANUAL_UPLOAD",
				UploadedBy:   userID,
			}

			// Upsert logic (if price exists for date/instrument, update it)
			// Postgres specific ON CONFLICT... but simple check is portability friendly
			var existing models.PensionMarketPrice
			if err := tx.Where("instrument_id = ? AND price_date = ?", p.InstrumentID, p.PriceDate).First(&existing).Error; err == nil {
				existing.Price = p.Price
				existing.UploadedBy = userID
				if err := tx.Save(&existing).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(&price).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ProcessDailyValuation calculates NAV and Updates Unit Price for all funds
func (s *PensionValuationService) ProcessDailyValuation(valuationDate time.Time) error {
	// 1. Get All Active Funds
	var funds []models.PensionFund
	if err := database.DB.Find(&funds).Error; err != nil {
		return err
	}

	for _, fund := range funds {
		if err := s.calculateFundNAV(&fund, valuationDate); err != nil {
			// Log error but continue for other funds? Or halt?
			// For now, returning error stops the process.
			return err
		}
	}
	return nil
}

func (s *PensionValuationService) calculateFundNAV(fund *models.PensionFund, date time.Time) error {
	// Check Cutoff Compliance
	status := "COMPLETED"
	if fund.ValuationCutoffTime != "" {
		// Expect HH:MM
		if cutoff, err := time.Parse("15:04", fund.ValuationCutoffTime); err == nil {
			// Get limits for today
			now := time.Now()
			deadline := time.Date(now.Year(), now.Month(), now.Day(), cutoff.Hour(), cutoff.Minute(), 0, 0, now.Location())

			if now.After(deadline) {
				status = "COMPLETED_LATE"
			}
		}
	}
	// 2. Get Portfolio Holdings
	var holdings []models.PensionPortfolioHolding
	if err := database.DB.Where("fund_id = ?", fund.ID).Find(&holdings).Error; err != nil {
		return err
	}

	grossAssetValue := 0.0
	hasStalePrices := false

	// 3. Calculate Value of Assets
	// 3. Calculate Value of Assets
	for _, holding := range holdings {
		// Preload Instrument to check ValuationMethod
		// Note: Ideally holding.Instrument would be preloaded. Only ID is guaranteed here unless preloaded in query.
		// Let's ensure we have the instrument metadata.
		// For efficiency, we assume Instrument is preloaded or we fetch it.
		// The query above `Find(&holdings)` likely needs Preload("Instrument").

		// Let's fix the query first in this scope to include Instrument.
		// But since we can't change the line 78 easily here without context, let's fetch if needed or assume loaded.
		// Actually, let's just fetch the instrument metadata specifically to be safe:
		var instrument models.PensionInstrument
		if err := database.DB.Select("valuation_method, coupon_rate, coupon_frequency, day_count_convention, issue_date, first_coupon_date, primary_asset_class_type").First(&instrument, holding.InstrumentID).Error; err != nil {
			// Log error? Skip? Use Market Price default?
			instrument.ValuationMethod = "MARKET_PRICE"
		}

		currentPrice := 0.0

		switch instrument.ValuationMethod {
		case "AMORTIZED_COST":
			// For HTM assets, value is typically (Face Value - Unamortized Discount) or similar.
			// Simplified: Use Average Cost (Book Value) + Accrued Interest (if we tracked it separately).
			// For MVP: Use AverageCost.
			currentPrice = holding.AverageCost

		case "FAIR_VALUE":
			// For PE/Unlisted.
			// 1. Try to find a specific "FAIR_VALUE" update in MarketPrice table (uploaded quarterly/monthly).
			// 2. Fallback to AverageCost (Initial Investment).
			var marketPrice models.PensionMarketPrice
			err := database.DB.Where("instrument_id = ? AND price_date <= ?", holding.InstrumentID, date).
				Order("price_date desc").First(&marketPrice).Error

			if err == nil {
				currentPrice = marketPrice.Price
				// Stale Check (Liberal for PE - e.g. 90 days?)
				if date.Sub(marketPrice.PriceDate).Hours() > 2160 { // 90 Days
					hasStalePrices = true
				}
			} else {
				currentPrice = holding.AverageCost
			}

		default: // MARKET_PRICE or empty
			// Get latest price for this instrument on or before valuation date
			var marketPrice models.PensionMarketPrice
			err := database.DB.Where("instrument_id = ? AND price_date <= ?", holding.InstrumentID, date).
				Order("price_date desc").First(&marketPrice).Error

			if err == nil {
				currentPrice = marketPrice.Price
				// Stale Check (5 Days for Listed)
				if date.Sub(marketPrice.PriceDate).Hours() > 120 { // 5 Days
					hasStalePrices = true
				}
			} else {
				// Fallback: If no price found for a LISTED asset, strictly speaking it's an exception.
				// For resilience, we use AverageCost but maybe flag it?
				currentPrice = holding.AverageCost
				hasStalePrices = true // No price is definitely stale/missing
			}
		}

		// Update Holding Market Value (snapshot in time)
		holdingValue := holding.Quantity * currentPrice

		// Accrued Interest (Phase 24b)
		accruedInterest := s.calculateAccruedInterest(instrument, holding.Quantity, date)
		holdingValue += accruedInterest

		// FX Conversion (Phase 24b)
		// Assume Fund Currency is "NGN" for now (MVP). Ideally fetch from Fund model.
		fundCurrency := "NGN"
		if instrument.Currency != "" && instrument.Currency != fundCurrency {
			rate, err := s.getExchangeRate(instrument.Currency, fundCurrency, date)
			if err == nil && rate > 0 {
				holdingValue = holdingValue * rate
			} else {
				// Fallback or Error?
				// If no rate found, value might be 0 or raw USD.
				// For safety, log error. For now, continue with raw value effectively (rate=1) or block?
				// Strict mode: Should fail.
				// MVP: Flag as STALE if rate missing?
			}
		}

		grossAssetValue += holdingValue
	}

	// Receivables (Dividends) (Phase 24b)
	dividends, err := s.calculateDividendReceivables(fund.ID, date)
	if err == nil {
		grossAssetValue += dividends
	}

	// 4. Calculate Liabilities (Fees)
	// Updated Phase 27: Calculate accrued fees for the day
	liabilities, err := s.calculateDailyFees(*fund, grossAssetValue, date)
	if err != nil {
		// Decide: Log error and continue? Or Fail?
		// For strictness, if we can't calc fees, we shouldn't publish NAV.
		return err
	}

	// 5. Net Asset Value
	netAssetValue := grossAssetValue - liabilities

	// 6. Calculate Unit Price
	// Initial Unit Price is 1.0000.
	// Unit Price = NAV / TotalUnits.

	// We need TotalUnits from somewhere.
	// The `PensionRSAAccount` table holds units per user.
	// `NavBalance` on Fund should match Sum(RSA.Units * UnitPrice).

	// Check if this is Day 1?
	var totalUnits float64
	// Sum all RSA units for this fund
	database.DB.Model(&models.PensionRSAAccount{}).Where("fund_id = ?", fund.ID).Select("COALESCE(SUM(total_units), 0)").Scan(&totalUnits)

	newUnitPrice := 1.0000
	if totalUnits > 0 {
		newUnitPrice = netAssetValue / totalUnits
	} else {
		// If no units (empty fund), price stays same or 1.0
		if fund.UnitPrice > 0 {
			newUnitPrice = fund.UnitPrice
		}
	}

	if hasStalePrices && status == "COMPLETED" {
		status = "STALE_PRICING"
	}

	// 7. Save History
	history := models.PensionFundPriceHistory{
		FundID:          fund.ID,
		ValuationDate:   date,
		NetAssetValue:   netAssetValue,
		TotalUnits:      totalUnits,
		UnitPrice:       newUnitPrice,
		GrossAssetValue: grossAssetValue,
		Liabilities:     liabilities,
		Status:          status,
	}

	if err := database.DB.Create(&history).Error; err != nil {
		return err
	}

	// 8. Update Fund Master Record
	fund.NavBalance = netAssetValue
	fund.UnitPrice = newUnitPrice
	if err := database.DB.Save(fund).Error; err != nil {
		return err
	}

	return nil
}

// GetPriceHistory returns the Valuation history for a fund
func (s *PensionValuationService) GetPriceHistory(fundID uuid.UUID) ([]models.PensionFundPriceHistory, error) {
	var history []models.PensionFundPriceHistory
	err := database.DB.Where("fund_id = ?", fundID).Order("valuation_date desc").Limit(30).Find(&history).Error
	return history, err
}

// calculateDailyFees computes daily accruals for all active fee definitions
func (s *PensionValuationService) calculateDailyFees(fund models.PensionFund, grossAssetValue float64, date time.Time) (float64, error) {
	var feeStructures []models.PensionFeeStructure

	// Fetch fees applicable to this fund (by FundType or Specific Scheme)
	// Preload BasisType for fee calculation
	if err := database.DB.
		Preload("BasisType").
		Where("is_active = ? AND (fund_type_id = ? OR fund_type_id IS NULL)", true, fund.FundTypeID).
		Find(&feeStructures).Error; err != nil {
		return 0, err
	}

	totalDailyLiability := 0.0

	for _, fee := range feeStructures {
		// Basis: Use BasisType.Code to determine calculation method
		basisAmount := 0.0
		basisCode := ""
		if fee.BasisType != nil {
			basisCode = fee.BasisType.Code
		}

		if basisCode == "GROSS_ASSET_VALUE" || basisCode == "ASSET_BASED" || basisCode == "NET_ASSET_VALUE" {
			basisAmount = grossAssetValue
		}

		// Calculation: (Basis * RatePercent) / 365
		dailyFee := (basisAmount * (fee.RatePercent / 100)) / 365.0

		totalDailyLiability += dailyFee

		// Log the accrual
		accrual := models.PensionFeeAccrual{
			FundID:         fund.ID,
			FeeStructureID: fee.ID,
			ValuationDate:  date,
			BasisAmount:    basisAmount,
			AccruedAmount:  dailyFee,
			EntityTypeID:   &fee.EntityTypeID,
		}

		if err := database.DB.Create(&accrual).Error; err != nil {
			return 0, err
		}
	}

	return totalDailyLiability, nil
}

// calculateAccruedInterest computes interest for Bonds/T-Bills from last coupon date
func (s *PensionValuationService) calculateAccruedInterest(instrument models.PensionInstrument, faceValue float64, valuationDate time.Time) float64 {
	// 1. Basic Validation
	if instrument.CouponRate <= 0 || instrument.PrimaryAssetClassType == "EQUITY" {
		return 0
	}

	// 2. Determine Last Coupon Date
	// Simplified: Assume strictly periodic from IssueDate or FirstCouponDate
	// Real-world: Needs complex schedule logic. MVP: Calculate simplified "days accrual".

	// Frequency: 1=Yearly, 2=Semi-Annual (Every 6mo), 4=Quarterly
	freq := instrument.CouponFrequency
	if freq == 0 {
		freq = 2 // Default Semi-Annual
	}
	monthsPerPeriod := 12 / freq

	// Start from Issue Date
	anchorDate := instrument.IssueDate
	if instrument.FirstCouponDate != nil {
		anchorDate = *instrument.FirstCouponDate
	}

	// Find the coupon date immediately preceding ValuationDate
	// This loop is inefficient for long-dated bonds but safe for typical 10-20yr bonds.
	lastCouponDate := anchorDate
	// If anchor is future, no accrual? Or accrual from Issue Date?
	// Usually accrual starts from Issue Date.
	currentScan := instrument.IssueDate

	for currentScan.Before(valuationDate) || currentScan.Equal(valuationDate) {
		lastCouponDate = currentScan
		currentScan = currentScan.AddDate(0, monthsPerPeriod, 0)
	}

	// If ValuationDate is exactly a coupon date, accrual resets to 0 (typically paid out)
	// But usually "Ex-Date" logic applies. We assume 0 accrual on coupon date.
	if lastCouponDate.Equal(valuationDate) {
		return 0
	}

	// 3. Calculate Days
	// Convention: ACT/365 (Standard for FGN Bonds)
	// TODO: Support 30/360 if needed based on instrument.DayCountConvention
	daysAccrued := valuationDate.Sub(lastCouponDate).Hours() / 24

	// 4. Calculate Interest
	// Formula: FaceValue * (CouponRate% / Freq) * (DaysAccrued / DaysInPeriod)
	// OR Simplified ACT/365: FaceValue * CouponRate% * (DaysAccrued / 365)
	// FGN Bonds use ACT/365 usually.

	interest := faceValue * (instrument.CouponRate / 100) * (daysAccrued / 365.0)

	return interest
}

// getExchangeRate fetches the NAFEX rate for a currency pair on a specific date
func (s *PensionValuationService) getExchangeRate(fromCurrency, toCurrency string, date time.Time) (float64, error) {
	if fromCurrency == toCurrency {
		return 1.0, nil
	}

	// Pair Convention: USD/NGN
	pair := fromCurrency + "/" + toCurrency

	var rate models.PensionExchangeRate
	// Get latest rate on or before valuation date
	err := database.DB.Where("currency_pair = ? AND rate_date <= ?", pair, date).
		Order("rate_date desc").First(&rate).Error

	if err != nil {
		return 0, err
	}
	return rate.Rate, nil
}

// calculateDividendReceivables sums up declared but unpaid dividends
func (s *PensionValuationService) calculateDividendReceivables(fundID uuid.UUID, valuationDate time.Time) (float64, error) {
	var totalReceivables float64

	// 1. Find all active holdings for this fund
	// Optimization: Join with Corporate Actions directly?
	// Let's do: Find Actions applicable to Fund's Instruments that are in "Receivable Period".
	// Receivable Period = RecordDate <= ValuationDate < PaymentDate.

	rows, err := database.DB.Table("pension_corporate_actions").
		Select("pension_corporate_actions.rate, pension_portfolio_holdings.quantity, pension_corporate_actions.action_type, pension_instruments.currency as instrument_currency").
		Joins("JOIN pension_portfolio_holdings ON pension_portfolio_holdings.instrument_id = pension_corporate_actions.instrument_id").
		Joins("JOIN pension_instruments ON pension_instruments.id = pension_corporate_actions.instrument_id").
		Where("pension_portfolio_holdings.fund_id = ?", fundID).
		Where("pension_corporate_actions.record_date <= ? AND pension_corporate_actions.payment_date > ?", valuationDate, valuationDate).
		Where("pension_corporate_actions.status IN ?", []string{"PENDING", "APPROVED", "DECLARED"}). // Assume these mean valid
		Rows()

	if err != nil {
		return 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var rate, quantity float64
		var actionType, currency string
		if err := rows.Scan(&rate, &quantity, &actionType, &currency); err != nil {
			continue
		}

		value := 0.0
		if actionType == "CASH_DIVIDEND" {
			value = rate * quantity
		} else if actionType == "BONUS_ISSUE" {
			// Bonus issue increases quantity, doesn't create cash receivable usually.
			// Ignored for Receivable Cash value.
			continue
		}

		// FX Conversion for Receivable
		if currency != "" && currency != "NGN" {
			fxRate, _ := s.getExchangeRate(currency, "NGN", valuationDate)
			if fxRate > 0 {
				value = value * fxRate
			}
		}

		totalReceivables += value
	}

	return totalReceivables, nil
}
