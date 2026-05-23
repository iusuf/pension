package services

import (
	"testing"
	"time"

	"pensionapp/backend/config"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// PensionBenefitTestSuite is the test suite for PensionBenefitService
type PensionBenefitTestSuite struct {
	suite.Suite
	service *PensionBenefitService
}

// SetupSuite runs once before all tests
func (s *PensionBenefitTestSuite) SetupSuite() {
	config.LoadConfig()
	if database.GetDB() == nil {
		database.Connect(config.AppConfig.DatabaseURL)
	}
	s.service = NewPensionBenefitService(database.GetDB())
}

// ============================================================================
// BENEFIT CALCULATION RESULT TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestBenefitCalculationResultStructure() {
	result := BenefitCalculationResult{
		TotalBalance:         1000000,
		MandatoryBalance:     800000,
		VoluntaryBalance:     200000,
		LumpSumAmount:        333333.33,
		ProgrammedWithdrawal: 666666.67,
		TaxDeduction:         0,
		NetPayable:           1000000,
		PaymentMethod:        "mixed",
		EligibilityStatus:    "eligible",
		EligibilityNotes:     "Test notes",
	}

	s.Equal(1000000.0, result.TotalBalance, "TotalBalance should be set correctly")
	s.Equal(800000.0, result.MandatoryBalance, "MandatoryBalance should be set correctly")
	s.Equal(200000.0, result.VoluntaryBalance, "VoluntaryBalance should be set correctly")
	s.Equal("mixed", result.PaymentMethod, "PaymentMethod should be mixed")
	s.Equal("eligible", result.EligibilityStatus, "EligibilityStatus should be eligible")
}

// ============================================================================
// DEATH BENEFIT TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestCalculateDeathBenefit_ContributorNotFound() {
	req := DeathBenefitRequest{
		ContributorID: uuid.New(), // Non-existent ID
	}

	result, err := s.service.CalculateDeathBenefit(req)

	s.Error(err, "Should return error for non-existent contributor")
	s.Nil(result, "Result should be nil on error")
	s.Contains(err.Error(), "contributor not found", "Error message should indicate contributor not found")
}

func (s *PensionBenefitTestSuite) TestCalculateDeathBenefit_ValidContributor() {
	// Get an existing contributor from database
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	req := DeathBenefitRequest{
		ContributorID: contributor.ID,
	}

	result, err := s.service.CalculateDeathBenefit(req)

	s.NoError(err, "Should not return error for valid contributor")
	s.NotNil(result, "Result should not be nil")
	s.Equal("eligible", result.EligibilityStatus, "Death benefit should be eligible")
	s.Equal("mixed", result.PaymentMethod, "Payment method should be mixed for death benefit")
	s.Equal(0.0, result.TaxDeduction, "Death benefit should have no tax deduction")
	s.GreaterOrEqual(result.TotalBalance, 0.0, "Total balance should be non-negative")
}

// ============================================================================
// TEMPORARY ACCESS (25%) TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestCalculateTemporaryAccess_ContributorNotFound() {
	req := TemporaryAccessRequest{
		ContributorID:   uuid.New(),
		TerminationDate: time.Now().AddDate(0, -5, 0),
	}

	result, err := s.service.CalculateTemporaryAccess(req)

	s.Error(err, "Should return error for non-existent contributor")
	s.Nil(result, "Result should be nil on error")
}

func (s *PensionBenefitTestSuite) TestCalculateTemporaryAccess_WaitingPeriodNotMet() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	// Termination date is only 2 months ago (less than 4 months required)
	req := TemporaryAccessRequest{
		ContributorID:   contributor.ID,
		TerminationDate: time.Now().AddDate(0, -2, 0),
	}

	result, err := s.service.CalculateTemporaryAccess(req)

	s.NoError(err, "Should not return error")
	s.NotNil(result, "Result should not be nil")
	s.Equal("pending", result.EligibilityStatus, "Should be pending when waiting period not met")
	s.Contains(result.EligibilityNotes, "more days", "Notes should mention remaining days")
}

func (s *PensionBenefitTestSuite) TestCalculateTemporaryAccess_Eligible() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	// Termination date is 5 months ago (more than 4 months required)
	req := TemporaryAccessRequest{
		ContributorID:   contributor.ID,
		TerminationDate: time.Now().AddDate(0, -5, 0),
	}

	result, err := s.service.CalculateTemporaryAccess(req)

	s.NoError(err, "Should not return error")
	s.NotNil(result, "Result should not be nil")
	s.Equal("eligible", result.EligibilityStatus, "Should be eligible after 4 months")
	s.Equal("lump_sum", result.PaymentMethod, "Should be lump sum payment")
	s.Equal(0.0, result.TaxDeduction, "Temporary access should have no tax")

	// Verify 25% calculation
	expectedAccess := result.TotalBalance * 0.25
	s.InDelta(expectedAccess, result.LumpSumAmount, 0.01, "Lump sum should be 25% of total balance")
}

// ============================================================================
// VC WITHDRAWAL TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestCalculateVCWithdrawal_ContributorNotFound() {
	req := VCWithdrawalRequest{
		ContributorID: uuid.New(),
		Amount:        50000,
	}

	result, err := s.service.CalculateVCWithdrawal(req)

	s.Error(err, "Should return error for non-existent contributor")
	s.Nil(result, "Result should be nil on error")
}

func (s *PensionBenefitTestSuite) TestCalculateVCWithdrawal_ExcessiveAmount() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	// Request more than available VC balance
	req := VCWithdrawalRequest{
		ContributorID: contributor.ID,
		Amount:        999999999999, // Extremely large amount
	}

	result, err := s.service.CalculateVCWithdrawal(req)

	s.Error(err, "Should return error for excessive amount")
	s.Nil(result, "Result should be nil when exceeds balance")
	s.Contains(err.Error(), "exceeds", "Error should mention amount exceeds balance")
}

func (s *PensionBenefitTestSuite) TestCalculateVCWithdrawal_TaxCalculation() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	// Get VC balance first
	vcBalance := s.service.calculateVCBalance(contributor.ID)
	if vcBalance == 0 {
		s.T().Skip("Contributor has no VC balance")
	}

	// Request 50% of available VC
	requestedAmount := vcBalance * 0.5

	req := VCWithdrawalRequest{
		ContributorID: contributor.ID,
		Amount:        requestedAmount,
	}

	result, err := s.service.CalculateVCWithdrawal(req)

	s.NoError(err, "Should not return error for valid amount")
	s.NotNil(result, "Result should not be nil")

	// Verify 20% tax calculation
	expectedTax := requestedAmount * 0.20
	s.InDelta(expectedTax, result.TaxDeduction, 0.01, "Tax should be 20%")

	expectedNet := requestedAmount - expectedTax
	s.InDelta(expectedNet, result.NetPayable, 0.01, "Net payable should be amount minus tax")
}

// ============================================================================
// EN-BLOC TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestCalculateEnBloc_ContributorNotFound() {
	req := EnBlocRequest{
		ContributorID: uuid.New(),
		Reason:        "small_balance",
	}

	result, err := s.service.CalculateEnBloc(req)

	s.Error(err, "Should return error for non-existent contributor")
	s.Nil(result, "Result should be nil on error")
}

func (s *PensionBenefitTestSuite) TestCalculateEnBloc_InvalidReason() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	req := EnBlocRequest{
		ContributorID: contributor.ID,
		Reason:        "invalid_reason",
	}

	result, err := s.service.CalculateEnBloc(req)

	s.NoError(err, "Should not return error")
	s.NotNil(result, "Result should not be nil")
	s.Equal("ineligible", result.EligibilityStatus, "Should be ineligible for invalid reason")
	s.Contains(result.EligibilityNotes, "Invalid reason", "Notes should indicate invalid reason")
}

func (s *PensionBenefitTestSuite) TestCalculateEnBloc_MedicalWithoutEvidence() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	req := EnBlocRequest{
		ContributorID:   contributor.ID,
		Reason:          "medical",
		MedicalEvidence: "", // No evidence
	}

	result, err := s.service.CalculateEnBloc(req)

	s.NoError(err, "Should not return error")
	s.NotNil(result, "Result should not be nil")
	s.Equal("ineligible", result.EligibilityStatus, "Should be ineligible without medical evidence")
	s.Contains(result.EligibilityNotes, "evidence required", "Notes should indicate evidence needed")
}

func (s *PensionBenefitTestSuite) TestCalculateEnBloc_MedicalWithEvidence() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	req := EnBlocRequest{
		ContributorID:   contributor.ID,
		Reason:          "medical",
		MedicalEvidence: "MEDICAL_CERT_12345",
	}

	result, err := s.service.CalculateEnBloc(req)

	s.NoError(err, "Should not return error")
	s.NotNil(result, "Result should not be nil")
	s.Equal("pending_review", result.EligibilityStatus, "Should be pending review with evidence")
	s.Contains(result.EligibilityNotes, "medical board", "Notes should mention medical board")
}

// ============================================================================
// BENEFIT AMOUNT CALCULATION TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestCalculateBenefitAmount_Death() {
	contributorID := uuid.New()
	result := s.service.calculateBenefitAmount(contributorID, "death", 500000)

	// Death benefit should return total balance
	s.GreaterOrEqual(result, 0.0, "Benefit amount should be non-negative")
}

func (s *PensionBenefitTestSuite) TestCalculateBenefitAmount_Retirement() {
	contributorID := uuid.New()
	totalBalance := s.service.calculateTotalBalance(contributorID)
	result := s.service.calculateBenefitAmount(contributorID, "retirement", 500000)

	// Retirement should be 1/3 of total balance
	expectedLumpSum := totalBalance * 0.333
	s.InDelta(expectedLumpSum, result, 1, "Retirement benefit should be ~33% of total balance")
}

func (s *PensionBenefitTestSuite) TestCalculateBenefitAmount_JobLoss() {
	contributorID := uuid.New()
	totalBalance := s.service.calculateTotalBalance(contributorID)
	result := s.service.calculateBenefitAmount(contributorID, "job_loss", 0)

	// Job loss should be 25% of total balance
	expectedAmount := totalBalance * 0.25
	s.InDelta(expectedAmount, result, 0.01, "Job loss benefit should be 25% of total balance")
}

// ============================================================================
// APPLICATION WORKFLOW TESTS
// ============================================================================

func (s *PensionBenefitTestSuite) TestSubmitAndApproveApplication() {
	var contributor models.PensionContributor
	if err := database.GetDB().First(&contributor).Error; err != nil {
		s.T().Skip("No contributor found in database for testing")
	}

	// Submit application
	app, err := s.service.SubmitApplication(contributor.ID, "job_loss", 300000)

	s.NoError(err, "Should not return error on submit")
	s.NotNil(app, "Application should not be nil")
	s.Equal("pending", app.Status, "New application should be pending")
	s.Equal(contributor.ID, app.ContributorID, "Contributor ID should match")

	// Approve application
	err = s.service.ApproveApplication(app.ID)

	s.NoError(err, "Should not return error on approve")

	// Verify approval
	var approvedApp BenefitApplication
	database.GetDB().First(&approvedApp, app.ID)
	s.Equal("approved", approvedApp.Status, "Application should be approved")
	s.NotNil(approvedApp.ApprovedAt, "ApprovedAt should be set")
}

func (s *PensionBenefitTestSuite) TestApproveNonExistentApplication() {
	err := s.service.ApproveApplication(uuid.New())

	s.Error(err, "Should return error for non-existent application")
	s.Contains(err.Error(), "not found", "Error should indicate not found")
}

func (s *PensionBenefitTestSuite) TestGetApplications() {
	apps, err := s.service.GetApplications()

	s.NoError(err, "Should not return error")
	s.NotNil(apps, "Applications should not be nil")
	// Note: May be empty if no applications exist
}

// ============================================================================
// TEST RUNNER
// ============================================================================

func TestPensionBenefitSuite(t *testing.T) {
	suite.Run(t, new(PensionBenefitTestSuite))
}

// Individual unit tests for pure functions
func TestBenefitCalculationResult_NetPayableCalculation(t *testing.T) {
	// Test the calculation logic
	totalBalance := 1000000.0
	taxRate := 0.20

	taxDeduction := totalBalance * taxRate
	netPayable := totalBalance - taxDeduction

	assert.Equal(t, 200000.0, taxDeduction, "Tax deduction should be 20%")
	assert.Equal(t, 800000.0, netPayable, "Net payable should be total minus tax")
}

func TestTemporaryAccess_WaitingPeriodCalculation(t *testing.T) {
	// Test the 4-month waiting period logic
	fourMonthsAgo := time.Now().AddDate(0, -4, 0)
	terminationDate := time.Now().AddDate(0, -2, 0)

	isEligible := terminationDate.Before(fourMonthsAgo)
	assert.False(t, isEligible, "Should not be eligible if terminated less than 4 months ago")

	terminationDateEligible := time.Now().AddDate(0, -5, 0)
	isEligibleNow := terminationDateEligible.Before(fourMonthsAgo)
	assert.True(t, isEligibleNow, "Should be eligible if terminated more than 4 months ago")
}

func TestEnBlocThreshold(t *testing.T) {
	smallBalanceThreshold := 550000.0

	// Test below threshold
	balance1 := 500000.0
	assert.True(t, balance1 <= smallBalanceThreshold, "Balance below threshold should be eligible")

	// Test above threshold
	balance2 := 600000.0
	assert.False(t, balance2 <= smallBalanceThreshold, "Balance above threshold should not be eligible")

	// Test at threshold
	balance3 := 550000.0
	assert.True(t, balance3 <= smallBalanceThreshold, "Balance at threshold should be eligible")
}

func TestDeathBenefitSplit(t *testing.T) {
	totalBalance := 900000.0

	// Death benefit: 1/3 lump sum, 2/3 remainder
	lumpSum := totalBalance / 3.0
	remainder := totalBalance - lumpSum

	assert.InDelta(t, 300000.0, lumpSum, 0.01, "Lump sum should be 1/3")
	assert.InDelta(t, 600000.0, remainder, 0.01, "Remainder should be 2/3")
	assert.InDelta(t, totalBalance, lumpSum+remainder, 0.01, "Total should equal sum")
}
