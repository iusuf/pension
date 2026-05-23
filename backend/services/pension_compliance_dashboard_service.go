package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionComplianceDashboardService struct{}

func NewPensionComplianceDashboardService() *PensionComplianceDashboardService {
	return &PensionComplianceDashboardService{}
}

// ComplianceSummary for dashboard KPIs
type ComplianceSummary struct {
	TotalFunds          int     `json:"total_funds"`
	CompliantFunds      int     `json:"compliant_funds"`
	BreachedFunds       int     `json:"breached_funds"`
	OpenViolations      int     `json:"open_violations"`
	RebalancingCount    int     `json:"rebalancing_count"`
	ResolvedThisMonth   int     `json:"resolved_this_month"`
	PendingPencomReport int     `json:"pending_pencom_report"`
	OverdueViolations   int     `json:"overdue_violations"`
	TotalLossAmount     float64 `json:"total_loss_amount"`
}

// GetComplianceSummary returns dashboard KPIs
func (s *PensionComplianceDashboardService) GetComplianceSummary(tenantID uuid.UUID) (ComplianceSummary, error) {
	var result ComplianceSummary

	// Count total funds (filtered by tenant)
	var fundCount int64
	database.DB.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Count(&fundCount)
	result.TotalFunds = int(fundCount)

	// Get fund IDs for this tenant to filter violations
	var fundIDs []uuid.UUID
	database.DB.Model(&models.PensionFund{}).Where("tenant_id = ?", tenantID).Pluck("id", &fundIDs)

	if len(fundIDs) == 0 {
		return result, nil
	}

	// Count open violations (filtered by tenant funds)
	var openCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status = 'OPEN'", fundIDs).Count(&openCount)
	result.OpenViolations = int(openCount)

	// Count rebalancing
	var rebalancingCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status = 'REBALANCING'", fundIDs).Count(&rebalancingCount)
	result.RebalancingCount = int(rebalancingCount)

	// Count resolved this month
	startOfMonth := time.Now().AddDate(0, 0, -time.Now().Day()+1).Truncate(24 * time.Hour)
	var resolvedCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status = 'RESOLVED' AND updated_at >= ?", fundIDs, startOfMonth).
		Count(&resolvedCount)
	result.ResolvedThisMonth = int(resolvedCount)

	// Count pending PenCom reports
	var pendingReportCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status != 'RESOLVED' AND reported_to_pencom = false", fundIDs).
		Count(&pendingReportCount)
	result.PendingPencomReport = int(pendingReportCount)

	// Count overdue violations
	var overdueCount int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status != 'RESOLVED' AND deadline_date < ?", fundIDs, time.Now()).
		Count(&overdueCount)
	result.OverdueViolations = int(overdueCount)

	// Sum loss amounts
	type LossSum struct {
		Total float64
	}
	var lossSum LossSum
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status != 'RESOLVED'", fundIDs).
		Select("COALESCE(SUM(loss_amount), 0) as total").
		Scan(&lossSum)
	result.TotalLossAmount = lossSum.Total

	// Calculate compliant vs breached funds
	var fundsWithViolations int64
	database.DB.Model(&models.PensionLimitViolation{}).
		Where("fund_id IN ? AND status != 'RESOLVED'", fundIDs).
		Distinct("fund_id").
		Count(&fundsWithViolations)
	result.BreachedFunds = int(fundsWithViolations)
	result.CompliantFunds = result.TotalFunds - result.BreachedFunds

	return result, nil
}

// ViolationListItem for dashboard table
type ViolationListItem struct {
	ID             uuid.UUID `json:"id"`
	FundID         uuid.UUID `json:"fund_id"`
	FundName       string    `json:"fund_name"`
	AssetClassName string    `json:"asset_class_name"`
	ViolationType  string    `json:"violation_type"`
	ViolationDate  string    `json:"violation_date"`
	DeadlineDate   *string   `json:"deadline_date"`
	DaysRemaining  *int      `json:"days_remaining"`
	Status         string    `json:"status"`
	LossAmount     float64   `json:"loss_amount"`
	ReportedPencom bool      `json:"reported_to_pencom"`
	IsOverdue      bool      `json:"is_overdue"`
}

// ViolationListResponse for paginated list
type ViolationListResponse struct {
	Data       []ViolationListItem `json:"data"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalPages int                 `json:"total_pages"`
}

// GetViolations returns paginated list of violations
func (s *PensionComplianceDashboardService) GetViolations(tenantID uuid.UUID, status string, page, pageSize int) (ViolationListResponse, error) {
	var result ViolationListResponse
	result.Page = page
	result.PageSize = pageSize

	query := database.DB.Model(&models.PensionLimitViolation{}).
		Preload("Fund").Preload("AssetClass")

	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	// Count total
	query.Count(&result.Total)

	// Calculate pages
	if result.Total > 0 {
		result.TotalPages = int((result.Total + int64(pageSize) - 1) / int64(pageSize))
	}

	// Fetch with pagination
	offset := (page - 1) * pageSize
	var violations []models.PensionLimitViolation
	if err := query.Order("violation_date DESC").Offset(offset).Limit(pageSize).Find(&violations).Error; err != nil {
		return result, err
	}

	// Map to DTOs
	now := time.Now()
	for _, v := range violations {
		item := ViolationListItem{
			ID:             v.ID,
			FundID:         v.FundID,
			FundName:       v.Fund.Name,
			ViolationType:  v.ViolationType,
			ViolationDate:  v.ViolationDate.Format("2006-01-02"),
			Status:         v.Status,
			LossAmount:     v.LossAmount,
			ReportedPencom: v.ReportedToPencom,
		}

		if v.AssetClass != nil {
			item.AssetClassName = v.AssetClass.Name
		}

		if v.DeadlineDate != nil {
			dateStr := v.DeadlineDate.Format("2006-01-02")
			item.DeadlineDate = &dateStr
			daysRemaining := int(v.DeadlineDate.Sub(now).Hours() / 24)
			item.DaysRemaining = &daysRemaining
			item.IsOverdue = now.After(*v.DeadlineDate) && v.Status != "RESOLVED"
		}

		result.Data = append(result.Data, item)
	}

	return result, nil
}

// UpdateViolationStatus changes status of a violation
func (s *PensionComplianceDashboardService) UpdateViolationStatus(violationID uuid.UUID, newStatus string) error {
	return database.DB.Model(&models.PensionLimitViolation{}).
		Where("id = ?", violationID).
		Update("status", newStatus).Error
}

// ReportToPencom marks violation as reported
func (s *PensionComplianceDashboardService) ReportToPencom(violationID uuid.UUID) error {
	return database.DB.Model(&models.PensionLimitViolation{}).
		Where("id = ?", violationID).
		Update("reported_to_pencom", true).Error
}

// ResolveViolation marks violation as resolved
func (s *PensionComplianceDashboardService) ResolveViolation(violationID uuid.UUID) error {
	return database.DB.Model(&models.PensionLimitViolation{}).
		Where("id = ?", violationID).
		Updates(map[string]interface{}{
			"status":     "RESOLVED",
			"updated_at": time.Now(),
		}).Error
}
