package services

import (
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionPortfolioService struct{}

func NewPensionPortfolioService() *PensionPortfolioService {
	return &PensionPortfolioService{}
}

// PortfolioHoldingItem DTO for single holding
type PortfolioHoldingItem struct {
	ID             uuid.UUID `json:"id"`
	InstrumentID   uuid.UUID `json:"instrument_id"`
	InstrumentName string    `json:"instrument_name"`
	Symbol         string    `json:"symbol"`
	AssetClass     string    `json:"asset_class"`
	AssetClassID   uuid.UUID `json:"asset_class_id"`
	Quantity       float64   `json:"quantity"`
	AverageCost    float64   `json:"average_cost"`
	MarketPrice    float64   `json:"market_price"`
	MarketValue    float64   `json:"market_value"`
	CostValue      float64   `json:"cost_value"`
	UnrealizedPL   float64   `json:"unrealized_pl"`
	WeightPercent  float64   `json:"weight_percent"`
	LimitPercent   float64   `json:"limit_percent"`
	IsWithinLimit  bool      `json:"is_within_limit"`
}

// PortfolioHoldingsResponse for holdings list
type PortfolioHoldingsResponse struct {
	FundID        uuid.UUID              `json:"fund_id"`
	FundName      string                 `json:"fund_name"`
	TotalNAV      float64                `json:"total_nav"`
	TotalCost     float64                `json:"total_cost"`
	TotalPL       float64                `json:"total_pl"`
	Holdings      []PortfolioHoldingItem `json:"holdings"`
	HoldingsCount int                    `json:"holdings_count"`
}

// GetPortfolioHoldings returns holdings for a fund
func (s *PensionPortfolioService) GetPortfolioHoldings(fundID uuid.UUID) (PortfolioHoldingsResponse, error) {
	var result PortfolioHoldingsResponse
	result.FundID = fundID

	// Get fund details
	var fund models.PensionFund
	if err := database.DB.First(&fund, fundID).Error; err != nil {
		return result, err
	}
	result.FundName = fund.Name
	result.TotalNAV = fund.NavBalance

	// Get holdings with instrument details
	var holdings []models.PensionPortfolioHolding
	err := database.DB.Preload("Instrument").Preload("Instrument.AssetClass").
		Where("fund_id = ?", fundID).
		Find(&holdings).Error
	if err != nil {
		return result, err
	}

	// Get limits for this fund type
	limitMap := make(map[uuid.UUID]float64)
	var limits []models.PensionInvestmentLimit
	database.DB.Where("fund_type_id = ? OR fund_type_id IS NULL", fund.FundTypeID).Find(&limits)
	for _, lim := range limits {
		if lim.AssetClassID != uuid.Nil {
			limitMap[lim.AssetClassID] = lim.MaxPercent
		}
	}

	// Map to DTOs
	var totalCost, totalPL float64
	for _, h := range holdings {
		costValue := h.Quantity * h.AverageCost
		unrealizedPL := h.MarketValue - costValue
		totalCost += costValue
		totalPL += unrealizedPL

		assetClassName := ""
		var assetClassID uuid.UUID
		limitPct := 100.0
		if h.Instrument.AssetClass.Name != "" {
			assetClassName = h.Instrument.AssetClass.Name
			assetClassID = h.Instrument.AssetClassID
			if lim, ok := limitMap[assetClassID]; ok {
				limitPct = lim
			}
		}

		marketPrice := 0.0
		if h.Quantity > 0 {
			marketPrice = h.MarketValue / h.Quantity
		}

		result.Holdings = append(result.Holdings, PortfolioHoldingItem{
			ID:             h.ID,
			InstrumentID:   h.InstrumentID,
			InstrumentName: h.Instrument.Name,
			Symbol:         h.Instrument.Symbol,
			AssetClass:     assetClassName,
			AssetClassID:   assetClassID,
			Quantity:       h.Quantity,
			AverageCost:    h.AverageCost,
			MarketPrice:    marketPrice,
			MarketValue:    h.MarketValue,
			CostValue:      costValue,
			UnrealizedPL:   unrealizedPL,
			WeightPercent:  h.WeightPercent,
			LimitPercent:   limitPct,
			IsWithinLimit:  h.WeightPercent <= limitPct,
		})
	}

	result.TotalCost = totalCost
	result.TotalPL = totalPL
	result.HoldingsCount = len(holdings)

	return result, nil
}

// AssetAllocationItem for allocation breakdown
type AssetAllocationItem struct {
	AssetClassID   uuid.UUID `json:"asset_class_id"`
	AssetClassName string    `json:"asset_class_name"`
	MarketValue    float64   `json:"market_value"`
	CostValue      float64   `json:"cost_value"`
	WeightPercent  float64   `json:"weight_percent"`
	LimitPercent   float64   `json:"limit_percent"`
	IsCompliant    bool      `json:"is_compliant"`
	BreachPercent  float64   `json:"breach_percent"`
}

// PortfolioAllocationResponse for allocation pie chart
type PortfolioAllocationResponse struct {
	FundID      uuid.UUID             `json:"fund_id"`
	FundName    string                `json:"fund_name"`
	TotalNAV    float64               `json:"total_nav"`
	Allocation  []AssetAllocationItem `json:"allocation"`
	IsCompliant bool                  `json:"is_compliant"`
}

// GetPortfolioAllocation returns asset class allocation
func (s *PensionPortfolioService) GetPortfolioAllocation(fundID uuid.UUID) (PortfolioAllocationResponse, error) {
	var result PortfolioAllocationResponse
	result.FundID = fundID
	result.IsCompliant = true

	// Get fund
	var fund models.PensionFund
	if err := database.DB.First(&fund, fundID).Error; err != nil {
		return result, err
	}
	result.FundName = fund.Name
	result.TotalNAV = fund.NavBalance

	// Aggregate holdings by asset class
	type AllocationRow struct {
		AssetClassID   uuid.UUID
		AssetClassName string
		TotalValue     float64
		TotalCost      float64
	}
	var rows []AllocationRow
	database.DB.Model(&models.PensionPortfolioHolding{}).
		Select(`
			pension_asset_classes.id as asset_class_id,
			pension_asset_classes.name as asset_class_name,
			SUM(pension_portfolio_holdings.market_value) as total_value,
			SUM(pension_portfolio_holdings.quantity * pension_portfolio_holdings.average_cost) as total_cost
		`).
		Joins("JOIN pension_instruments ON pension_portfolio_holdings.instrument_id = pension_instruments.id").
		Joins("JOIN pension_asset_classes ON pension_instruments.asset_class_id = pension_asset_classes.id").
		Where("pension_portfolio_holdings.fund_id = ?", fundID).
		Group("pension_asset_classes.id, pension_asset_classes.name").
		Scan(&rows)

	// Get limits
	limitMap := make(map[uuid.UUID]float64)
	var limits []models.PensionInvestmentLimit
	database.DB.Where("fund_type_id = ? OR fund_type_id IS NULL", fund.FundTypeID).Find(&limits)
	for _, lim := range limits {
		if lim.AssetClassID != uuid.Nil {
			limitMap[lim.AssetClassID] = lim.MaxPercent
		}
	}

	// Calculate weights and compliance
	totalValue := 0.0
	for _, r := range rows {
		totalValue += r.TotalValue
	}

	for _, r := range rows {
		weight := 0.0
		if totalValue > 0 {
			weight = (r.TotalValue / totalValue) * 100
		}

		limitPct := 100.0
		if lim, ok := limitMap[r.AssetClassID]; ok {
			limitPct = lim
		}

		isCompliant := weight <= limitPct
		breachPct := 0.0
		if !isCompliant {
			breachPct = weight - limitPct
			result.IsCompliant = false
		}

		result.Allocation = append(result.Allocation, AssetAllocationItem{
			AssetClassID:   r.AssetClassID,
			AssetClassName: r.AssetClassName,
			MarketValue:    r.TotalValue,
			CostValue:      r.TotalCost,
			WeightPercent:  weight,
			LimitPercent:   limitPct,
			IsCompliant:    isCompliant,
			BreachPercent:  breachPct,
		})
	}

	return result, nil
}

// PortfolioSummaryResponse for dashboard KPIs
type PortfolioSummaryResponse struct {
	TotalAUM          float64 `json:"total_aum"`
	TotalFunds        int     `json:"total_funds"`
	TotalHoldings     int     `json:"total_holdings"`
	TotalAssetClasses int     `json:"total_asset_classes"`
	ComplianceStatus  string  `json:"compliance_status"` // COMPLIANT, BREACH
	ActiveBreaches    int     `json:"active_breaches"`
	MonthlyReturn     float64 `json:"monthly_return"`
	YTDReturn         float64 `json:"ytd_return"`
}

// GetPortfolioSummary returns overall portfolio KPIs
func (s *PensionPortfolioService) GetPortfolioSummary(tenantID uuid.UUID) (PortfolioSummaryResponse, error) {
	var result PortfolioSummaryResponse

	// Count funds and sum NAV
	type FundStats struct {
		Count    int
		TotalNAV float64
	}
	var stats FundStats
	database.DB.Model(&models.PensionFund{}).
		Select("COUNT(*) as count, COALESCE(SUM(nav), 0) as total_nav").
		Scan(&stats)

	result.TotalFunds = stats.Count
	result.TotalAUM = stats.TotalNAV

	// Count holdings
	var holdingsCount int64
	database.DB.Model(&models.PensionPortfolioHolding{}).Count(&holdingsCount)
	result.TotalHoldings = int(holdingsCount)

	// Count asset classes in use
	var assetClassCount int64
	database.DB.Model(&models.PensionPortfolioHolding{}).
		Joins("JOIN pension_instruments ON pension_portfolio_holdings.instrument_id = pension_instruments.id").
		Distinct("pension_instruments.asset_class_id").
		Count(&assetClassCount)
	result.TotalAssetClasses = int(assetClassCount)

	// Count active breaches
	var breachCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("status != 'RESOLVED'").
		Count(&breachCount)

	result.ActiveBreaches = int(breachCount)
	if result.ActiveBreaches > 0 {
		result.ComplianceStatus = "BREACH"
	} else {
		result.ComplianceStatus = "COMPLIANT"
	}

	return result, nil
}
