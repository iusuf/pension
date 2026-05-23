package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// GovernmentBondService manages government bond issuer eligibility
// Per PENCOM Circular PENCOM/CIR/PSP/12/02
type GovernmentBondService struct{}

func NewGovernmentBondService() *GovernmentBondService {
	return &GovernmentBondService{}
}

// SeedRequirements seeds the 7 PENCOM requirements
func (s *GovernmentBondService) SeedRequirements() error {
	requirements := []models.StateBondEligibilityRequirement{
		{Code: "CPS_LAW", Name: "CPS Law Enacted", Description: "Enact a Law to establish the Contributory Pension Scheme with pension = salary priority", SortOrder: 1, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "PENSION_BUREAUS", Name: "Pension Bureaus Established", Description: "Establish State Pension Bureau and Local Government Pension Bureau", SortOrder: 2, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "RSA_ACCOUNTS", Name: "RSA Accounts Opened", Description: "Open Retirement Savings Accounts with PFAs for all covered employees", SortOrder: 3, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "CONTRIBUTION_HISTORY", Name: "6-Month Contribution History", Description: "Fully remit employer+employee contributions for 6+ consecutive months", SortOrder: 4, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "GROUP_LIFE", Name: "Group Life Insurance", Description: "Secure group life insurance â‰¥300% of annual emolument, NAICOM-licensed, PENCOM-certified", SortOrder: 5, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "RBBF", Name: "RBBF Funded", Description: "Consistently funded Retirement Benefits Bond Redemption Fund at CBN or PFA", SortOrder: 6, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
		{Code: "ISPO", Name: "ISPO Executed", Description: "Execute Irrevocable Standing Payment Order with AGF for monthly deductions from Federation Account", SortOrder: 7, AppliesTo: models.IssuerTypeState, CircularRef: "PENCOM/CIR/PSP/12/02"},
	}

	for _, r := range requirements {
		database.DB.Where("code = ?", r.Code).FirstOrCreate(&r)
	}
	return nil
}

// GetAllIssuers returns all government bond issuers
func (s *GovernmentBondService) GetAllIssuers() ([]models.GovernmentBondIssuer, error) {
	var issuers []models.GovernmentBondIssuer
	err := database.DB.Order("issuer_type ASC, issuer_name ASC").Find(&issuers).Error
	return issuers, err
}

// GetIssuer returns a specific issuer by ID
func (s *GovernmentBondService) GetIssuer(id uuid.UUID) (*models.GovernmentBondIssuer, error) {
	var issuer models.GovernmentBondIssuer
	err := database.DB.Where("id = ?", id).First(&issuer).Error
	if err != nil {
		return nil, err
	}
	return &issuer, nil
}

// GetIssuerByCode returns issuer by code
func (s *GovernmentBondService) GetIssuerByCode(code string) (*models.GovernmentBondIssuer, error) {
	var issuer models.GovernmentBondIssuer
	err := database.DB.Where("issuer_code = ?", code).First(&issuer).Error
	if err != nil {
		return nil, err
	}
	return &issuer, nil
}

// GetIssuerByName returns issuer by name (case insensitive search)
func (s *GovernmentBondService) GetIssuerByName(name string) (*models.GovernmentBondIssuer, error) {
	var issuer models.GovernmentBondIssuer
	err := database.DB.Where("LOWER(issuer_name) LIKE LOWER(?)", "%"+name+"%").First(&issuer).Error
	if err != nil {
		return nil, err
	}
	return &issuer, nil
}

// CheckBondInvestmentAllowedByName checks if an issuer's bonds can be invested in, looking up by name
func (s *GovernmentBondService) CheckBondInvestmentAllowedByName(issuerName string) (bool, string, error) {
	issuer, err := s.GetIssuerByName(issuerName)
	if err != nil {
		// If we can't find the issuer, we should probably warn but maybe not block if it's not a known state?
		// However, strictly complying means we should probably block or require manual override.
		// For now, let's return false to be safe.
		return false, "Issuer not found in Government Bond Eligibility database", nil
	}

	if !issuer.IsEligible {
		if issuer.IssuerType == models.IssuerTypeState {
			return false, "State does not meet PENCOM Circular PENCOM/CIR/PSP/12/02 requirements", nil
		}
		return false, "Issuer is not eligible for pension fund investment", nil
	}

	return true, "", nil
}

// CreateIssuer creates a new government bond issuer
func (s *GovernmentBondService) CreateIssuer(issuer *models.GovernmentBondIssuer) error {
	issuer.IsEligible = issuer.CheckEligibility()
	return database.DB.Create(issuer).Error
}

// UpdateIssuer updates an issuer and recomputes eligibility
func (s *GovernmentBondService) UpdateIssuer(id uuid.UUID, updates map[string]interface{}) error {
	var issuer models.GovernmentBondIssuer
	if err := database.DB.Where("id = ?", id).First(&issuer).Error; err != nil {
		return err
	}

	if err := database.DB.Model(&issuer).Updates(updates).Error; err != nil {
		return err
	}

	// Reload and recompute eligibility
	if err := database.DB.Where("id = ?", id).First(&issuer).Error; err != nil {
		return err
	}
	issuer.IsEligible = issuer.CheckEligibility()
	return database.DB.Model(&issuer).Update("is_eligible", issuer.IsEligible).Error
}

// VerifyIssuer marks the issuer as verified
func (s *GovernmentBondService) VerifyIssuer(id uuid.UUID, verifiedBy uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&models.GovernmentBondIssuer{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"eligibility_verified_at": now,
			"verified_by":             verifiedBy,
		}).Error
}

// GetEligibleIssuers returns only eligible issuers
func (s *GovernmentBondService) GetEligibleIssuers() ([]models.GovernmentBondIssuer, error) {
	var issuers []models.GovernmentBondIssuer
	err := database.DB.Where("is_eligible = ?", true).Order("issuer_type ASC, issuer_name ASC").Find(&issuers).Error
	return issuers, err
}

// GetRequirements returns all eligibility requirements
func (s *GovernmentBondService) GetRequirements() ([]models.StateBondEligibilityRequirement, error) {
	var reqs []models.StateBondEligibilityRequirement
	err := database.DB.Where("is_active = ?", true).Order("sort_order ASC").Find(&reqs).Error
	return reqs, err
}

// CheckBondInvestmentAllowed checks if an issuer's bonds can be invested in
func (s *GovernmentBondService) CheckBondInvestmentAllowed(issuerCode string) (bool, string, error) {
	issuer, err := s.GetIssuerByCode(issuerCode)
	if err != nil {
		return false, "Issuer eligibility record not found", nil
	}

	if !issuer.IsEligible {
		if issuer.IssuerType == models.IssuerTypeState {
			return false, "State does not meet PENCOM Circular PENCOM/CIR/PSP/12/02 requirements", nil
		}
		return false, "Issuer is not eligible for pension fund investment", nil
	}

	return true, "", nil
}

// SeedIssuers seeds FGN and all 36 Nigerian states + FCT
func (s *GovernmentBondService) SeedIssuers() error {
	// Seed FGN first (always eligible)
	fgn := models.GovernmentBondIssuer{
		IssuerType:   models.IssuerTypeFG,
		IssuerName:   "Federal Republic of Nigeria",
		IssuerCode:   "FGN",
		BondPrograms: "FGN Bonds, Treasury Bills, Savings Bonds, Sukuk, Green Bonds",
		IsEligible:   true,
		CircularRef:  "Sovereign",
	}
	database.DB.Where("issuer_code = ?", fgn.IssuerCode).FirstOrCreate(&fgn)

	// Seed States
	states := []struct {
		Name string
		Code string
	}{
		{"Abia State", "AB"}, {"Adamawa State", "AD"}, {"Akwa Ibom State", "AK"}, {"Anambra State", "AN"},
		{"Bauchi State", "BA"}, {"Bayelsa State", "BY"}, {"Benue State", "BE"}, {"Borno State", "BO"},
		{"Cross River State", "CR"}, {"Delta State", "DE"}, {"Ebonyi State", "EB"}, {"Edo State", "ED"},
		{"Ekiti State", "EK"}, {"Enugu State", "EN"}, {"FCT Abuja", "FC"}, {"Gombe State", "GO"},
		{"Imo State", "IM"}, {"Jigawa State", "JI"}, {"Kaduna State", "KD"}, {"Kano State", "KN"},
		{"Katsina State", "KT"}, {"Kebbi State", "KE"}, {"Kogi State", "KO"}, {"Kwara State", "KW"},
		{"Lagos State", "LA"}, {"Nasarawa State", "NA"}, {"Niger State", "NI"}, {"Ogun State", "OG"},
		{"Ondo State", "ON"}, {"Osun State", "OS"}, {"Oyo State", "OY"}, {"Plateau State", "PL"},
		{"Rivers State", "RI"}, {"Sokoto State", "SO"}, {"Taraba State", "TA"}, {"Yobe State", "YO"},
		{"Zamfara State", "ZA"},
	}

	for _, state := range states {
		issuer := models.GovernmentBondIssuer{
			IssuerType:  models.IssuerTypeState,
			IssuerName:  state.Name,
			IssuerCode:  state.Code,
			IsEligible:  false, // States start as not eligible until requirements met
			CircularRef: "PENCOM/CIR/PSP/12/02",
		}
		database.DB.Where("issuer_code = ?", state.Code).FirstOrCreate(&issuer)
	}

	return nil
}
