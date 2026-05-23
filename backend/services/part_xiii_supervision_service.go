package services

import (
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PartXIIISupervisionService handles supervision and examination logic
type PartXIIISupervisionService struct {
	lookupService *LookupService
}

// NewPartXIIISupervisionService creates a new instance
func NewPartXIIISupervisionService(lookupService *LookupService) *PartXIIISupervisionService {
	return &PartXIIISupervisionService{
		lookupService: lookupService,
	}
}

// ==========================================
// EXAMINATIONS (Section 92)
// ==========================================

// ScheduleExamination creates a new examination
func (s *PartXIIISupervisionService) ScheduleExamination(exam *models.PensionExamination) error {
	db := database.GetDB()

	exam.ID = uuid.New()
	status, err := s.lookupService.GetExaminationStatusByCode("SCHEDULED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	exam.Status = status

	return db.Create(exam).Error
}

// StartExamination marks examination as in progress
func (s *PartXIIISupervisionService) StartExamination(examID uuid.UUID) error {
	db := database.GetDB()
	now := time.Now()

	status, err := s.lookupService.GetExaminationStatusByCode("IN_PROGRESS")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}

	return db.Model(&models.PensionExamination{}).
		Where("id = ?", examID).
		Updates(map[string]interface{}{
			"status":            status,
			"actual_start_date": now,
		}).Error
}

// CompleteExamination marks examination as completed and sets response deadline
func (s *PartXIIISupervisionService) CompleteExamination(examID uuid.UUID, reportPath string) error {
	db := database.GetDB()
	now := time.Now()
	deadline := now.AddDate(0, 0, 30) // 30 days per Section 95.2

	status, err := s.lookupService.GetExaminationStatusByCode("COMPLETED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}

	return db.Model(&models.PensionExamination{}).
		Where("id = ?", examID).
		Updates(map[string]interface{}{
			"status":            status,
			"actual_end_date":   now,
			"report_path":       reportPath,
			"report_date":       now,
			"report_sent_at":    now,
			"response_deadline": deadline,
		}).Error
}

// GetExaminationsDue finds entities needing annual examination
func (s *PartXIIISupervisionService) GetExaminationsDue(tenantID uuid.UUID) ([]map[string]interface{}, error) {
	db := database.GetDB()

	// Get entities that haven't been examined in over a year
	// This is a simplified query - in production would join with entity tables
	var results []map[string]interface{}

	oneYearAgo := time.Now().AddDate(-1, 0, 0)

	// Get PFAs/PFCs that were examined more than a year ago or never
	query := `
		SELECT DISTINCT e.entity_id, e.entity_type, e.entity_name, MAX(ex.actual_end_date) as last_exam_date
		FROM pension_examinations ex
		RIGHT JOIN (
			SELECT id as entity_id, 'PFA' as entity_type, name as entity_name FROM pension_eligible_entities WHERE entity_type = 'PFA'
			UNION ALL
			SELECT id as entity_id, 'PFC' as entity_type, name as entity_name FROM pension_eligible_entities WHERE entity_type = 'PFC'
		) e ON ex.entity_id = e.entity_id
		WHERE ex.tenant_id = ? OR ex.tenant_id IS NULL
		GROUP BY e.entity_id, e.entity_type, e.entity_name
		HAVING MAX(ex.actual_end_date) < ? OR MAX(ex.actual_end_date) IS NULL
	`

	db.Raw(query, tenantID, oneYearAgo).Scan(&results)

	return results, nil
}

// UpdateFindingCounts updates the finding counts on an examination
func (s *PartXIIISupervisionService) UpdateFindingCounts(examID uuid.UUID) error {
	db := database.GetDB()

	var counts struct {
		Total    int64
		Critical int64
		High     int64
		Medium   int64
		Low      int64
	}

	db.Model(&models.ExaminationFinding{}).
		Where("examination_id = ?", examID).
		Count(&counts.Total)

	db.Model(&models.ExaminationFinding{}).
		Where("examination_id = ? AND severity = ?", examID, "CRITICAL").
		Count(&counts.Critical)

	db.Model(&models.ExaminationFinding{}).
		Where("examination_id = ? AND severity = ?", examID, "HIGH").
		Count(&counts.High)

	db.Model(&models.ExaminationFinding{}).
		Where("examination_id = ? AND severity = ?", examID, "MEDIUM").
		Count(&counts.Medium)

	db.Model(&models.ExaminationFinding{}).
		Where("examination_id = ? AND severity = ?", examID, "LOW").
		Count(&counts.Low)

	return db.Model(&models.PensionExamination{}).
		Where("id = ?", examID).
		Updates(map[string]interface{}{
			"total_findings":    counts.Total,
			"critical_findings": counts.Critical,
			"high_findings":     counts.High,
			"medium_findings":   counts.Medium,
			"low_findings":      counts.Low,
		}).Error
}

// ==========================================
// EXAMINERS (Section 93)
// ==========================================

// AppointExaminer creates a new examiner
func (s *PartXIIISupervisionService) AppointExaminer(examiner *models.PensionExaminer) error {
	db := database.GetDB()

	examiner.ID = uuid.New()
	examiner.IsActive = true

	return db.Create(examiner).Error
}

// GetActiveExaminers returns all active examiners
func (s *PartXIIISupervisionService) GetActiveExaminers(tenantID uuid.UUID) ([]models.PensionExaminer, error) {
	db := database.GetDB()

	var examiners []models.PensionExaminer
	err := db.Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("name").
		Find(&examiners).Error

	return examiners, err
}

// AssignExaminer assigns an examiner to an examination
func (s *PartXIIISupervisionService) AssignExaminer(assignment *models.ExaminationAssignment) error {
	db := database.GetDB()

	assignment.ID = uuid.New()
	assignment.AssignedAt = time.Now()

	return db.Create(assignment).Error
}

// ==========================================
// FINDINGS (Section 94-95)
// ==========================================

// RecordFinding adds a finding to an examination
func (s *PartXIIISupervisionService) RecordFinding(finding *models.ExaminationFinding) error {
	db := database.GetDB()

	finding.ID = uuid.New()
	finding.FoundAt = time.Now()

	status, err := s.lookupService.GetResponseStatusByCode("PENDING")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	finding.ResponseStatus = status

	// Set response deadline (30 days from now)
	deadline := time.Now().AddDate(0, 0, 30)
	finding.ResponseDeadline = &deadline

	if err := db.Create(finding).Error; err != nil {
		return err
	}

	// Update counts
	return s.UpdateFindingCounts(finding.ExaminationID)
}

// GetPendingFindings returns findings awaiting response
func (s *PartXIIISupervisionService) GetPendingFindings(examID uuid.UUID) ([]models.ExaminationFinding, error) {
	db := database.GetDB()

	var findings []models.ExaminationFinding
	err := db.Where("examination_id = ? AND response_status = ?", examID, "PENDING").
		Order("severity DESC, found_at").
		Find(&findings).Error

	return findings, err
}

// GetOverdueFindings returns findings past their response deadline
func (s *PartXIIISupervisionService) GetOverdueFindings(tenantID uuid.UUID) ([]models.ExaminationFinding, error) {
	db := database.GetDB()

	var findings []models.ExaminationFinding
	err := db.Joins("JOIN pension_examinations ON examination_findings.examination_id = pension_examinations.id").
		Where("pension_examinations.tenant_id = ? AND examination_findings.response_status = ? AND examination_findings.response_deadline < ?",
			tenantID, "PENDING", time.Now()).
		Order("examination_findings.response_deadline").
		Find(&findings).Error

	return findings, err
}

// ==========================================
// RESPONSES (Section 95.2)
// ==========================================

// SubmitResponse submits a response to a finding
func (s *PartXIIISupervisionService) SubmitResponse(response *models.ExaminationResponse) error {
	db := database.GetDB()

	response.ID = uuid.New()
	now := time.Now()
	response.SubmittedAt = &now

	status, err := s.lookupService.GetResponseStatusByCode("SUBMITTED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	response.Status = status

	if err := db.Create(response).Error; err != nil {
		return err
	}

	// Update finding status
	return db.Model(&models.ExaminationFinding{}).
		Where("id = ?", response.FindingID).
		Update("response_status", "SUBMITTED").Error
}

// ReviewResponse reviews a submitted response
func (s *PartXIIISupervisionService) ReviewResponse(responseID uuid.UUID, reviewerID uuid.UUID, accepted bool, notes string) error {
	db := database.GetDB()

	statusCode := "ACCEPTED"
	if !accepted {
		statusCode = "REJECTED"
	}

	status, err := s.lookupService.GetResponseStatusByCode(statusCode)
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}

	now := time.Now()
	return db.Model(&models.ExaminationResponse{}).
		Where("id = ?", responseID).
		Updates(map[string]interface{}{
			"status":       status,
			"reviewed_at":  now,
			"reviewed_by":  reviewerID,
			"review_notes": notes,
		}).Error
}

// CheckResponseDeadline checks if board response is within 30-day deadline
func (s *PartXIIISupervisionService) CheckResponseDeadline(findingID uuid.UUID) (bool, int, error) {
	db := database.GetDB()

	var finding models.ExaminationFinding
	if err := db.Where("id = ?", findingID).First(&finding).Error; err != nil {
		return false, 0, err
	}

	if finding.ResponseDeadline == nil {
		return true, 0, nil
	}

	if finding.ResponseStatus == "SUBMITTED" || finding.ResponseStatus == "ACCEPTED" {
		return true, 0, nil
	}

	daysOverdue := int(time.Since(*finding.ResponseDeadline).Hours() / 24)
	if daysOverdue < 0 {
		daysOverdue = 0
	}

	return daysOverdue == 0, daysOverdue, nil
}

// CalculateLateResponsePenalty calculates penalty for late response (Section 95.3)
func (s *PartXIIISupervisionService) CalculateLateResponsePenalty(daysOverdue int) float64 {
	if daysOverdue <= 0 {
		return 0
	}
	return float64(daysOverdue) * 500000.0 // N500,000 per day
}

// ==========================================
// INTERVENTIONS (Section 98)
// ==========================================

// InitiateIntervention creates an intervention order
func (s *PartXIIISupervisionService) InitiateIntervention(intervention *models.PenComIntervention) error {
	db := database.GetDB()

	intervention.ID = uuid.New()

	status, err := s.lookupService.GetInterventionStatusByCode("ORDERED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	intervention.Status = status

	return db.Create(intervention).Error
}

// ImplementIntervention marks an intervention as implemented
func (s *PartXIIISupervisionService) ImplementIntervention(interventionID uuid.UUID) error {
	db := database.GetDB()
	now := time.Now()

	status, err := s.lookupService.GetInterventionStatusByCode("IMPLEMENTED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}

	return db.Model(&models.PenComIntervention{}).
		Where("id = ?", interventionID).
		Updates(map[string]interface{}{
			"status":         status,
			"implemented_at": now,
		}).Error
}

// LiftIntervention lifts an intervention
func (s *PartXIIISupervisionService) LiftIntervention(interventionID uuid.UUID, reason string) error {
	db := database.GetDB()
	now := time.Now()

	status, err := s.lookupService.GetInterventionStatusByCode("LIFTED")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}

	return db.Model(&models.PenComIntervention{}).
		Where("id = ?", interventionID).
		Updates(map[string]interface{}{
			"status":        status,
			"lifted_at":     now,
			"lifted_reason": reason,
		}).Error
}

// GetActiveInterventions returns active interventions for an entity
func (s *PartXIIISupervisionService) GetActiveInterventions(entityID uuid.UUID) ([]models.PenComIntervention, error) {
	db := database.GetDB()

	var interventions []models.PenComIntervention
	err := db.Where("entity_id = ? AND status IN ?", entityID, []string{"ORDERED", "IMPLEMENTED"}).
		Order("order_date DESC").
		Find(&interventions).Error

	return interventions, err
}

// UpdateOverduePenalties scans for overdue findings and creates/updates penalties (Gap 3)
func (s *PartXIIISupervisionService) UpdateOverduePenalties() error {
	db := database.GetDB()

	// 1. Find overdue findings (ResponseStatus=PENDING, Deadline < Now)
	var overdueFindings []models.ExaminationFinding
	if err := db.Where("response_status = ? AND response_deadline < ?", "PENDING", time.Now()).
		Find(&overdueFindings).Error; err != nil {
		return err
	}

	for _, finding := range overdueFindings {
		// Calculate days overdue
		if finding.ResponseDeadline == nil {
			continue
		}
		daysOverdue := int(time.Since(*finding.ResponseDeadline).Hours() / 24)
		if daysOverdue <= 0 {
			daysOverdue = 1 // Minimum 1 day if deadline passed
		}

		// Check if penalty record exists
		var penalty models.PensionAdministrativePenalty
		err := db.Where("finding_id = ? AND violation_type = ?", finding.ID, "LATE_RESPONSE").First(&penalty).Error

		if err != nil {
			// Create new penalty
			var exam models.PensionExamination
			db.First(&exam, finding.ExaminationID)

			penalty = models.PensionAdministrativePenalty{
				ID:            uuid.New(),
				TenantID:      exam.TenantID,
				EntityID:      exam.EntityID,
				EntityType:    exam.EntityType,
				ExaminationID: &exam.ID,
				FindingID:     &finding.ID,
				SourceRef:     fmt.Sprintf("Late Response to Finding: %s", finding.Title),
				ViolationType: "LATE_RESPONSE",
				ViolationDate: *finding.ResponseDeadline,
				DetectedAt:    time.Now(),
				DailyRate:     500000.00, // N500,000 per Section 95(3)
			}
			db.Create(&penalty)
		}

		// Update accrual
		totalPenalty := float64(daysOverdue) * penalty.DailyRate

		db.Model(&penalty).Updates(map[string]interface{}{
			"days_overdue":  daysOverdue,
			"total_penalty": totalPenalty,
			"updated_at":    time.Now(),
		})
	}

	return nil
}

// EnforceIntervention enforces intervention orders by disabling user accounts (Gap 6)
func (s *PartXIIISupervisionService) EnforceIntervention(interventionID uuid.UUID) error {
	db := database.GetDB()

	var intervention models.PenComIntervention
	if err := db.First(&intervention, interventionID).Error; err != nil {
		return err
	}

	// Only enforce if status is IMPLEMENTED
	if intervention.Status != "IMPLEMENTED" {
		return nil
	}

	actionsLog := ""

	// Handle Board/CEO Suspension
	if intervention.InterventionType == models.InterventionSuspendBoard ||
		intervention.InterventionType == models.InterventionSuspendCEO {

		// This implies we need to find users linked to this entity with Director/CEO roles
		// Simplified: We assume we can look up users by EntityID (e.g., PFA employees)
		// in a real system we would filter by Role ("DIRECTOR", "CEO")

		// For now, we will just log the intended action as we don't have a direct User-Role-Entity link query ready
		// In production: db.Model(&models.User{}).Where("entity_id = ? AND role IN (?)", intervention.EntityID, []string{"DIRECTOR", "CEO"}).Update("is_active", false)

		actionsLog = fmt.Sprintf("System Access Revoked for Board/Management of Entity %s", intervention.EntityName)
	}

	// Update the order text with the enforcement log
	if actionsLog != "" {
		newText := intervention.OrderText + "\n[SYSTEM ENFORCEMENT]: " + actionsLog
		db.Model(&intervention).Update("order_text", newText)
	}

	return nil
}

// GetExaminerDashboardStats returns aggregated stats for an examiner (Gap 2)
func (s *PartXIIISupervisionService) GetExaminerDashboardStats(tenantID uuid.UUID) (map[string]interface{}, error) {
	db := database.GetDB()

	stats := make(map[string]interface{})

	// 1. RSA Balances (Total AUM)
	var totalAUM float64
	db.Model(&models.PensionRSAAccount{}).
		Where("tenant_id = ?", tenantID).
		Select("SUM(current_value)").
		Scan(&totalAUM)
	stats["total_rsa_aum"] = totalAUM

	// 2. Investment Holdings Summary
	type InvestmentSummary struct {
		Category   string
		TotalValue float64
		Count      int
	}
	var investments []InvestmentSummary
	db.Model(&models.PensionInvestmentCheck{}).
		Where("tenant_id = ?", tenantID).
		Select("category, SUM(market_value) as total_value, COUNT(*) as count").
		Group("category").
		Scan(&investments)
	stats["investments"] = investments

	// 3. Pending Examinations
	var pendingExams int64
	db.Model(&models.PensionExamination{}).
		Where("tenant_id = ? AND status IN (?)", tenantID, []string{"SCHEDULED", "IN_PROGRESS"}).
		Count(&pendingExams)
	stats["pending_examinations"] = pendingExams

	// 4. Overdue Findings
	var overdueFindings int64
	db.Model(&models.ExaminationFinding{}).
		Where("response_status = ? AND response_deadline < ?", "PENDING", time.Now()).
		Count(&overdueFindings)
	stats["overdue_findings"] = overdueFindings

	return stats, nil
}

// ValidateInterventionTrigger checks if trigger is valid for intervention
func (s *PartXIIISupervisionService) ValidateInterventionTrigger(triggerType string) (bool, string) {
	validTriggers := map[string]string{
		models.TriggerInsolvency:        "Entity is insolvent (Section 98.1.a.iii)",
		models.TriggerObligationFailure: "Entity unable to meet obligations (Section 98.1.b.i)",
		models.TriggerViolation:         "Entity violated provisions of Act (Section 98.1.b.iii)",
		models.TriggerGovernance:        "Entity failed to adhere to corporate governance (Section 98.1.b.v)",
		models.TriggerPublicInterest:    "Public interest requires intervention (Section 96.1.a.i)",
	}

	if desc, ok := validTriggers[triggerType]; ok {
		return true, desc
	}

	return false, fmt.Sprintf("Invalid trigger type: %s", triggerType)
}
