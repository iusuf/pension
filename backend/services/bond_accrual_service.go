package services

import (
	"context"
	"math"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
)

// BondAccrualService handles accrued interest calculations for fixed income holdings
type BondAccrualService struct{}

// NewBondAccrualService creates a new instance
func NewBondAccrualService() *BondAccrualService {
	return &BondAccrualService{}
}

// CalculateAccruedInterestActivity calculates accrued interest for all bond holdings
func (s *BondAccrualService) CalculateAccruedInterestActivity(ctx context.Context, valuationDate time.Time) (float64, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Calculating accrued interest", "valuation_date", valuationDate)

	db := database.GetDB()
	var totalAccrued float64

	// Get all fixed income holdings
	var holdings []models.PensionPortfolioHolding
	if err := db.Preload("Instrument").
		Joins("JOIN pension_instruments ON pension_portfolio_holdings.instrument_id = pension_instruments.id").
		Where("pension_instruments.primary_asset_class_type IN (?, ?, ?)", "DEBT", "FGN_SECURITIES", "CORPORATE_BOND").
		Where("pension_portfolio_holdings.quantity > 0").
		Find(&holdings).Error; err != nil {
		return 0, err
	}

	for _, holding := range holdings {
		instrument := holding.Instrument

		// Skip if no coupon rate (e.g., zero-coupon bonds use different valuation)
		if instrument.CouponRate <= 0 {
			continue
		}

		// Calculate accrued interest
		accrued := s.calculateAccrual(holding, instrument, valuationDate)
		if accrued <= 0 {
			continue
		}

		// Upsert accrual record
		var existingAccrual models.PensionBondAccrual
		result := db.Where("holding_id = ?", holding.ID).First(&existingAccrual)

		if result.RowsAffected == 0 {
			// Get tenant ID from fund
			var fund models.PensionFund
			db.Where("id = ?", holding.FundID).First(&fund)

			// Create new record
			newAccrual := models.PensionBondAccrual{
				ID:              uuid.New(),
				TenantID:        fund.TenantID,
				HoldingID:       holding.ID,
				InstrumentID:    holding.InstrumentID,
				FaceValue:       holding.Quantity,            // Assuming Quantity = Face Value held
				CouponRate:      instrument.CouponRate / 100, // Convert from percentage
				CouponFrequency: instrument.CouponFrequency,
				DayCountBasis:   instrument.DayCountConvention,
				LastCouponDate:  s.getLastCouponDate(instrument, valuationDate),
				NextCouponDate:  s.getNextCouponDate(instrument, valuationDate),
				AccruedDays:     s.daysBetween(s.getLastCouponDate(instrument, valuationDate), valuationDate, instrument.DayCountConvention),
				AccruedAmount:   accrued,
				CalculatedAt:    time.Now(),
			}
			db.Create(&newAccrual)
		} else {
			// Update existing
			existingAccrual.AccruedDays = s.daysBetween(s.getLastCouponDate(instrument, valuationDate), valuationDate, instrument.DayCountConvention)
			existingAccrual.AccruedAmount = accrued
			existingAccrual.CalculatedAt = time.Now()
			db.Save(&existingAccrual)
		}

		totalAccrued += accrued
		logger.Debug("Calculated accrual",
			"instrument", instrument.Symbol,
			"face_value", holding.Quantity,
			"accrued", accrued,
		)
	}

	logger.Info("Accrued interest calculation complete",
		"total_holdings", len(holdings),
		"total_accrued", totalAccrued,
	)

	return totalAccrued, nil
}

// calculateAccrual computes accrued interest for a single holding
func (s *BondAccrualService) calculateAccrual(holding models.PensionPortfolioHolding, instrument models.PensionInstrument, valuationDate time.Time) float64 {
	// Get coupon rate (stored as percentage, e.g., 12.5 = 12.5%)
	couponRate := instrument.CouponRate / 100.0

	// Get coupon frequency (1=Annual, 2=Semi-Annual, 4=Quarterly)
	frequency := instrument.CouponFrequency
	if frequency == 0 {
		frequency = 2 // Default to semi-annual
	}

	// Calculate periodic coupon rate
	periodicRate := couponRate / float64(frequency)

	// Get last coupon date
	lastCouponDate := s.getLastCouponDate(instrument, valuationDate)

	// Calculate days since last coupon
	daysSinceLastCoupon := s.daysBetween(lastCouponDate, valuationDate, instrument.DayCountConvention)

	// Get days in coupon period
	nextCouponDate := s.getNextCouponDate(instrument, valuationDate)
	daysInPeriod := s.daysBetween(lastCouponDate, nextCouponDate, instrument.DayCountConvention)

	if daysInPeriod <= 0 {
		return 0
	}

	// Accrued Interest = Face Value أ— Periodic Coupon Rate أ— (Days Since Last Coupon / Days in Period)
	faceValue := holding.Quantity
	accrued := faceValue * periodicRate * (float64(daysSinceLastCoupon) / float64(daysInPeriod))

	return math.Round(accrued*100) / 100 // Round to 2 decimal places
}

// getLastCouponDate determines the last coupon payment date before valuation date
func (s *BondAccrualService) getLastCouponDate(instrument models.PensionInstrument, valuationDate time.Time) time.Time {
	if instrument.FirstCouponDate == nil {
		// Estimate based on issue date
		return instrument.IssueDate
	}

	firstCoupon := *instrument.FirstCouponDate
	frequency := instrument.CouponFrequency
	if frequency == 0 {
		frequency = 2
	}

	// Calculate period in months
	periodMonths := 12 / frequency

	// Find the most recent coupon date before valuation date
	lastCoupon := firstCoupon
	for lastCoupon.Before(valuationDate) {
		next := lastCoupon.AddDate(0, periodMonths, 0)
		if next.After(valuationDate) {
			break
		}
		lastCoupon = next
	}

	return lastCoupon
}

// getNextCouponDate determines the next coupon payment date after valuation date
func (s *BondAccrualService) getNextCouponDate(instrument models.PensionInstrument, valuationDate time.Time) time.Time {
	lastCoupon := s.getLastCouponDate(instrument, valuationDate)

	frequency := instrument.CouponFrequency
	if frequency == 0 {
		frequency = 2
	}
	periodMonths := 12 / frequency

	nextCoupon := lastCoupon.AddDate(0, periodMonths, 0)

	// Check if next coupon is after maturity
	if instrument.MaturityDate != nil && nextCoupon.After(*instrument.MaturityDate) {
		return *instrument.MaturityDate
	}

	return nextCoupon
}

// daysBetween calculates days between two dates based on day count convention
func (s *BondAccrualService) daysBetween(start, end time.Time, convention string) int {
	if end.Before(start) {
		return 0
	}

	switch convention {
	case "30/360":
		// 30/360 convention: Each month has 30 days, year has 360 days
		y1, m1, d1 := start.Year(), int(start.Month()), start.Day()
		y2, m2, d2 := end.Year(), int(end.Month()), end.Day()

		// Adjust day counts per 30/360 rules
		if d1 == 31 {
			d1 = 30
		}
		if d2 == 31 && d1 >= 30 {
			d2 = 30
		}

		return 360*(y2-y1) + 30*(m2-m1) + (d2 - d1)

	case "ACT/360":
		// Actual days, 360-day year (used for money market)
		return int(end.Sub(start).Hours() / 24)

	case "ACT/365":
		fallthrough
	default:
		// Actual days, 365-day year (most common for Nigerian bonds)
		return int(end.Sub(start).Hours() / 24)
	}
}

// GetTotalAccruedInterestForFund returns total accrued interest for a fund
func (s *BondAccrualService) GetTotalAccruedInterestForFund(fundID uuid.UUID) (float64, error) {
	db := database.GetDB()

	var total float64
	err := db.Model(&models.PensionBondAccrual{}).
		Joins("JOIN pension_portfolio_holdings ON pension_bond_accruals.holding_id = pension_portfolio_holdings.id").
		Where("pension_portfolio_holdings.fund_id = ?", fundID).
		Select("COALESCE(SUM(accrued_amount), 0)").
		Scan(&total).Error

	return total, err
}
