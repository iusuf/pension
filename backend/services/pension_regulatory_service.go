package services

import (
	"encoding/xml"
	"fmt"
	"time"

	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// PensionRegulatoryService handles regulatory report generation
type PensionRegulatoryService struct {
	db *gorm.DB
}

func NewPensionRegulatoryService(db *gorm.DB) *PensionRegulatoryService {
	return &PensionRegulatoryService{db: db}
}

// ==========================================
// REPORT TYPE MANAGEMENT
// ==========================================

// GetReportTypes returns all active report types
func (s *PensionRegulatoryService) GetReportTypes() ([]models.PensionReportType, error) {
	var types []models.PensionReportType
	err := s.db.Where("is_active = ?", true).Order("code ASC").Find(&types).Error
	return types, err
}

// CreateReportType creates a new report type
func (s *PensionRegulatoryService) CreateReportType(rt *models.PensionReportType) error {
	return s.db.Create(rt).Error
}

// ==========================================
// REPORT GENERATION
// ==========================================

// GenerateRMDSReport generates Registration Member Data Submission report
func (s *PensionRegulatoryService) GenerateRMDSReport(reportingPeriod string) (*models.PensionRegulatoryReport, error) {
	// Get report type
	var reportType models.PensionReportType
	if err := s.db.Where("code = ?", "RMDS").First(&reportType).Error; err != nil {
		return nil, fmt.Errorf("RMDS report type not found, seed report types first")
	}

	// Create report record
	now := time.Now()
	report := &models.PensionRegulatoryReport{
		ReportTypeID:    reportType.ID,
		ReportingPeriod: reportingPeriod,
		Status:          "draft",
		DueDate:         now.AddDate(0, 0, reportType.DueDayOffset),
		FileFormat:      reportType.FileFormat,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.db.Create(report).Error; err != nil {
		return nil, err
	}

	// Generate RMDS data from contributors
	var contributors []models.PensionContributor
	s.db.Preload("Employer").Find(&contributors)

	for _, c := range contributors {
		employerCode := ""
		employerName := ""
		if c.Employer != nil {
			employerCode = c.Employer.EmployerCode
			employerName = c.Employer.Name
		}

		rmdsData := models.PensionRMDSData{
			ReportID:         report.ID,
			ContributorID:    c.ID,
			RSAPin:           c.PencomID, // Use PencomID instead of RSANumber
			FirstName:        c.FirstName,
			MiddleName:       "", // Model doesn't have MiddleName
			LastName:         c.LastName,
			DateOfBirth:      c.DateOfBirth,
			Gender:           "", // Model doesn't have Gender
			PhoneNumber:      "", // Model doesn't have PhoneNumber
			Email:            "", // Model doesn't have Email
			EmployerCode:     employerCode,
			EmployerName:     employerName,
			RegistrationDate: c.CreatedAt,
			Status:           "Active",
			CreatedAt:        now,
		}
		s.db.Create(&rmdsData)
	}

	return report, nil
}

// GenerateMPRReport generates Monthly Performance Report
func (s *PensionRegulatoryService) GenerateMPRReport(fundID uuid.UUID, reportingPeriod string) (*models.PensionRegulatoryReport, error) {
	// Get report type
	var reportType models.PensionReportType
	if err := s.db.Where("code = ?", "MPR").First(&reportType).Error; err != nil {
		return nil, fmt.Errorf("MPR report type not found, seed report types first")
	}

	// Get fund
	var fund models.PensionFund
	if err := s.db.First(&fund, "id = ?", fundID).Error; err != nil {
		return nil, fmt.Errorf("fund not found")
	}

	now := time.Now()
	report := &models.PensionRegulatoryReport{
		ReportTypeID:    reportType.ID,
		FundID:          &fundID,
		ReportingPeriod: reportingPeriod,
		Status:          "draft",
		DueDate:         now.AddDate(0, 0, reportType.DueDayOffset),
		FileFormat:      reportType.FileFormat,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.db.Create(report).Error; err != nil {
		return nil, err
	}

	// Generate MPR data (simplified - real implementation would aggregate from transactions)
	var fundType models.PensionFundType
	s.db.First(&fundType, "id = ?", fund.FundTypeID)

	mprData := models.PensionMPRData{
		ReportID:           report.ID,
		FundID:             fund.ID,
		FundName:           fund.Name,
		FundType:           fundType.Code,
		OpeningNAV:         0, // Would be calculated from valuations
		ClosingNAV:         0,
		TotalContributions: 0,
		TotalWithdrawals:   0,
		InvestmentIncome:   0,
		AdminFees:          0,
		CustodianFees:      0,
		ReturnRate:         0,
		YTDReturn:          0,
		TotalMembers:       0,
		ActiveMembers:      0,
		CreatedAt:          now,
	}
	s.db.Create(&mprData)

	return report, nil
}

// ==========================================
// FILE EXPORT
// ==========================================

// ExportReportToExcel exports a report to Excel format
func (s *PensionRegulatoryService) ExportReportToExcel(reportID uuid.UUID) ([]byte, error) {
	var report models.PensionRegulatoryReport
	if err := s.db.Preload("ReportType").First(&report, "id = ?", reportID).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer f.Close()

	// Set header style
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#1E40AF"}, Pattern: 1},
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
	})

	switch report.ReportType.Code {
	case "RMDS":
		return s.exportRMDSToExcel(f, report.ID, headerStyle)
	case "MPR":
		return s.exportMPRToExcel(f, report.ID, headerStyle)
	default:
		return nil, fmt.Errorf("unsupported report type: %s", report.ReportType.Code)
	}
}

func (s *PensionRegulatoryService) exportRMDSToExcel(f *excelize.File, reportID uuid.UUID, headerStyle int) ([]byte, error) {
	sheetName := "RMDS Data"
	f.SetSheetName("Sheet1", sheetName)

	// Headers
	headers := []string{"RSA PIN", "First Name", "Middle Name", "Last Name", "DOB", "Gender", "Phone", "Email", "Employer Code", "Employer Name", "Reg Date", "Status"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Data
	var data []models.PensionRMDSData
	s.db.Where("report_id = ?", reportID).Find(&data)

	for row, d := range data {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row+2), d.RSAPin)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row+2), d.FirstName)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row+2), d.MiddleName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row+2), d.LastName)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row+2), d.DateOfBirth.Format("2006-01-02"))
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row+2), d.Gender)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row+2), d.PhoneNumber)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row+2), d.Email)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row+2), d.EmployerCode)
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row+2), d.EmployerName)
		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row+2), d.RegistrationDate.Format("2006-01-02"))
		f.SetCellValue(sheetName, fmt.Sprintf("L%d", row+2), d.Status)
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (s *PensionRegulatoryService) exportMPRToExcel(f *excelize.File, reportID uuid.UUID, headerStyle int) ([]byte, error) {
	sheetName := "MPR Data"
	f.SetSheetName("Sheet1", sheetName)

	// Headers
	headers := []string{"Fund Name", "Fund Type", "Opening NAV", "Closing NAV", "Contributions", "Withdrawals", "Investment Income", "Admin Fees", "Custodian Fees", "Return Rate", "YTD Return", "Total Members", "Active Members"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Data
	var data []models.PensionMPRData
	s.db.Where("report_id = ?", reportID).Find(&data)

	for row, d := range data {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row+2), d.FundName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row+2), d.FundType)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row+2), d.OpeningNAV)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row+2), d.ClosingNAV)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row+2), d.TotalContributions)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row+2), d.TotalWithdrawals)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row+2), d.InvestmentIncome)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row+2), d.AdminFees)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row+2), d.CustodianFees)
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row+2), fmt.Sprintf("%.2f%%", d.ReturnRate*100))
		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row+2), fmt.Sprintf("%.2f%%", d.YTDReturn*100))
		f.SetCellValue(sheetName, fmt.Sprintf("L%d", row+2), d.TotalMembers)
		f.SetCellValue(sheetName, fmt.Sprintf("M%d", row+2), d.ActiveMembers)
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// ExportReportToXML exports a report to XML format (PenCom standard)
func (s *PensionRegulatoryService) ExportReportToXML(reportID uuid.UUID) ([]byte, error) {
	var report models.PensionRegulatoryReport
	if err := s.db.Preload("ReportType").First(&report, "id = ?", reportID).Error; err != nil {
		return nil, err
	}

	switch report.ReportType.Code {
	case "RMDS":
		var data []models.PensionRMDSData
		s.db.Where("report_id = ?", reportID).Find(&data)
		return xml.MarshalIndent(struct {
			XMLName xml.Name                 `xml:"RMDSReport"`
			Period  string                   `xml:"ReportingPeriod"`
			Records []models.PensionRMDSData `xml:"Records>Member"`
		}{Period: report.ReportingPeriod, Records: data}, "", "  ")
	default:
		return nil, fmt.Errorf("XML export not supported for: %s", report.ReportType.Code)
	}
}

// ==========================================
// REPORT STATUS MANAGEMENT
// ==========================================

// ValidateReport runs validation checks on a report
func (s *PensionRegulatoryService) ValidateReport(reportID uuid.UUID) ([]string, error) {
	var report models.PensionRegulatoryReport
	if err := s.db.First(&report, "id = ?", reportID).Error; err != nil {
		return nil, err
	}

	errors := []string{}

	// Example validation checks
	var rmdsCount int64
	s.db.Model(&models.PensionRMDSData{}).Where("report_id = ?", reportID).Count(&rmdsCount)
	if rmdsCount == 0 {
		errors = append(errors, "Report contains no data records")
	}

	// Update report status
	if len(errors) == 0 {
		report.Status = "validated"
	} else {
		report.Status = "validation_failed"
	}
	s.db.Save(&report)

	return errors, nil
}

// SubmitReport marks a report as submitted
func (s *PensionRegulatoryService) SubmitReport(reportID uuid.UUID, userID uuid.UUID) error {
	now := time.Now()
	return s.db.Model(&models.PensionRegulatoryReport{}).
		Where("id = ? AND status = ?", reportID, "validated").
		Updates(map[string]interface{}{
			"status":       "submitted",
			"submitted_by": userID,
			"submitted_at": now,
			"updated_at":   now,
		}).Error
}

// GetReports returns all reports with optional filters
func (s *PensionRegulatoryService) GetReports(status string, reportTypeCode string) ([]models.PensionRegulatoryReport, error) {
	query := s.db.Preload("ReportType").Preload("Fund").Order("created_at DESC")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if reportTypeCode != "" {
		var rt models.PensionReportType
		if err := s.db.Where("code = ?", reportTypeCode).First(&rt).Error; err == nil {
			query = query.Where("report_type_id = ?", rt.ID)
		}
	}

	var reports []models.PensionRegulatoryReport
	err := query.Find(&reports).Error
	return reports, err
}
