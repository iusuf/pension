package services

import (
	"context"
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	//lint:ignore SA1019 Deprecated package will be upgraded in Phase 8
	"github.com/open-policy-agent/opa/v1/rego"
	"gorm.io/gorm"
)

// PartXIVEnforcementService handles offences, penalties and enforcement logic
type PartXIVEnforcementService struct{}

// NewPartXIVEnforcementService creates a new instance
func NewPartXIVEnforcementService() *PartXIVEnforcementService {
	return &PartXIVEnforcementService{}
}

// ==========================================
// OFFENCES (Sections 99-104)
// ==========================================

// RecordOffence logs a new offence and calculates penalty
func (s *PartXIVEnforcementService) RecordOffence(offence *models.PensionOffence) error {
	db := database.GetDB()

	offence.ID = uuid.New()
	offence.DetectedAt = time.Now()
	offence.Status = "INVESTIGATION"
	offence.PaymentStatus = "UNPAID"

	// Calculate statutory penalty based on OPA policy
	amount, jailTerm, err := s.CalculateStatutoryPenalty(offence.OffenceType, offence.OffenderType, offence.MisappropriatedAmount)
	if err == nil {
		offence.StatutoryPenalty = amount
		offence.ImprisonmentTerm = jailTerm
	}

	return db.Create(offence).Error
}

// CalculateStatutoryPenalty uses OPA to determine penalty
func (s *PartXIVEnforcementService) CalculateStatutoryPenalty(offenceType, offenderType string, misappropriatedAmount float64) (float64, string, error) {
	ctx := context.Background()

	// Define OPA input
	input := map[string]interface{}{
		"offence_type":           offenceType,
		"offender_type":          offenderType,
		"misappropriated_amount": misappropriatedAmount,
	}

	// Create Rego query
	query, err := rego.New(
		rego.Query("data.pra_part_xiv.statutory_penalty"),
		rego.Load([]string{"policies/pra_part_xiv.rego"}, nil),
	).PrepareForEval(ctx)

	if err != nil {
		return 0, "", err
	}

	// Evaluate
	rs, err := query.Eval(ctx, rego.EvalInput(input))
	if err != nil || len(rs) == 0 || len(rs[0].Expressions) == 0 {
		return 0, "", fmt.Errorf("failed to evaluate policy")
	}

	// Parse result
	results := rs[0].Expressions[0].Value.([]interface{})
	if len(results) > 0 {
		resultMap := results[0].(map[string]interface{})
		amount := resultMap["amount"].(float64) // OPA returns numbers as JSON number (float64 compatible)
		imprisonment := resultMap["imprisonment"].(string)
		return amount, imprisonment, nil
	}

	return 0, "", fmt.Errorf("no penalty rule matched")
}

// GetOffences returns all offences
func (s *PartXIVEnforcementService) GetOffences(tenantID uuid.UUID) ([]models.PensionOffence, error) {
	db := database.GetDB()
	var offences []models.PensionOffence
	err := db.Where("tenant_id = ?", tenantID).Order("detected_at DESC").Find(&offences).Error
	return offences, err
}

// GetOffence returns a single offence
func (s *PartXIVEnforcementService) GetOffence(id uuid.UUID) (*models.PensionOffence, error) {
	db := database.GetDB()
	var offence models.PensionOffence
	if err := db.First(&offence, id).Error; err != nil {
		return nil, err
	}
	return &offence, nil
}

// ==========================================
// ENFORCEMENT & PROSECUTION (Section 105)
// ==========================================

// InitiateProsecution starts legal proceedings
func (s *PartXIVEnforcementService) InitiateProsecution(prosecution *models.PensionProsecution) error {
	db := database.GetDB()

	prosecution.ID = uuid.New()
	prosecution.FiledDate = time.Now()

	// Default to Federal High Court if not specified (Section 105.1)
	if prosecution.CourtName == "" {
		prosecution.CourtName = "Federal High Court"
	}
	if prosecution.Prosecutor == "" {
		prosecution.Prosecutor = "Attorney-General of the Federation"
	}

	// Transaction to create prosecution and update offence status
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(prosecution).Error; err != nil {
			return err
		}
		return tx.Model(&models.PensionOffence{}).
			Where("id = ?", prosecution.OffenceID).
			Update("status", "CHARGED").Error
	})
}
