package services

import (
	"context"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PensionOPAIntegration provides OPA policy validation for pension operations
type PensionOPAIntegration struct {
	opaService *OPAPolicyService
}

// NewPensionOPAIntegration creates a new pension OPA integration
func NewPensionOPAIntegration() *PensionOPAIntegration {
	return &PensionOPAIntegration{
		opaService: NewOPAPolicyService(database.GetDB()),
	}
}

// ValidateContributionRate checks if contribution rates meet PRA 2014 requirements
func (p *PensionOPAIntegration) ValidateContributionRate(
	ctx context.Context,
	tenantID uuid.UUID,
	employerRate, employeeRate float64,
	voluntaryAmount float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"employer_rate":      employerRate,
		"employee_rate":      employeeRate,
		"voluntary_amount":   voluntaryAmount,
		"total_contribution": (employerRate + employeeRate) / 100 * 100000,
	}

	return p.opaService.ValidateContribution(ctx, uuid.Nil, input, tenantID)
}

// ValidateInvestmentAllocation checks if investment allocation meets regulatory limits
func (p *PensionOPAIntegration) ValidateInvestmentAllocation(
	ctx context.Context,
	tenantID uuid.UUID,
	assetClass string,
	allocationPct float64,
	isForeign bool,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"asset_class":    assetClass,
		"allocation_pct": allocationPct,
		"is_foreign":     isForeign,
	}

	return p.opaService.ValidateInvestment(ctx, uuid.Nil, input, tenantID)
}

// ValidateRetirementEligibility checks if member meets retirement requirements
func (p *PensionOPAIntegration) ValidateRetirementEligibility(
	ctx context.Context,
	tenantID uuid.UUID,
	age int,
	yearsOfService int,
	rsaBalance float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"age":              age,
		"years_of_service": yearsOfService,
		"rsa_balance":      rsaBalance,
	}

	req := models.OPAComplianceRequest{
		EntityType: "member",
		Data:       input,
		RuleCodes:  []string{"RETIREMENT_AGE_MINIMUM"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateLumpSumWithdrawal checks if member is eligible for 25% lump sum
func (p *PensionOPAIntegration) ValidateLumpSumWithdrawal(
	ctx context.Context,
	tenantID uuid.UUID,
	rsaBalance float64,
	expectedMonths int,
	minPensionThreshold float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"rsa_balance":           rsaBalance,
		"expected_months":       expectedMonths,
		"min_pension_threshold": minPensionThreshold,
	}

	req := models.OPAComplianceRequest{
		EntityType: "benefit",
		Data:       input,
		RuleCodes:  []string{"LUMP_SUM_ELIGIBILITY"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// LogRemittanceValidation validates a contribution remittance and logs decision
func (p *PensionOPAIntegration) LogRemittanceValidation(
	ctx context.Context,
	tenantID uuid.UUID,
	daysSinceSalary int,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"days_since_salary": daysSinceSalary,
	}

	req := models.OPAComplianceRequest{
		EntityType: "contribution",
		Data:       input,
		RuleCodes:  []string{"REMITTANCE_DEADLINE"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateInfrastructureInvestment validates infrastructure investment per Section 6.2.4
func (p *PensionOPAIntegration) ValidateInfrastructureInvestment(
	ctx context.Context,
	tenantID uuid.UUID,
	projectValue float64,
	fundValue float64,
	nigeriaInvestmentPct float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":             "infrastructure",
		"project_value":          projectValue,
		"fund_value":             fundValue,
		"nigeria_investment_pct": nigeriaInvestmentPct,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"INFRASTRUCTURE_LIMITS"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidatePEInvestment validates private equity investment per Section 6.2.10
func (p *PensionOPAIntegration) ValidatePEInvestment(
	ctx context.Context,
	tenantID uuid.UUID,
	singleFundPct float64,
	aggregatePct float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":      "private_equity",
		"single_fund_pct": singleFundPct,
		"aggregate_pct":   aggregatePct,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"PE_LIMITS"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateSecuritization validates MBS/ABS investment per Section 6.2.5/6.2.6
func (p *PensionOPAIntegration) ValidateSecuritization(
	ctx context.Context,
	tenantID uuid.UUID,
	faceValue float64,
	collateralValue float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":       "securitization",
		"face_value":       faceValue,
		"collateral_value": collateralValue,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"SECURITIZATION_LIMITS"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateConcentrationLimit validates per-issuer and per-issue concentration limits
func (p *PensionOPAIntegration) ValidateConcentrationLimit(
	ctx context.Context,
	tenantID uuid.UUID,
	issuerExposurePct float64,
	issueExposurePct float64,
	isRated bool,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":          "concentration",
		"issuer_exposure_pct": issuerExposurePct,
		"issue_exposure_pct":  issueExposurePct,
		"is_rated":            isRated,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"CONCENTRATION_LIMITS"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateForeignInvestment validates offshore investment per Section 6.2.9
func (p *PensionOPAIntegration) ValidateForeignInvestment(
	ctx context.Context,
	tenantID uuid.UUID,
	offshorePct float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":   "foreign_investment",
		"offshore_pct": offshorePct,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"FOREIGN_INVESTMENT_LIMIT"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateVariableIncome validates variable income allocation per fund type
func (p *PensionOPAIntegration) ValidateVariableIncome(
	ctx context.Context,
	tenantID uuid.UUID,
	fundType string,
	variableIncomePct float64,
) (*models.OPAComplianceResult, error) {
	input := map[string]interface{}{
		"check_type":          "variable_income",
		"fund_type":           fundType,
		"variable_income_pct": variableIncomePct,
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"VARIABLE_INCOME_LIMIT"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// ValidateReg2025Compliance validates against Regulation 2025 Instruments and Limits
func (p *PensionOPAIntegration) ValidateReg2025Compliance(
	ctx context.Context,
	tenantID uuid.UUID,
	fundType string,
	instrument *models.PensionInstrument,
	portfolioStats map[string]interface{}, // aggregated portfolio stats for limits
	transactionWeightPct float64,
) (*models.OPAComplianceResult, error) {
	// Construct Input Context
	input := map[string]interface{}{
		"fund_type": fundType,
		"instrument": map[string]interface{}{
			"type":              instrument.PrimaryAssetClassType, // DEBT, EQUITY, etc.
			"asset_class":       instrument.PrimaryAssetClassType,
			"is_sec_registered": instrument.IsSecRegistered,
			"rating_grade":      getLatestRating(instrument), // Helper to extract "AAA", "B", etc.
			"is_guaranteed":     instrument.IsGuaranteed,
			"guarantor_rating":  instrument.GuarantorRating,
			"esg_scorecard":     getLatestESGScore(instrument),
			"is_esg_focused":    instrument.IsESGFocused,
		},
		"transaction_weight_percent": transactionWeightPct,
		"portfolio":                  portfolioStats, // passed from service (current weights)
		"ratings":                    transformRatings(instrument.Ratings),
	}

	req := models.OPAComplianceRequest{
		EntityType: "investment",
		Data:       input,
		RuleCodes:  []string{"REG_2025_INSTRUMENTS", "REG_2025_LIMITS", "REG_2025_ESG"},
	}

	return p.opaService.CheckCompliance(ctx, req, tenantID)
}

// Helper: Get Latest Rating string
func getLatestRating(inst *models.PensionInstrument) string {
	for _, r := range inst.Ratings {
		if r.IsCurrent {
			return r.RatingGrade
		}
	}
	return "NOT_RATED"
}

// Helper: Get Latest ESG Scorecard for OPA
func getLatestESGScore(inst *models.PensionInstrument) map[string]interface{} {
	if len(inst.ESGScores) == 0 {
		return nil
	}
	// Assuming sorted by date descending or just taking the first one if we only keep current
	// For now, let's take the first one (or we could sort but usually we load current)
	score := inst.ESGScores[0]
	return map[string]interface{}{
		"environmental": score.EnvironmentalScore,
		"social":        score.SocialScore,
		"governance":    score.GovernanceScore,
		"total_score":   score.TotalWeightedScore,
		"date":          score.AssessmentDate,
	}
}

// Helper: Transform Ratings for OPA
func transformRatings(ratings []models.PensionInstrumentRating) []map[string]interface{} {
	var result []map[string]interface{}
	for _, r := range ratings {
		result = append(result, map[string]interface{}{
			"grade":      r.RatingGrade,
			"agency":     r.AgencyID.String(),
			"is_current": r.IsCurrent,
			"expiry":     r.ExpiryDate,
		})
	}
	return result
}
