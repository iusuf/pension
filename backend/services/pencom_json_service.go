package services

import (
	"encoding/json"
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PenComJSONService generates JSON reports for PenCom API submission
type PenComJSONService struct{}

// NewPenComJSONService creates a new instance
func NewPenComJSONService() *PenComJSONService {
	return &PenComJSONService{}
}

// ==========================================
// JSON REPORT STRUCTURES
// ==========================================

// RMARJSONReport represents RMAR in JSON format for API submission
type RMARJSONReport struct {
	ReportType     string         `json:"report_type"`
	PFACode        string         `json:"pfa_code"`
	PFAName        string         `json:"pfa_name"`
	ReportPeriod   string         `json:"report_period"`
	SubmissionDate string         `json:"submission_date"`
	GeneratedAt    string         `json:"generated_at"`
	Funds          []RMARJSONFund `json:"funds"`
	Summary        RMARSummary    `json:"summary"`
}

// RMARJSONFund represents a fund in JSON format
type RMARJSONFund struct {
	FundCode         string               `json:"fund_code"`
	FundName         string               `json:"fund_name"`
	FundType         string               `json:"fund_type"`
	NAV              float64              `json:"nav"`
	TotalUnits       float64              `json:"total_units"`
	UnitPrice        float64              `json:"unit_price"`
	ValuationDate    string               `json:"valuation_date"`
	AssetClasses     []RMARJSONAssetClass `json:"asset_classes"`
	ComplianceStatus string               `json:"compliance_status"`
}

// RMARJSONAssetClass represents asset allocation in JSON
type RMARJSONAssetClass struct {
	ClassCode   string  `json:"class_code"`
	ClassName   string  `json:"class_name"`
	MarketValue float64 `json:"market_value"`
	Percentage  float64 `json:"percentage"`
	Limit       float64 `json:"limit"`
	IsCompliant bool    `json:"is_compliant"`
	Variance    float64 `json:"variance"` // Limit - Percentage
}

// RMARSummary provides aggregate statistics
type RMARSummary struct {
	TotalFunds           int     `json:"total_funds"`
	TotalNAV             float64 `json:"total_nav"`
	TotalUnits           float64 `json:"total_units"`
	CompliantFunds       int     `json:"compliant_funds"`
	NonCompliantFunds    int     `json:"non_compliant_funds"`
	CompliancePercentage float64 `json:"compliance_percentage"`
}

// MPRJSONReport represents MPR in JSON format
type MPRJSONReport struct {
	ReportType     string              `json:"report_type"`
	PFACode        string              `json:"pfa_code"`
	PFAName        string              `json:"pfa_name"`
	ReportPeriod   string              `json:"report_period"`
	SubmissionDate string              `json:"submission_date"`
	Funds          []MPRJSONFundReport `json:"funds"`
	Summary        MPRSummary          `json:"summary"`
}

// MPRJSONFundReport represents fund performance in JSON
type MPRJSONFundReport struct {
	FundCode         string  `json:"fund_code"`
	FundType         string  `json:"fund_type"`
	OpeningNAV       float64 `json:"opening_nav"`
	ClosingNAV       float64 `json:"closing_nav"`
	OpeningUnitPrice float64 `json:"opening_unit_price"`
	ClosingUnitPrice float64 `json:"closing_unit_price"`
	ContributionsIn  float64 `json:"contributions_in"`
	WithdrawalsOut   float64 `json:"withdrawals_out"`
	NetFlow          float64 `json:"net_flow"`
	MonthlyReturn    float64 `json:"monthly_return_pct"`
	YTDReturn        float64 `json:"ytd_return_pct"`
	NAVChange        float64 `json:"nav_change"`
	NAVChangePercent float64 `json:"nav_change_pct"`
}

// MPRSummary provides aggregate performance statistics
type MPRSummary struct {
	TotalFunds           int     `json:"total_funds"`
	TotalOpeningNAV      float64 `json:"total_opening_nav"`
	TotalClosingNAV      float64 `json:"total_closing_nav"`
	TotalContributions   float64 `json:"total_contributions"`
	TotalWithdrawals     float64 `json:"total_withdrawals"`
	AverageMonthlyReturn float64 `json:"avg_monthly_return_pct"`
	AverageYTDReturn     float64 `json:"avg_ytd_return_pct"`
}

// GenerateRMARJSON generates an RMAR report in JSON format
func (s *PenComJSONService) GenerateRMARJSON(tenantID uuid.UUID, reportMonth time.Time) (string, *RMARJSONReport, error) {
	db := database.GetDB()

	// Get PFA information
	var scheme models.PensionScheme
	if err := db.Where("tenant_id = ?", tenantID).First(&scheme).Error; err != nil {
		return "", nil, fmt.Errorf("scheme not found: %w", err)
	}

	// Get all funds
	var funds []models.PensionFund
	if err := db.Preload("FundType").Where("tenant_id = ?", tenantID).Find(&funds).Error; err != nil {
		return "", nil, fmt.Errorf("failed to fetch funds: %w", err)
	}

	// Build report
	report := &RMARJSONReport{
		ReportType:     "RMAR",
		PFACode:        scheme.Name,
		PFAName:        scheme.Name,
		ReportPeriod:   reportMonth.Format("2006-01"),
		SubmissionDate: time.Now().Format("2006-01-02"),
		GeneratedAt:    time.Now().Format(time.RFC3339),
		Funds:          make([]RMARJSONFund, 0, len(funds)),
	}

	var totalNAV, totalUnits float64
	var compliantFunds, nonCompliantFunds int

	for _, fund := range funds {
		// Get latest valuation
		var priceHistory models.PensionFundPriceHistory
		db.Where("fund_id = ? AND valuation_date <= ?", fund.ID, reportMonth).
			Order("valuation_date desc").First(&priceHistory)

		// Get asset breakdown
		assetClasses, fundCompliant := s.getAssetClassBreakdownJSON(fund.ID, priceHistory.NetAssetValue)

		fundEntry := RMARJSONFund{
			FundCode:      fund.Name,
			FundName:      fund.Name,
			FundType:      fund.FundType.Code,
			NAV:           priceHistory.NetAssetValue,
			TotalUnits:    priceHistory.TotalUnits,
			UnitPrice:     priceHistory.UnitPrice,
			ValuationDate: priceHistory.ValuationDate.Format("2006-01-02"),
			AssetClasses:  assetClasses,
		}

		if fundCompliant {
			fundEntry.ComplianceStatus = "COMPLIANT"
			compliantFunds++
		} else {
			fundEntry.ComplianceStatus = "BREACH"
			nonCompliantFunds++
		}

		report.Funds = append(report.Funds, fundEntry)
		totalNAV += priceHistory.NetAssetValue
		totalUnits += priceHistory.TotalUnits
	}

	// Build summary
	report.Summary = RMARSummary{
		TotalFunds:        len(funds),
		TotalNAV:          totalNAV,
		TotalUnits:        totalUnits,
		CompliantFunds:    compliantFunds,
		NonCompliantFunds: nonCompliantFunds,
	}
	if len(funds) > 0 {
		report.Summary.CompliancePercentage = float64(compliantFunds) / float64(len(funds)) * 100
	}

	// Marshal to JSON
	jsonBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", nil, err
	}

	return string(jsonBytes), report, nil
}

// getAssetClassBreakdownJSON returns asset classes with compliance info
func (s *PenComJSONService) getAssetClassBreakdownJSON(fundID uuid.UUID, totalNAV float64) ([]RMARJSONAssetClass, bool) {
	db := database.GetDB()

	type AssetClassSummary struct {
		Code        string
		Name        string
		MaxPercent  float64
		MarketValue float64
	}

	var summaries []AssetClassSummary
	db.Raw(`
		SELECT 
			ac.code, ac.name,
			COALESCE(lim.max_percent, 100) as max_percent,
			SUM(ph.market_value) as market_value
		FROM pension_portfolio_holdings ph
		JOIN pension_instruments pi ON ph.instrument_id = pi.id
		JOIN pension_asset_classes ac ON pi.asset_class_id = ac.id
		LEFT JOIN pension_investment_limits lim ON lim.asset_class_id = ac.id AND lim.scope = 'GLOBAL_ASSET_CLASS'
		WHERE ph.fund_id = ?
		GROUP BY ac.code, ac.name, lim.max_percent
	`, fundID).Scan(&summaries)

	result := make([]RMARJSONAssetClass, 0, len(summaries))
	allCompliant := true

	for _, summary := range summaries {
		percentage := 0.0
		if totalNAV > 0 {
			percentage = (summary.MarketValue / totalNAV) * 100
		}

		isCompliant := percentage <= summary.MaxPercent
		if !isCompliant {
			allCompliant = false
		}

		result = append(result, RMARJSONAssetClass{
			ClassCode:   summary.Code,
			ClassName:   summary.Name,
			MarketValue: summary.MarketValue,
			Percentage:  percentage,
			Limit:       summary.MaxPercent,
			IsCompliant: isCompliant,
			Variance:    summary.MaxPercent - percentage,
		})
	}

	return result, allCompliant
}

// GenerateMPRJSON generates MPR in JSON format
func (s *PenComJSONService) GenerateMPRJSON(tenantID uuid.UUID, reportMonth time.Time) (string, *MPRJSONReport, error) {
	db := database.GetDB()

	var scheme models.PensionScheme
	if err := db.Where("tenant_id = ?", tenantID).First(&scheme).Error; err != nil {
		return "", nil, fmt.Errorf("scheme not found: %w", err)
	}

	var funds []models.PensionFund
	if err := db.Preload("FundType").Where("tenant_id = ?", tenantID).Find(&funds).Error; err != nil {
		return "", nil, fmt.Errorf("failed to fetch funds: %w", err)
	}

	report := &MPRJSONReport{
		ReportType:     "MPR",
		PFACode:        scheme.Name,
		PFAName:        scheme.Name,
		ReportPeriod:   reportMonth.Format("2006-01"),
		SubmissionDate: time.Now().Format("2006-01-02"),
		Funds:          make([]MPRJSONFundReport, 0, len(funds)),
	}

	firstOfMonth := time.Date(reportMonth.Year(), reportMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
	firstOfYear := time.Date(reportMonth.Year(), 1, 1, 0, 0, 0, 0, time.UTC)

	var totalOpeningNAV, totalClosingNAV, totalContrib, totalWithdraw float64
	var sumMonthlyReturn, sumYTDReturn float64

	for _, fund := range funds {
		var openingPrice, closingPrice, ytdOpeningPrice models.PensionFundPriceHistory

		db.Where("fund_id = ? AND valuation_date >= ?", fund.ID, firstOfMonth).
			Order("valuation_date asc").First(&openingPrice)
		db.Where("fund_id = ? AND valuation_date <= ?", fund.ID, lastOfMonth).
			Order("valuation_date desc").First(&closingPrice)
		db.Where("fund_id = ? AND valuation_date >= ?", fund.ID, firstOfYear).
			Order("valuation_date asc").First(&ytdOpeningPrice)

		monthlyReturn := 0.0
		if openingPrice.UnitPrice > 0 {
			monthlyReturn = ((closingPrice.UnitPrice - openingPrice.UnitPrice) / openingPrice.UnitPrice) * 100
		}

		ytdReturn := 0.0
		if ytdOpeningPrice.UnitPrice > 0 {
			ytdReturn = ((closingPrice.UnitPrice - ytdOpeningPrice.UnitPrice) / ytdOpeningPrice.UnitPrice) * 100
		}

		var contributionsIn float64
		db.Model(&models.PensionContributionLog{}).
			Joins("JOIN pension_rsa_accounts ON pension_contribution_logs.contributor_id = pension_rsa_accounts.contributor_id").
			Where("pension_rsa_accounts.fund_id = ?", fund.ID).
			Where("pension_contribution_logs.value_date BETWEEN ? AND ?", firstOfMonth, lastOfMonth).
			Select("COALESCE(SUM(amount), 0)").Scan(&contributionsIn)

		navChange := closingPrice.NetAssetValue - openingPrice.NetAssetValue
		navChangePct := 0.0
		if openingPrice.NetAssetValue > 0 {
			navChangePct = (navChange / openingPrice.NetAssetValue) * 100
		}

		fundReport := MPRJSONFundReport{
			FundCode:         fund.Name,
			FundType:         fund.FundType.Code,
			OpeningNAV:       openingPrice.NetAssetValue,
			ClosingNAV:       closingPrice.NetAssetValue,
			OpeningUnitPrice: openingPrice.UnitPrice,
			ClosingUnitPrice: closingPrice.UnitPrice,
			ContributionsIn:  contributionsIn,
			WithdrawalsOut:   0,
			NetFlow:          contributionsIn,
			MonthlyReturn:    monthlyReturn,
			YTDReturn:        ytdReturn,
			NAVChange:        navChange,
			NAVChangePercent: navChangePct,
		}

		report.Funds = append(report.Funds, fundReport)

		totalOpeningNAV += openingPrice.NetAssetValue
		totalClosingNAV += closingPrice.NetAssetValue
		totalContrib += contributionsIn
		sumMonthlyReturn += monthlyReturn
		sumYTDReturn += ytdReturn
	}

	avgMonthlyReturn := 0.0
	avgYTDReturn := 0.0
	if len(funds) > 0 {
		avgMonthlyReturn = sumMonthlyReturn / float64(len(funds))
		avgYTDReturn = sumYTDReturn / float64(len(funds))
	}

	report.Summary = MPRSummary{
		TotalFunds:           len(funds),
		TotalOpeningNAV:      totalOpeningNAV,
		TotalClosingNAV:      totalClosingNAV,
		TotalContributions:   totalContrib,
		TotalWithdrawals:     totalWithdraw,
		AverageMonthlyReturn: avgMonthlyReturn,
		AverageYTDReturn:     avgYTDReturn,
	}

	jsonBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", nil, err
	}

	return string(jsonBytes), report, nil
}

// SaveJSONSubmission saves a JSON report as a submission record
func (s *PenComJSONService) SaveJSONSubmission(tenantID uuid.UUID, reportType, reportPeriod, jsonContent string) (*models.PenComSubmission, error) {
	db := database.GetDB()

	submission := &models.PenComSubmission{
		ID:             uuid.New(),
		TenantID:       tenantID,
		SubmissionType: reportType + "_JSON",
		ReportPeriod:   reportPeriod,
		Version:        1,
		XMLContent:     jsonContent, // Reusing XMLContent field for JSON
		Status:         "DRAFT",
	}

	if err := db.Create(submission).Error; err != nil {
		return nil, err
	}

	return submission, nil
}
