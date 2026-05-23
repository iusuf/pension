package services

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PensionBenefitService handles advanced benefit calculations and workflows
type PensionBenefitService struct {
	db *gorm.DB
}

func NewPensionBenefitService(db *gorm.DB) *PensionBenefitService {
	return &PensionBenefitService{db: db}
}

// BenefitCalculationResult holds the result of a benefit calculation
type BenefitCalculationResult struct {
	TotalBalance         float64 `json:"total_balance"`
	MandatoryBalance     float64 `json:"mandatory_balance"`
	VoluntaryBalance     float64 `json:"voluntary_balance"`
	LumpSumAmount        float64 `json:"lump_sum_amount"`
	ProgrammedWithdrawal float64 `json:"programmed_withdrawal"`
	AnnuityAmount        float64 `json:"annuity_amount"`
	TaxDeduction         float64 `json:"tax_deduction"`
	NetPayable           float64 `json:"net_payable"`
	PaymentMethod        string  `json:"payment_method"` // "lump_sum", "programmed", "annuity", "mixed"
	EligibilityStatus    string  `json:"eligibility_status"`
	EligibilityNotes     string  `json:"eligibility_notes"`
}

// BenefitApplication represents a pending/approved benefit application
type BenefitApplication struct {
	ID               uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID    uuid.UUID  `gorm:"type:uuid;not null" json:"contributor_id"`
	Type             string     `gorm:"size:50;not null" json:"type"` // death, retirement, job_loss, vc_withdrawal, enbloc
	FinalSalary      float64    `json:"final_salary"`
	CalculatedAmount float64    `json:"calculated_amount"`
	Status           string     `gorm:"size:50;default:'pending'" json:"status"` // pending, approved, rejected, paid
	ApprovedBy       *uuid.UUID `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt       *time.Time `json:"approved_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DeathBenefitRequest represents request for death benefit calculation
type DeathBenefitRequest struct {
	ContributorID uuid.UUID `json:"contributor_id" binding:"required"`
	ProofOfDeath  string    `json:"proof_of_death"`
	BeneficiaryID uuid.UUID `json:"beneficiary_id"`
}

// TemporaryAccessRequest represents 25% job loss withdrawal request
type TemporaryAccessRequest struct {
	ContributorID      uuid.UUID `json:"contributor_id" binding:"required"`
	TerminationDate    time.Time `json:"termination_date" binding:"required"`
	ProofOfTermination string    `json:"proof_of_termination"`
}

// VCWithdrawalRequest represents Voluntary Contribution withdrawal
type VCWithdrawalRequest struct {
	ContributorID uuid.UUID `json:"contributor_id" binding:"required"`
	Amount        float64   `json:"amount" binding:"required"`
}

// EnBlocRequest represents total withdrawal request
type EnBlocRequest struct {
	ContributorID   uuid.UUID `json:"contributor_id" binding:"required"`
	Reason          string    `json:"reason" binding:"required"`
	MedicalEvidence string    `json:"medical_evidence,omitempty"`
}

// ==============================
// LEGACY METHODS (for existing controller compatibility)
// ==============================

// SubmitApplication creates a new benefit application
func (s *PensionBenefitService) SubmitApplication(contributorID uuid.UUID, appType string, finalSalary float64) (*BenefitApplication, error) {
	// Calculate benefit amount based on type
	calculatedAmount := s.calculateBenefitAmount(contributorID, appType, finalSalary)

	app := &BenefitApplication{
		ContributorID:    contributorID,
		Type:             appType,
		FinalSalary:      finalSalary,
		CalculatedAmount: calculatedAmount,
		Status:           "pending",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.db.Create(app).Error; err != nil {
		return nil, fmt.Errorf("failed to create benefit application: %w", err)
	}

	return app, nil
}

// ApproveApplication approves a pending benefit application
func (s *PensionBenefitService) ApproveApplication(appID uuid.UUID) error {
	now := time.Now()
	result := s.db.Model(&BenefitApplication{}).
		Where("id = ? AND status = ?", appID, "pending").
		Updates(map[string]interface{}{
			"status":      "approved",
			"approved_at": now,
			"updated_at":  now,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("application not found or already processed")
	}
	return nil
}

// GetApplications returns all benefit applications
func (s *PensionBenefitService) GetApplications() ([]BenefitApplication, error) {
	var apps []BenefitApplication
	if err := s.db.Order("created_at DESC").Find(&apps).Error; err != nil {
		return nil, err
	}
	return apps, nil
}

// ==============================
// PHASE 34: ADVANCED CALCULATION METHODS
// ==============================

// CalculateDeathBenefit calculates benefits payable to NOK on contributor death
func (s *PensionBenefitService) CalculateDeathBenefit(req DeathBenefitRequest) (*BenefitCalculationResult, error) {
	var contributor models.PensionContributor
	if err := s.db.First(&contributor, "id = ?", req.ContributorID).Error; err != nil {
		return nil, errors.New("contributor not found")
	}

	totalBalance := s.calculateTotalBalance(contributor.ID)
	lumpSum := totalBalance / 3.0
	remainder := totalBalance - lumpSum

	return &BenefitCalculationResult{
		TotalBalance:         totalBalance,
		LumpSumAmount:        lumpSum,
		ProgrammedWithdrawal: remainder,
		TaxDeduction:         0,
		NetPayable:           totalBalance,
		PaymentMethod:        "mixed",
		EligibilityStatus:    "eligible",
		EligibilityNotes:     "Death benefit approved pending verification of death certificate",
	}, nil
}

// CalculateTemporaryAccess calculates 25% withdrawal for job loss
func (s *PensionBenefitService) CalculateTemporaryAccess(req TemporaryAccessRequest) (*BenefitCalculationResult, error) {
	var contributor models.PensionContributor
	if err := s.db.First(&contributor, "id = ?", req.ContributorID).Error; err != nil {
		return nil, errors.New("contributor not found")
	}

	fourMonthsAgo := time.Now().AddDate(0, -4, 0)
	if req.TerminationDate.After(fourMonthsAgo) {
		daysRemaining := int(time.Until(req.TerminationDate.AddDate(0, 4, 0)).Hours() / 24)
		return &BenefitCalculationResult{
			EligibilityStatus: "pending",
			EligibilityNotes:  "Must wait " + strconv.Itoa(daysRemaining) + " more days to meet 4-month unemployment requirement",
		}, nil
	}

	totalBalance := s.calculateTotalBalance(contributor.ID)
	accessAmount := totalBalance * 0.25

	return &BenefitCalculationResult{
		TotalBalance:      totalBalance,
		LumpSumAmount:     accessAmount,
		TaxDeduction:      0,
		NetPayable:        accessAmount,
		PaymentMethod:     "lump_sum",
		EligibilityStatus: "eligible",
		EligibilityNotes:  "25% temporary access approved for job loss",
	}, nil
}

// CalculateVCWithdrawal calculates Voluntary Contribution withdrawal with tax
func (s *PensionBenefitService) CalculateVCWithdrawal(req VCWithdrawalRequest) (*BenefitCalculationResult, error) {
	var contributor models.PensionContributor
	if err := s.db.First(&contributor, "id = ?", req.ContributorID).Error; err != nil {
		return nil, errors.New("contributor not found")
	}

	vcBalance := s.calculateVCBalance(contributor.ID)
	if req.Amount > vcBalance {
		return nil, errors.New("requested amount exceeds available VC balance")
	}

	// Simplified tax calculation - 20% if under 5 years
	taxRate := 0.20 // Conservative estimate
	taxNotes := "Subject to income tax withholding (may be refundable if VC held 5+ years)"

	taxAmount := req.Amount * taxRate
	netPayable := req.Amount - taxAmount

	return &BenefitCalculationResult{
		TotalBalance:      vcBalance,
		VoluntaryBalance:  vcBalance,
		LumpSumAmount:     req.Amount,
		TaxDeduction:      taxAmount,
		NetPayable:        netPayable,
		PaymentMethod:     "lump_sum",
		EligibilityStatus: "eligible",
		EligibilityNotes:  taxNotes,
	}, nil
}

// CalculateEnBloc calculates total withdrawal for small balances or medical grounds
func (s *PensionBenefitService) CalculateEnBloc(req EnBlocRequest) (*BenefitCalculationResult, error) {
	var contributor models.PensionContributor
	if err := s.db.First(&contributor, "id = ?", req.ContributorID).Error; err != nil {
		return nil, errors.New("contributor not found")
	}

	totalBalance := s.calculateTotalBalance(contributor.ID)
	smallBalanceThreshold := 550000.0

	eligibilityStatus := "ineligible"
	eligibilityNotes := ""

	switch req.Reason {
	case "small_balance":
		if totalBalance <= smallBalanceThreshold {
			eligibilityStatus = "eligible"
			eligibilityNotes = "En-bloc approved: Balance below threshold"
		} else {
			eligibilityNotes = "Balance exceeds small balance threshold of N550,000"
		}
	case "medical", "disability":
		if req.MedicalEvidence != "" {
			eligibilityStatus = "pending_review"
			eligibilityNotes = "Awaiting medical board verification"
		} else {
			eligibilityNotes = "Medical evidence required for en-bloc access"
		}
	default:
		eligibilityNotes = "Invalid reason for en-bloc withdrawal"
	}

	if eligibilityStatus != "eligible" && eligibilityStatus != "pending_review" {
		return &BenefitCalculationResult{
			TotalBalance:      totalBalance,
			EligibilityStatus: eligibilityStatus,
			EligibilityNotes:  eligibilityNotes,
		}, nil
	}

	return &BenefitCalculationResult{
		TotalBalance:      totalBalance,
		LumpSumAmount:     totalBalance,
		TaxDeduction:      0,
		NetPayable:        totalBalance,
		PaymentMethod:     "lump_sum",
		EligibilityStatus: eligibilityStatus,
		EligibilityNotes:  eligibilityNotes,
	}, nil
}

// ==============================
// HELPER METHODS
// ==============================

// calculateTotalBalance returns total RSA balance for a contributor (simplified)
func (s *PensionBenefitService) calculateTotalBalance(contributorID uuid.UUID) float64 {
	// Simplified: Use RSA account balance directly
	var rsaAccount models.PensionRSAAccount
	s.db.Where("contributor_id = ?", contributorID).First(&rsaAccount)
	return rsaAccount.TotalUnits * 100.0 // Approximate: 1 unit = N100 (simplified)
}

// calculateVCBalance returns voluntary contribution balance (simplified)
func (s *PensionBenefitService) calculateVCBalance(contributorID uuid.UUID) float64 {
	// Simplified: Estimate VC as 20% of total balance
	return s.calculateTotalBalance(contributorID) * 0.20
}

// calculateBenefitAmount calculates benefit based on type and final salary
func (s *PensionBenefitService) calculateBenefitAmount(contributorID uuid.UUID, appType string, finalSalary float64) float64 {
	totalBalance := s.calculateTotalBalance(contributorID)

	switch appType {
	case "death":
		return totalBalance // Full balance goes to beneficiaries
	case "retirement":
		return totalBalance * 0.333 // 1/3 lump sum
	case "job_loss":
		return totalBalance * 0.25 // 25% temporary access
	case "vc_withdrawal":
		return s.calculateVCBalance(contributorID)
	case "enbloc":
		return totalBalance
	default:
		return totalBalance
	}
}
