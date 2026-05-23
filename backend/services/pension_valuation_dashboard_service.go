package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionValuationDashboardService struct{}

func NewPensionValuationDashboardService() *PensionValuationDashboardService {
	return &PensionValuationDashboardService{}
}

// ValuationSummary for dashboard KPIs
type ValuationSummary struct {
	TotalFunds        int     `json:"total_funds"`
	TotalNAV          float64 `json:"total_nav"`
	LastValuationDate string  `json:"last_valuation_date"`
	FundsValuedToday  int     `json:"funds_valued_today"`
	StalePriceCount   int     `json:"stale_price_count"`
	PendingValuations int     `json:"pending_valuations"`
	AvgDailyReturn    float64 `json:"avg_daily_return"`
}

// GetValuationSummary returns dashboard KPIs
func (s *PensionValuationDashboardService) GetValuationSummary(tenantID uuid.UUID) (ValuationSummary, error) {
	var result ValuationSummary

	// Count total funds (filtered by tenant)
	var fundCount int64
	database.DB.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Count(&fundCount)
	result.TotalFunds = int(fundCount)

	// Get fund IDs for this tenant
	var fundIDs []uuid.UUID
	database.DB.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Pluck("id", &fundIDs)

	if len(fundIDs) == 0 {
		return result, nil
	}

	// Sum total NAV
	type NAVSum struct {
		Total float64
	}
	var navSum NAVSum
	database.DB.Model(&models.PensionFund{}).
		Where("tenant_id = ?", tenantID).
		Select("COALESCE(SUM(nav_balance), 0) as total").
		Scan(&navSum)
	result.TotalNAV = navSum.Total

	// Get last valuation date (for tenant's funds)
	var lastValuation models.PensionFundPriceHistory
	if err := database.DB.Where("fund_id IN ?", fundIDs).Order("valuation_date DESC").First(&lastValuation).Error; err == nil {
		result.LastValuationDate = lastValuation.ValuationDate.Format("2006-01-02")
	}

	// Count funds valued today
	today := time.Now().Truncate(24 * time.Hour)
	var valuedToday int64
	database.DB.Model(&models.PensionFundPriceHistory{}).
		Where("fund_id IN ? AND valuation_date >= ?", fundIDs, today).
		Distinct("fund_id").
		Count(&valuedToday)
	result.FundsValuedToday = int(valuedToday)
	result.PendingValuations = int(fundCount) - int(valuedToday)

	// Count stale prices (prices older than 24 hours) - uses tenant's instruments
	yesterday := time.Now().Add(-24 * time.Hour)
	var staleCount int64
	database.DB.Model(&models.PensionMarketPrice{}).
		Where("price_date < ?", yesterday).
		Group("instrument_id").
		Having("MAX(price_date) < ?", yesterday).
		Count(&staleCount)
	result.StalePriceCount = int(staleCount)

	return result, nil
}

// ValuationHistoryItem for fund NAV history
type ValuationHistoryItem struct {
	ID            uuid.UUID `json:"id"`
	FundID        uuid.UUID `json:"fund_id"`
	FundName      string    `json:"fund_name"`
	ValuationDate string    `json:"valuation_date"`
	NAV           float64   `json:"nav"`
	UnitPrice     float64   `json:"unit_price"`
	TotalUnits    float64   `json:"total_units"`
	FeesDeducted  float64   `json:"fees_deducted"`
	DailyChange   float64   `json:"daily_change"`
	Status        string    `json:"status"`
}

// GetValuationHistory returns fund price history
func (s *PensionValuationDashboardService) GetValuationHistory(fundID uuid.UUID, days int) ([]ValuationHistoryItem, error) {
	var result []ValuationHistoryItem

	startDate := time.Now().AddDate(0, 0, -days)

	var history []models.PensionFundPriceHistory
	query := database.DB.Preload("Fund").
		Where("valuation_date >= ?", startDate).
		Order("valuation_date DESC")

	if fundID != uuid.Nil {
		query = query.Where("fund_id = ?", fundID)
	}

	if err := query.Limit(100).Find(&history).Error; err != nil {
		return result, err
	}

	// Calculate daily changes
	var prevPrice = make(map[uuid.UUID]float64)
	// First pass to collect previous prices
	for i := len(history) - 1; i >= 0; i-- {
		h := history[i]
		prevPrice[h.FundID] = h.UnitPrice
	}

	for _, h := range history {
		dailyChange := 0.0
		if prev, ok := prevPrice[h.FundID]; ok && prev > 0 {
			dailyChange = ((h.UnitPrice - prev) / prev) * 100
		}
		prevPrice[h.FundID] = h.UnitPrice

		result = append(result, ValuationHistoryItem{
			ID:            h.ID,
			FundID:        h.FundID,
			FundName:      h.Fund.Name,
			ValuationDate: h.ValuationDate.Format("2006-01-02"),
			NAV:           h.NetAssetValue,
			UnitPrice:     h.UnitPrice,
			TotalUnits:    h.TotalUnits,
			FeesDeducted:  h.FeesDeducted,
			DailyChange:   dailyChange,
			Status:        h.Status,
		})
	}

	return result, nil
}

// MarketPriceItem for instrument prices
type MarketPriceItem struct {
	ID             uuid.UUID `json:"id"`
	InstrumentID   uuid.UUID `json:"instrument_id"`
	InstrumentName string    `json:"instrument_name"`
	Symbol         string    `json:"symbol"`
	AssetClass     string    `json:"asset_class"`
	PriceDate      string    `json:"price_date"`
	Price          float64   `json:"price"`
	Yield          float64   `json:"yield"`
	Source         string    `json:"source"`
	IsStale        bool      `json:"is_stale"`
}

// GetMarketPrices returns latest market prices
func (s *PensionValuationDashboardService) GetMarketPrices() ([]MarketPriceItem, error) {
	var result []MarketPriceItem

	// Get latest price per instrument
	var prices []models.PensionMarketPrice
	database.DB.Preload("Instrument").Preload("Instrument.AssetClass").
		Order("price_date DESC").
		Find(&prices)

	// Dedupe to get latest per instrument
	seen := make(map[uuid.UUID]bool)
	yesterday := time.Now().Add(-24 * time.Hour)

	for _, p := range prices {
		if seen[p.InstrumentID] {
			continue
		}
		seen[p.InstrumentID] = true

		item := MarketPriceItem{
			ID:           p.ID,
			InstrumentID: p.InstrumentID,
			PriceDate:    p.PriceDate.Format("2006-01-02"),
			Price:        p.Price,
			Yield:        p.Yield,
			Source:       p.Source,
			IsStale:      p.PriceDate.Before(yesterday),
		}

		if p.Instrument.Name != "" {
			item.InstrumentName = p.Instrument.Name
			item.Symbol = p.Instrument.Symbol
		}
		if p.Instrument.AssetClass.Name != "" {
			item.AssetClass = p.Instrument.AssetClass.Name
		}

		result = append(result, item)
	}

	return result, nil
}
