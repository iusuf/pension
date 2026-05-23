package services

import (
	"context"
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/open-policy-agent/opa/v1/rego"
	"gorm.io/gorm"
)

// PartXVService handles miscellaneous provisions (Disputes, Confidentiality)
type PartXVService struct {
	lookupService *LookupService
}

// NewPartXVService creates a new instance
func NewPartXVService(lookupService *LookupService) *PartXVService {
	return &PartXVService{
		lookupService: lookupService,
	}
}

// ==========================================
// DISPUTE RESOLUTION (Sections 106-107)
// ==========================================

// FileDispute creates a new dispute
func (s *PartXVService) FileDispute(dispute *models.PensionDispute) error {
	db := database.GetDB()

	dispute.ID = uuid.New()

	status, err := s.lookupService.GetDisputeStatusByCode("PENDING")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	dispute.Status = status
	dispute.FiledDate = time.Now()

	return db.Create(dispute).Error
}

// ReviewDispute updates a dispute with Commission's review decision
func (s *PartXVService) ReviewDispute(disputeID uuid.UUID, reviewerID uuid.UUID, decision string, resolutionType string) error {
	db := database.GetDB()
	now := time.Now()

	updates := map[string]interface{}{
		"status":          "RESOLVED",
		"review_date":     now,
		"reviewed_by":     reviewerID,
		"review_decision": decision,
		"resolution_date": now,
		"resolution_type": resolutionType,
	}

	return db.Model(&models.PensionDispute{}).
		Where("id = ?", disputeID).
		Updates(updates).Error
}

// EscalateToArbitration escalates a dispute to arbitration
func (s *PartXVService) EscalateToArbitration(arbitration *models.ArbitrationCase) error {
	db := database.GetDB()

	arbitration.ID = uuid.New()
	arbitration.ReferredDate = time.Now()

	status, err := s.lookupService.GetDisputeStatusByCode("ONGOING")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	arbitration.Status = status

	return db.Transaction(func(tx *gorm.DB) error {
		// Create arbitration record
		if err := tx.Create(arbitration).Error; err != nil {
			return err
		}

		// Update dispute status
		if err := tx.Model(&models.PensionDispute{}).
			Where("id = ?", arbitration.DisputeID).
			Update("status", "ESCALATED").Error; err != nil {
			return err
		}

		return nil
	})
}

// GetDisputes returns disputes for a tenant
func (s *PartXVService) GetDisputes(tenantID uuid.UUID) ([]models.PensionDispute, error) {
	db := database.GetDB()
	var disputes []models.PensionDispute
	err := db.Where("tenant_id = ?", tenantID).
		Order("filed_date DESC").
		Preload("Arbitration").
		Find(&disputes).Error
	return disputes, err
}

// ==========================================
// CONFIDENTIALITY (Section 113)
// ==========================================

// ReportConfidentialityViolation logs a violation and assesses penalty
func (s *PartXVService) ReportConfidentialityViolation(violation *models.ConfidentialityViolation) error {
	db := database.GetDB()
	ctx := context.Background()

	violation.ID = uuid.New()

	status, err := s.lookupService.GetViolationStatusByCode("INVESTIGATION")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	violation.Status = status

	// Validate violation using OPA
	input := map[string]interface{}{
		"unauthorized_disclosure": true,
		"disclosure_purpose":      "UNAUTHORIZED", // Default, could be parameterized
	}
	if violation.WasLegalRequirement {
		input["disclosure_purpose"] = "COURT_ORDER"
	}

	// Check policy
	query, err := rego.New(
		rego.Query("data.pra_part_xv.confidentiality_penalty"),
		rego.Load([]string{"policies/pra_part_xv.rego"}, nil),
	).PrepareForEval(ctx)

	if err == nil {
		rs, err := query.Eval(ctx, rego.EvalInput(input))
		if err == nil && len(rs) > 0 && len(rs[0].Expressions) > 0 {
			results := rs[0].Expressions[0].Value.([]interface{})
			if len(results) > 0 {
				resultMap := results[0].(map[string]interface{})
				violation.PenaltyAmount = resultMap["amount"].(float64)
				violation.ImprisonmentTerm = resultMap["imprisonment"].(string)

				confirmedStatus, err := s.lookupService.GetViolationStatusByCode("CONFIRMED")
				if err == nil {
					violation.Status = confirmedStatus // Automated confirmation if policy matches
				}
			}
		}
	}

	return db.Create(violation).Error
}

// ==========================================
// ASSET PROTECTION (Section 116)
// ==========================================

// IsAssetProtected checks if an asset is protected from garnishee proceedings
func (s *PartXVService) IsAssetProtected(assetType string) (bool, error) {
	ctx := context.Background()

	input := map[string]interface{}{
		"asset_type": assetType,
	}

	query, err := rego.New(
		rego.Query("data.pra_part_xv.is_asset_protected"),
		rego.Load([]string{"policies/pra_part_xv.rego"}, nil),
	).PrepareForEval(ctx)

	if err != nil {
		return false, err
	}

	rs, err := query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return false, err
	}

	return len(rs) > 0 && len(rs[0].Expressions) > 0 && rs[0].Expressions[0].Value == true, nil
}

// ==========================================
// LEGAL SUITS (Sections 108-111)
// ==========================================

// FilePreActionNotice registers a pre-action notice (Section 109)
func (s *PartXVService) FilePreActionNotice(notice *models.PreActionNotice) error {
	db := database.GetDB()

	notice.ID = uuid.New()
	notice.NoticeDate = time.Now()
	notice.IsValidNotice = true // Simplified for now; could add real checks

	return db.Create(notice).Error
}

// RegisterLegalSuit logs a lawsuit and validates against OPA (Section 108/109)
func (s *PartXVService) RegisterLegalSuit(suit *models.CommissionLegalCase) error {
	db := database.GetDB()
	ctx := context.Background()

	suit.ID = uuid.New()

	status, err := s.lookupService.GetDisputeStatusByCode("ACTIVE")
	if err != nil {
		return fmt.Errorf("invalid status configuration: %w", err)
	}
	suit.Status = status
	suit.FilingDate = time.Now()

	// Fetch linked notice to check timing
	var notice models.PreActionNotice
	err = db.First(&notice, suit.PreActionNoticeID).Error
	if err != nil {
		return fmt.Errorf("pre-action notice not found: %w", err)
	}

	daysSinceNotice := time.Since(notice.NoticeDate).Hours() / 24
	daysSinceCause := time.Since(suit.CauseDate).Hours() / 24

	// Validate using OPA
	input := map[string]interface{}{
		"days_since_notice": daysSinceNotice,
		"days_since_cause":  daysSinceCause,
	}

	// Limitation Check (Section 108)
	suit.IsBarredByStatute = s.evalBoolPolicy(ctx, "data.pra_part_xv.is_suit_barred", input)

	// Pre-Action Check (Section 109)
	suit.IsPrematureFiling = s.evalBoolPolicy(ctx, "data.pra_part_xv.is_premature_filing", input)

	if suit.IsBarredByStatute {
		suit.ValidationDecision = "RECOMMEND_DISMISSAL: Statute barred (Section 108)"
	} else if suit.IsPrematureFiling {
		suit.ValidationDecision = "RECOMMEND_DISMISSAL: Premature filing (Section 109)"
	} else {
		suit.ValidationDecision = "VALID_FOR_DEFENSE"
	}

	return db.Create(suit).Error
}

// Helper to evaluate simple bool policies
func (s *PartXVService) evalBoolPolicy(ctx context.Context, queryPath string, input map[string]interface{}) bool {
	query, err := rego.New(
		rego.Query(queryPath),
		rego.Load([]string{"policies/pra_part_xv.rego"}, nil),
	).PrepareForEval(ctx)

	if err != nil {
		return false
	}

	rs, err := query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return false
	}

	return len(rs) > 0 && len(rs[0].Expressions) > 0 && rs[0].Expressions[0].Value == true
}
