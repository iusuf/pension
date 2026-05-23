package services

import (
	"errors"
	"math"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionReportingService struct{}

func NewPensionReportingService() *PensionReportingService {
	return &PensionReportingService{}
}

// GeneratePerformanceReport calculates YTD, 3-Year Return, and Sharpe Ratio
func (s *PensionReportingService) GeneratePerformanceReport(fundID uuid.UUID, reportDate time.Time) (models.PensionPerformanceReport, error) {
	var report models.PensionPerformanceReport
	var fund models.PensionFund

	if err := database.DB.First(&fund, fundID).Error; err != nil {
		return report, err
	}

	// 1. Fetch Current Price (Closing Price on Report Date)
	currentPrice, err := s.getUnitPriceOnDate(fundID, reportDate)
	if err != nil {
		return report, errors.New("current price not found for report date")
	}

	// 2. Calculate YTD Return
	// Price on Jan 1st of the current year
	startOfYear := time.Date(reportDate.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	jan1Price, err := s.getUnitPriceOnDate(fundID, startOfYear)

	ytdReturn := 0.0
	if err == nil && jan1Price > 0 {
		ytdReturn = (currentPrice - jan1Price) / jan1Price
	} else {
		// If Jan 1 price missing (e.g. fund started mid-year), maybe use inception?
		// For now, leave as 0 or handle gracefully.
	}

	// 3. Calculate Rolling 3-Year Return
	threeYearsAgo := reportDate.AddDate(-3, 0, 0)
	price3YearsAgo, err := s.getUnitPriceOnDate(fundID, threeYearsAgo)

	rolling3YrReturn := 0.0
	if err == nil && price3YearsAgo > 0 {
		rolling3YrReturn = (currentPrice - price3YearsAgo) / price3YearsAgo
	}

	// 4. Calculate Risk Metrics (Sharpe Ratio)
	// Sharpe = (Rp - Rf) / Sigma_p
	// We need historical returns to calculate StdDev (Sigma_p).
	// Let's take daily returns for the last 1 year (or 3 years).
	// For MVP, let's use 1 year daily returns.

	oneYearAgo := reportDate.AddDate(-1, 0, 0)
	dailyPrices, err := s.getPriceHistoryRange(fundID, oneYearAgo, reportDate)

	var sharpeRatio, stdDev float64
	riskFreeRate := 0.12 // 12% default (should come from SystemConfig)

	if err == nil && len(dailyPrices) > 1 {
		// Calculate Daily Returns
		var returns []float64
		for i := 1; i < len(dailyPrices); i++ {
			p1 := dailyPrices[i-1].UnitPrice
			p2 := dailyPrices[i].UnitPrice
			if p1 > 0 {
				r := (p2 - p1) / p1
				returns = append(returns, r)
			}
		}

		// Calculate Avg Daily Return & StdDev
		if len(returns) > 0 {
			avgReturn := 0.0
			for _, r := range returns {
				avgReturn += r
			}
			avgReturn /= float64(len(returns))

			variance := 0.0
			for _, r := range returns {
				variance += math.Pow(r-avgReturn, 2)
			}
			variance /= float64(len(returns))
			dailyStdDev := math.Sqrt(variance)

			// Annualize
			// Annualized Return ~= AvgDaily * 252 (trading days)
			// Annualized StdDev = DailyStdDev * Sqrt(252)
			annualizedStdDev := dailyStdDev * math.Sqrt(252)
			annualizedReturn := avgReturn * 252

			stdDev = annualizedStdDev

			if stdDev > 0 {
				sharpeRatio = (annualizedReturn - riskFreeRate) / stdDev
			}
		}
	}

	// 5. Construct Report
	report = models.PensionPerformanceReport{
		TenantID:         fund.TenantID,
		FundID:           fund.ID,
		ReportMonth:      reportDate,
		OpeningUnitPrice: jan1Price, // Or 3yr ago price? Model says 36 months ago but typically opening is period start.
		ClosingUnitPrice: currentPrice,
		YearToDateReturn: ytdReturn * 100,        // Store as percentage
		Rolling3YrReturn: rolling3YrReturn * 100, // Store as percentage
		RiskFreeRate:     riskFreeRate * 100,
		PortfolioStdDev:  stdDev * 100,
		SharpeRatio:      sharpeRatio,
		IsPublished:      false,
	}

	// Check if report exists for this month/fund
	// For simplicity, always create new or upsert logic needed.
	if err := database.DB.Create(&report).Error; err != nil {
		return report, err
	}

	return report, nil
}

// Helpers
func (s *PensionReportingService) getUnitPriceOnDate(fundID uuid.UUID, date time.Time) (float64, error) {
	// Find exact date or closest distinct previous date.
	var history models.PensionFundPriceHistory
	// We want the price AT the end of that date.
	// So finding record where ValuationDate == date
	// If exact date missing (weekend/holiday), find most recent PRICE before date.
	err := database.DB.Where("fund_id = ? AND valuation_date <= ?", fundID, date).
		Order("valuation_date desc").First(&history).Error

	if err != nil {
		return 0, err
	}
	return history.UnitPrice, nil
}

func (s *PensionReportingService) getPriceHistoryRange(fundID uuid.UUID, start, end time.Time) ([]models.PensionFundPriceHistory, error) {
	var history []models.PensionFundPriceHistory
	err := database.DB.Where("fund_id = ? AND valuation_date BETWEEN ? AND ?", fundID, start, end).
		Order("valuation_date asc").Find(&history).Error
	return history, err
}

func (s *PensionReportingService) GetLatestReports(fundID uuid.UUID) ([]models.PensionPerformanceReport, error) {
	var reports []models.PensionPerformanceReport
	err := database.DB.Where("fund_id = ?", fundID).Order("report_month desc").Limit(12).Find(&reports).Error
	return reports, err
}
