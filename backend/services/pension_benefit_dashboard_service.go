package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionBenefitDashboardService struct{}

func NewPensionBenefitDashboardService() *PensionBenefitDashboardService {
	return &PensionBenefitDashboardService{}
}

// BenefitSummary for dashboard KPIs
type BenefitSummary struct {
	TotalApplications    int     `json:"total_applications"`
	PendingApplications  int     `json:"pending_applications"`
	ApprovedApplications int     `json:"approved_applications"`
	RejectedApplications int     `json:"rejected_applications"`
	PaidApplications     int     `json:"paid_applications"`
	TotalPaidAmount      float64 `json:"total_paid_amount"`
	AvgProcessingDays    float64 `json:"avg_processing_days"`
}

// GetBenefitSummary returns dashboard KPIs
func (s *PensionBenefitDashboardService) GetBenefitSummary(tenantID uuid.UUID) (BenefitSummary, error) {
	var result BenefitSummary

	// Get contributor IDs for this tenant to filter applications
	var contributorIDs []uuid.UUID
	database.DB.Model(&models.PensionContributor{}).Where("tenant_id = ?", tenantID).Pluck("id", &contributorIDs)

	if len(contributorIDs) == 0 {
		return result, nil
	}

	// Count total applications (filtered by tenant contributors)
	var totalCount int64
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ?", contributorIDs).Count(&totalCount)
	result.TotalApplications = int(totalCount)

	// Count by status
	var pendingCount int64
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ? AND status = 'SUBMITTED'", contributorIDs).Count(&pendingCount)
	result.PendingApplications = int(pendingCount)

	var approvedCount int64
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ? AND status = 'APPROVED'", contributorIDs).Count(&approvedCount)
	result.ApprovedApplications = int(approvedCount)

	var rejectedCount int64
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ? AND status = 'REJECTED'", contributorIDs).Count(&rejectedCount)
	result.RejectedApplications = int(rejectedCount)

	var paidCount int64
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ? AND status = 'PAID'", contributorIDs).Count(&paidCount)
	result.PaidApplications = int(paidCount)

	// Sum total paid amount
	type PaidSum struct {
		Total float64
	}
	var paidSum PaidSum
	database.DB.Model(&models.PensionBenefitApplication{}).
		Where("contributor_id IN ? AND status = 'PAID'", contributorIDs).
		Select("COALESCE(SUM(computed_lump_sum), 0) as total").
		Scan(&paidSum)
	result.TotalPaidAmount = paidSum.Total

	return result, nil
}

// BenefitApplicationItem for dashboard table
type BenefitApplicationItem struct {
	ID                  uuid.UUID `json:"id"`
	ContributorID       uuid.UUID `json:"contributor_id"`
	ContributorName     string    `json:"contributor_name"`
	ContributorPencom   string    `json:"contributor_pencom"`
	Type                string    `json:"type"`
	Status              string    `json:"status"`
	FinalSalary         float64   `json:"final_salary"`
	RSABalance          float64   `json:"rsa_balance"`
	ComputedLumpSum     float64   `json:"computed_lump_sum"`
	ComputedMonthlyDraw float64   `json:"computed_monthly_draw"`
	CreatedAt           string    `json:"created_at"`
	ApprovalDate        *string   `json:"approval_date"`
	PayoutDate          *string   `json:"payout_date"`
	DaysInQueue         int       `json:"days_in_queue"`
}

// BenefitApplicationListResponse for paginated list
type BenefitApplicationListResponse struct {
	Data       []BenefitApplicationItem `json:"data"`
	Total      int64                    `json:"total"`
	Page       int                      `json:"page"`
	PageSize   int                      `json:"page_size"`
	TotalPages int                      `json:"total_pages"`
}

// GetApplications returns paginated list of applications
func (s *PensionBenefitDashboardService) GetApplications(status string, appType string, page, pageSize int) (BenefitApplicationListResponse, error) {
	var result BenefitApplicationListResponse
	result.Page = page
	result.PageSize = pageSize

	query := database.DB.Model(&models.PensionBenefitApplication{}).Preload("Contributor")

	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if appType != "" && appType != "all" {
		query = query.Where("type = ?", appType)
	}

	// Count total
	query.Count(&result.Total)

	// Calculate pages
	if result.Total > 0 {
		result.TotalPages = int((result.Total + int64(pageSize) - 1) / int64(pageSize))
	}

	// Fetch with pagination
	offset := (page - 1) * pageSize
	var applications []models.PensionBenefitApplication
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&applications).Error; err != nil {
		return result, err
	}

	// Map to DTOs
	now := time.Now()
	for _, a := range applications {
		item := BenefitApplicationItem{
			ID:                  a.ID,
			ContributorID:       a.ContributorID,
			Type:                a.Type,
			Status:              a.Status,
			FinalSalary:         a.FinalSalary,
			RSABalance:          a.RSABalance,
			ComputedLumpSum:     a.ComputedLumpSum,
			ComputedMonthlyDraw: a.ComputedMonthlyDraw,
			CreatedAt:           a.CreatedAt.Format("2006-01-02"),
			DaysInQueue:         int(now.Sub(a.CreatedAt).Hours() / 24),
		}

		// Get contributor details
		item.ContributorName = a.Contributor.FirstName + " " + a.Contributor.LastName
		item.ContributorPencom = a.Contributor.PencomID

		if a.ApprovalDate != nil {
			dateStr := a.ApprovalDate.Format("2006-01-02")
			item.ApprovalDate = &dateStr
		}
		if a.PayoutDate != nil {
			dateStr := a.PayoutDate.Format("2006-01-02")
			item.PayoutDate = &dateStr
		}

		result.Data = append(result.Data, item)
	}

	return result, nil
}

// ApproveApplication changes status to APPROVED
func (s *PensionBenefitDashboardService) ApproveApplication(applicationID uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&models.PensionBenefitApplication{}).
		Where("id = ?", applicationID).
		Updates(map[string]interface{}{
			"status":        "APPROVED",
			"approval_date": now,
		}).Error
}

// RejectApplication changes status to REJECTED
func (s *PensionBenefitDashboardService) RejectApplication(applicationID uuid.UUID) error {
	return database.DB.Model(&models.PensionBenefitApplication{}).
		Where("id = ?", applicationID).
		Update("status", "REJECTED").Error
}

// MarkAsPaid changes status to PAID
func (s *PensionBenefitDashboardService) MarkAsPaid(applicationID uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&models.PensionBenefitApplication{}).
		Where("id = ?", applicationID).
		Updates(map[string]interface{}{
			"status":      "PAID",
			"payout_date": now,
		}).Error
}

// GetApplicationByID returns a single application
func (s *PensionBenefitDashboardService) GetApplicationByID(applicationID uuid.UUID) (*models.PensionBenefitApplication, error) {
	var app models.PensionBenefitApplication
	if err := database.DB.Preload("Contributor").First(&app, applicationID).Error; err != nil {
		return nil, err
	}
	return &app, nil
}
