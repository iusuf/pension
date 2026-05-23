package services

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PenComXMLService generates XML reports for PenCom submission
type PenComXMLService struct{}

// NewPenComXMLService creates a new instance
func NewPenComXMLService() *PenComXMLService {
	return &PenComXMLService{}
}

// ==========================================
// RMAR XML STRUCTURE
// ==========================================

// RMARReport represents the Risk Management and Asset Registration report
type RMARReport struct {
	XMLName        xml.Name   `xml:"RMAR"`
	PFACode        string     `xml:"PFACode"`
	ReportPeriod   string     `xml:"ReportPeriod"`
	SubmissionDate string     `xml:"SubmissionDate"`
	Funds          []RMARFund `xml:"Funds>Fund"`
}

// RMARFund represents a single fund in RMAR
type RMARFund struct {
	FundCode      string           `xml:"FundCode"`
	FundName      string           `xml:"FundName"`
	FundType      string           `xml:"FundType"`
	NAV           float64          `xml:"NAV"`
	TotalUnits    float64          `xml:"TotalUnits"`
	UnitPrice     float64          `xml:"UnitPrice"`
	ValuationDate string           `xml:"ValuationDate"`
	AssetClasses  []RMARAssetClass `xml:"AssetClasses>AssetClass"`
}

// RMARAssetClass represents asset class allocation
type RMARAssetClass struct {
	ClassCode   string  `xml:"ClassCode"`
	ClassName   string  `xml:"ClassName"`
	MarketValue float64 `xml:"MarketValue"`
	Percentage  float64 `xml:"Percentage"`
	Limit       float64 `xml:"Limit"`
	IsCompliant bool    `xml:"IsCompliant"`
}

// GenerateRMAR generates an RMAR XML report for a given period
func (s *PenComXMLService) GenerateRMAR(tenantID uuid.UUID, reportMonth time.Time) (*models.PenComSubmission, error) {
	db := database.GetDB()

	// Get PFA information
	var scheme models.PensionScheme
	if err := db.Where("tenant_id = ?", tenantID).First(&scheme).Error; err != nil {
		return nil, fmt.Errorf("scheme not found: %w", err)
	}

	// Get all funds for this tenant
	var funds []models.PensionFund
	if err := db.Preload("FundType").Where("tenant_id = ?", tenantID).Find(&funds).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch funds: %w", err)
	}

	// Build RMAR
	rmar := RMARReport{
		PFACode:        scheme.Name,
		ReportPeriod:   reportMonth.Format("2006-01"),
		SubmissionDate: time.Now().Format("2006-01-02"),
		Funds:          make([]RMARFund, 0, len(funds)),
	}

	for _, fund := range funds {
		// Get latest price history for valuation
		var priceHistory models.PensionFundPriceHistory
		db.Where("fund_id = ?", fund.ID).
			Where("valuation_date <= ?", reportMonth).
			Order("valuation_date desc").
			First(&priceHistory)

		// Get asset class breakdown
		assetClasses, err := s.getAssetClassBreakdown(fund.ID, priceHistory.NetAssetValue)
		if err != nil {
			continue
		}

		fundEntry := RMARFund{
			FundCode:      fund.Name,
			FundName:      fund.Name,
			FundType:      fund.FundType.Code,
			NAV:           priceHistory.NetAssetValue,
			TotalUnits:    priceHistory.TotalUnits,
			UnitPrice:     priceHistory.UnitPrice,
			ValuationDate: priceHistory.ValuationDate.Format("2006-01-02"),
			AssetClasses:  assetClasses,
		}
		rmar.Funds = append(rmar.Funds, fundEntry)
	}

	// Generate XML
	xmlContent, err := s.marshalXML(rmar)
	if err != nil {
		return nil, fmt.Errorf("failed to generate XML: %w", err)
	}

	// Create submission record
	submission := &models.PenComSubmission{
		ID:             uuid.New(),
		TenantID:       tenantID,
		SubmissionType: "RMAR",
		ReportPeriod:   reportMonth.Format("2006-01"),
		Version:        1,
		XMLContent:     xmlContent,
		Status:         "DRAFT",
	}

	if err := db.Create(submission).Error; err != nil {
		return nil, fmt.Errorf("failed to save submission: %w", err)
	}

	return submission, nil
}

// getAssetClassBreakdown calculates asset allocation for a fund
func (s *PenComXMLService) getAssetClassBreakdown(fundID uuid.UUID, totalNAV float64) ([]RMARAssetClass, error) {
	db := database.GetDB()

	// Aggregate holdings by asset class
	type AssetClassSummary struct {
		AssetClassID uuid.UUID
		Code         string
		Name         string
		MaxPercent   float64
		MarketValue  float64
	}

	var summaries []AssetClassSummary
	if err := db.Raw(`
		SELECT 
			ac.id as asset_class_id,
			ac.code,
			ac.name,
			COALESCE(lim.max_percent, 100) as max_percent,
			SUM(ph.market_value) as market_value
		FROM pension_portfolio_holdings ph
		JOIN pension_instruments pi ON ph.instrument_id = pi.id
		JOIN pension_asset_classes ac ON pi.asset_class_id = ac.id
		LEFT JOIN pension_investment_limits lim ON lim.asset_class_id = ac.id AND lim.scope = 'GLOBAL_ASSET_CLASS'
		WHERE ph.fund_id = ?
		GROUP BY ac.id, ac.code, ac.name, lim.max_percent
	`, fundID).Scan(&summaries).Error; err != nil {
		return nil, err
	}

	result := make([]RMARAssetClass, 0, len(summaries))
	for _, summary := range summaries {
		percentage := 0.0
		if totalNAV > 0 {
			percentage = (summary.MarketValue / totalNAV) * 100
		}

		result = append(result, RMARAssetClass{
			ClassCode:   summary.Code,
			ClassName:   summary.Name,
			MarketValue: summary.MarketValue,
			Percentage:  percentage,
			Limit:       summary.MaxPercent,
			IsCompliant: percentage <= summary.MaxPercent,
		})
	}

	return result, nil
}

// marshalXML generates formatted XML output
func (s *PenComXMLService) marshalXML(v interface{}) (string, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)

	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")

	if err := encoder.Encode(v); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// ==========================================
// MPR (Monthly Performance Report)
// ==========================================

// MPRReport represents Monthly Performance Report
type MPRReport struct {
	XMLName        xml.Name        `xml:"MPR"`
	PFACode        string          `xml:"PFACode"`
	ReportPeriod   string          `xml:"ReportPeriod"`
	SubmissionDate string          `xml:"SubmissionDate"`
	Funds          []MPRFundReport `xml:"Funds>Fund"`
}

// MPRFundReport represents fund performance data
type MPRFundReport struct {
	FundCode         string  `xml:"FundCode"`
	FundType         string  `xml:"FundType"`
	OpeningNAV       float64 `xml:"OpeningNAV"`
	ClosingNAV       float64 `xml:"ClosingNAV"`
	OpeningUnitPrice float64 `xml:"OpeningUnitPrice"`
	ClosingUnitPrice float64 `xml:"ClosingUnitPrice"`
	ContributionsIn  float64 `xml:"ContributionsIn"`
	WithdrawalsOut   float64 `xml:"WithdrawalsOut"`
	MonthlyReturn    float64 `xml:"MonthlyReturn"`
	YTDReturn        float64 `xml:"YTDReturn"`
}

// GenerateMPR generates Monthly Performance Report
func (s *PenComXMLService) GenerateMPR(tenantID uuid.UUID, reportMonth time.Time) (*models.PenComSubmission, error) {
	db := database.GetDB()

	// Get PFA information
	var scheme models.PensionScheme
	if err := db.Where("tenant_id = ?", tenantID).First(&scheme).Error; err != nil {
		return nil, fmt.Errorf("scheme not found: %w", err)
	}

	// Get all funds
	var funds []models.PensionFund
	if err := db.Preload("FundType").Where("tenant_id = ?", tenantID).Find(&funds).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch funds: %w", err)
	}

	// Build MPR
	mpr := MPRReport{
		PFACode:        scheme.Name,
		ReportPeriod:   reportMonth.Format("2006-01"),
		SubmissionDate: time.Now().Format("2006-01-02"),
		Funds:          make([]MPRFundReport, 0, len(funds)),
	}

	// Calculate first and last day of month
	firstOfMonth := time.Date(reportMonth.Year(), reportMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
	firstOfYear := time.Date(reportMonth.Year(), 1, 1, 0, 0, 0, 0, time.UTC)

	for _, fund := range funds {
		// Get opening NAV (first day of month)
		var openingPrice models.PensionFundPriceHistory
		db.Where("fund_id = ? AND valuation_date >= ?", fund.ID, firstOfMonth).
			Order("valuation_date asc").First(&openingPrice)

		// Get closing NAV (last day of month)
		var closingPrice models.PensionFundPriceHistory
		db.Where("fund_id = ? AND valuation_date <= ?", fund.ID, lastOfMonth).
			Order("valuation_date desc").First(&closingPrice)

		// Get YTD opening price
		var ytdOpeningPrice models.PensionFundPriceHistory
		db.Where("fund_id = ? AND valuation_date >= ?", fund.ID, firstOfYear).
			Order("valuation_date asc").First(&ytdOpeningPrice)

		// Calculate returns
		monthlyReturn := 0.0
		if openingPrice.UnitPrice > 0 {
			monthlyReturn = ((closingPrice.UnitPrice - openingPrice.UnitPrice) / openingPrice.UnitPrice) * 100
		}

		ytdReturn := 0.0
		if ytdOpeningPrice.UnitPrice > 0 {
			ytdReturn = ((closingPrice.UnitPrice - ytdOpeningPrice.UnitPrice) / ytdOpeningPrice.UnitPrice) * 100
		}

		// Get contributions and withdrawals for the month
		var contributionsIn float64
		db.Model(&models.PensionContributionLog{}).
			Joins("JOIN pension_rsa_accounts ON pension_contribution_logs.contributor_id = pension_rsa_accounts.contributor_id").
			Where("pension_rsa_accounts.fund_id = ?", fund.ID).
			Where("pension_contribution_logs.value_date BETWEEN ? AND ?", firstOfMonth, lastOfMonth).
			Select("COALESCE(SUM(amount), 0)").Scan(&contributionsIn)

		fundReport := MPRFundReport{
			FundCode:         fund.Name,
			FundType:         fund.FundType.Code,
			OpeningNAV:       openingPrice.NetAssetValue,
			ClosingNAV:       closingPrice.NetAssetValue,
			OpeningUnitPrice: openingPrice.UnitPrice,
			ClosingUnitPrice: closingPrice.UnitPrice,
			ContributionsIn:  contributionsIn,
			WithdrawalsOut:   0, // TODO: Implement withdrawal tracking
			MonthlyReturn:    monthlyReturn,
			YTDReturn:        ytdReturn,
		}
		mpr.Funds = append(mpr.Funds, fundReport)
	}

	// Generate XML
	xmlContent, err := s.marshalXML(mpr)
	if err != nil {
		return nil, fmt.Errorf("failed to generate XML: %w", err)
	}

	// Create submission record
	submission := &models.PenComSubmission{
		ID:             uuid.New(),
		TenantID:       tenantID,
		SubmissionType: "MPR",
		ReportPeriod:   reportMonth.Format("2006-01"),
		Version:        1,
		XMLContent:     xmlContent,
		Status:         "DRAFT",
	}

	if err := db.Create(submission).Error; err != nil {
		return nil, fmt.Errorf("failed to save submission: %w", err)
	}

	return submission, nil
}

// ValidateSubmission validates an XML submission against PenCom rules
func (s *PenComXMLService) ValidateSubmission(submissionID uuid.UUID) (bool, []string, error) {
	db := database.GetDB()

	var submission models.PenComSubmission
	if err := db.Where("id = ?", submissionID).First(&submission).Error; err != nil {
		return false, nil, err
	}

	var errors []string

	// Basic validation rules
	if submission.XMLContent == "" {
		errors = append(errors, "XML content is empty")
	}

	if submission.ReportPeriod == "" {
		errors = append(errors, "Report period is missing")
	}

	// Validate XML structure
	switch submission.SubmissionType {
	case "RMAR":
		var rmar RMARReport
		if err := xml.Unmarshal([]byte(submission.XMLContent), &rmar); err != nil {
			errors = append(errors, "Invalid RMAR XML structure: "+err.Error())
		} else {
			if len(rmar.Funds) == 0 {
				errors = append(errors, "RMAR must contain at least one fund")
			}
			for _, fund := range rmar.Funds {
				if fund.NAV <= 0 {
					errors = append(errors, fmt.Sprintf("Fund %s has invalid NAV", fund.FundCode))
				}
			}
		}
	case "MPR":
		var mpr MPRReport
		if err := xml.Unmarshal([]byte(submission.XMLContent), &mpr); err != nil {
			errors = append(errors, "Invalid MPR XML structure: "+err.Error())
		}
	}

	// Update submission status
	isValid := len(errors) == 0
	if isValid {
		submission.Status = "VALIDATED"
	} else {
		submission.Status = "VALIDATION_FAILED"
		errJSON, _ := xml.Marshal(errors)
		submission.ValidationErrors = string(errJSON)
	}
	db.Save(&submission)

	return isValid, errors, nil
}

// MarkAsSubmitted marks a submission as sent to PenCom
func (s *PenComXMLService) MarkAsSubmitted(submissionID uuid.UUID, userID uuid.UUID, pencomRef string) error {
	db := database.GetDB()
	now := time.Now()

	return db.Model(&models.PenComSubmission{}).
		Where("id = ?", submissionID).
		Updates(map[string]interface{}{
			"status":           "SUBMITTED",
			"submitted_at":     now,
			"submitted_by":     userID,
			"pencom_reference": pencomRef,
		}).Error
}
