package services

import (
	"fmt"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PartXIIGapService handles gap closure validations for Part XII
type PartXIIGapService struct {
	regConfig *RegConfigService
}

// NewPartXIIGapService creates a new instance
func NewPartXIIGapService() *PartXIIGapService {
	return &PartXIIGapService{
		regConfig: GetRegConfigService(),
	}
}

// ==========================================
// SEC RATING AGENCY VALIDATION (Gap 11)
// ==========================================

// ValidateRatingAgency checks if the rating agency is SEC-registered and valid
func (s *PartXIIGapService) ValidateRatingAgency(tenantID uuid.UUID, agencyCode string) (bool, string, error) {
	db := database.GetDB()

	var agency models.SECRatingAgency
	err := db.Where("tenant_id = ? AND agency_code = ?", tenantID, agencyCode).First(&agency).Error

	if err != nil {
		return false, fmt.Sprintf("Rating agency '%s' not found in SEC registry", agencyCode), nil
	}

	if !agency.IsActive {
		return false, fmt.Sprintf("Rating agency '%s' is not active", agencyCode), nil
	}

	if !agency.IsLicenseValid() {
		return false, fmt.Sprintf("Rating agency '%s' SEC license expired on %s", agencyCode, agency.LicenseExpiry.Format("2006-01-02")), nil
	}

	return true, "", nil
}

// GetApprovedRatingAgencies returns all active SEC-registered agencies
func (s *PartXIIGapService) GetApprovedRatingAgencies(tenantID uuid.UUID) ([]models.SECRatingAgency, error) {
	db := database.GetDB()

	var agencies []models.SECRatingAgency
	err := db.Where("tenant_id = ? AND is_active = ? AND license_expiry > ?",
		tenantID, true, time.Now()).
		Order("agency_name").
		Find(&agencies).Error

	return agencies, err
}

// ==========================================
// LISTING VERIFICATION (Gap 3)
// ==========================================

// CategoriesRequiringListing returns categories that must be listed
func (s *PartXIIGapService) CategoriesRequiringListing() []string {
	return []string{
		"CORPORATE_BONDS",   // Section 86(c)
		"DEBENTURES",        // Section 86(c)
		"PREFERENCE_SHARES", // Section 86(c)
		"ORDINARY_SHARES",   // Section 86(d)
		"CLOSED_END_FUNDS",  // Section 86(f)
		"HYBRID_FUNDS",      // Section 86(f)
	}
}

// ValidateListing checks if an instrument is properly listed
func (s *PartXIIGapService) ValidateListing(tenantID, instrumentID uuid.UUID, category string) (bool, string, error) {
	// Check if category requires listing
	requiresListing := false
	for _, cat := range s.CategoriesRequiringListing() {
		if cat == category {
			requiresListing = true
			break
		}
	}

	if !requiresListing {
		return true, "", nil // No listing required
	}

	db := database.GetDB()

	// Check for active listing
	var listing models.ExchangeListing
	err := db.Where("tenant_id = ? AND instrument_id = ? AND is_listed = ? AND is_suspended = ?",
		tenantID, instrumentID, true, false).First(&listing).Error

	if err != nil {
		return false, "Instrument not listed on any ISA-registered exchange (Section 86)", nil
	}

	// Verify exchange is ISA-registered
	var exchange models.RegisteredExchange
	err = db.Where("exchange_code = ? AND is_active = ?", listing.ExchangeCode, true).First(&exchange).Error

	if err != nil {
		return false, fmt.Sprintf("Exchange '%s' not ISA-registered", listing.ExchangeCode), nil
	}

	return true, "", nil
}

// ==========================================
// RELATED PARTY VALIDATION (Gap 7, 8, 9)
// ==========================================

// CheckRelatedPartyTransaction validates sale/purchase against related parties
func (s *PartXIIGapService) CheckRelatedPartyTransaction(tenantID, pfaID uuid.UUID, counterpartyName string, transactionType string) (bool, []string, error) {
	db := database.GetDB()

	var violations []string

	// Check if counterparty is in restricted parties list
	var restricted models.PensionRestrictedParty
	err := db.Where("tenant_id = ? AND pfa_id = ? AND entity_name = ? AND is_active = ?",
		tenantID, pfaID, counterpartyName, true).First(&restricted).Error

	if err == nil {
		// Found in restricted list
		if transactionType == "SALE" {
			violations = append(violations, fmt.Sprintf("Cannot sell to %s (%s) - Section 89(a)", counterpartyName, restricted.PartyType))
		} else if transactionType == "PURCHASE" {
			violations = append(violations, fmt.Sprintf("Cannot purchase from %s (%s) - Section 89(b)", counterpartyName, restricted.PartyType))
		}
	}

	// Check related party relationships (including spouses)
	var relationships []models.RelatedPartyRelationship
	db.Where("tenant_id = ? AND related_to_name = ? AND is_active = ?",
		tenantID, counterpartyName, true).Find(&relationships)

	for _, rel := range relationships {
		switch rel.RelationType {
		case models.RelationSpouse:
			if transactionType == "SALE" {
				violations = append(violations, fmt.Sprintf("Cannot sell to spouse of %s - Section 89(a)(iv)", rel.PersonName))
			} else {
				violations = append(violations, fmt.Sprintf("Cannot purchase from spouse of %s - Section 89(b)", rel.PersonName))
			}
		case models.RelationDirector, models.RelationEmployee:
			if transactionType == "SALE" {
				violations = append(violations, fmt.Sprintf("Cannot sell to %s (%s) - Section 89(a)", counterpartyName, rel.RelationType))
			} else {
				violations = append(violations, fmt.Sprintf("Cannot purchase from %s (%s) - Section 89(b)", counterpartyName, rel.RelationType))
			}
		case models.RelationAffiliate, models.RelationSubsidiary:
			if transactionType == "SALE" {
				violations = append(violations, fmt.Sprintf("Cannot sell to affiliate %s - Section 89(a)(ii)", counterpartyName))
			} else {
				violations = append(violations, fmt.Sprintf("Cannot purchase from affiliate %s - Section 89(b)", counterpartyName))
			}
		}
	}

	return len(violations) == 0, violations, nil
}

// AddRelatedPartyRelationship creates a relationship record
func (s *PartXIIGapService) AddRelatedPartyRelationship(rel *models.RelatedPartyRelationship) error {
	db := database.GetDB()
	rel.ID = uuid.New()
	rel.EffectiveFrom = time.Now()
	rel.IsActive = true
	return db.Create(rel).Error
}

// ==========================================
// OFFSHORE APPROVAL (Gap 6)
// ==========================================

// GetCurrentOffshoreLimit returns the approved offshore limit for a fund type
func (s *PartXIIGapService) GetCurrentOffshoreLimit(tenantID uuid.UUID, fundType string) (float64, *models.OffshoreApproval, error) {
	db := database.GetDB()

	// First check for approved override
	var approval models.OffshoreApproval
	err := db.Where("tenant_id = ? AND fund_type = ? AND status = ? AND effective_from <= ? AND (effective_to IS NULL OR effective_to > ?)",
		tenantID, fundType, "APPROVED", time.Now(), time.Now()).
		Order("effective_from DESC").
		First(&approval).Error

	if err == nil {
		return approval.ApprovedLimit, &approval, nil
	}

	// Fall back to config default
	limit := s.regConfig.GetOffshoreLimitForFund(tenantID, fundType)
	return limit, nil, nil
}

// ==========================================
// PENALTY DISTRIBUTION (Gap 15)
// ==========================================

// CalculatePenaltyDistribution calculates shares for each beneficiary
func (s *PartXIIGapService) CalculatePenaltyDistribution(penalty *models.PensionInvestmentPenalty) (*models.PenaltyDistribution, []models.BeneficiaryShare, error) {
	db := database.GetDB()

	// Get the fund from the penalty
	var check models.PensionInvestmentCheck
	if err := db.Where("id = ?", penalty.InstrumentID).First(&check).Error; err != nil {
		return nil, nil, err
	}

	// Get all RSA accounts in the fund
	var rsaAccounts []models.PensionRSAAccount
	if err := db.Where("fund_id = ?", check.FundID).Find(&rsaAccounts).Error; err != nil {
		return nil, nil, err
	}

	// Calculate total units
	var totalUnits float64
	for _, rsa := range rsaAccounts {
		totalUnits += rsa.TotalUnits
	}

	if totalUnits == 0 {
		return nil, nil, fmt.Errorf("no units in fund to distribute to")
	}

	// Create distribution record
	amountPerUnit := penalty.InvestmentProfit / totalUnits
	distribution := &models.PenaltyDistribution{
		ID:                uuid.New(),
		TenantID:          penalty.TenantID,
		PenaltyID:         penalty.ID,
		TotalForfeiture:   penalty.InvestmentProfit,
		DistributionDate:  time.Now(),
		DistributionBasis: "PRO_RATA",
		FundID:            check.FundID,
		TotalUnits:        totalUnits,
		AmountPerUnit:     amountPerUnit,
		Status:            "CALCULATED",
	}

	// Calculate individual shares
	var shares []models.BeneficiaryShare
	for _, rsa := range rsaAccounts {
		share := models.BeneficiaryShare{
			ID:             uuid.New(),
			DistributionID: distribution.ID,
			ContributorID:  rsa.ContributorID,
			RSAAccountID:   rsa.ID,
			Units:          rsa.TotalUnits,
			ShareAmount:    rsa.TotalUnits * amountPerUnit,
		}
		shares = append(shares, share)
	}

	return distribution, shares, nil
}

// SavePenaltyDistribution saves the distribution and shares
func (s *PartXIIGapService) SavePenaltyDistribution(distribution *models.PenaltyDistribution, shares []models.BeneficiaryShare) error {
	db := database.GetDB()

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(distribution).Error; err != nil {
			return err
		}

		for _, share := range shares {
			if err := tx.Create(&share).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// ==========================================
// PENCOM CIRCULAR TRACKING (Gap 13)
// ==========================================

// GetActiveCirculars returns active circulars from PenCom
func (s *PartXIIGapService) GetActiveCirculars(category string) ([]models.PenComCircular, error) {
	db := database.GetDB()

	query := db.Where("is_active = ? AND effective_date <= ? AND (expiry_date IS NULL OR expiry_date > ?)",
		true, time.Now(), time.Now())

	if category != "" {
		query = query.Where("category = ?", category)
	}

	var circulars []models.PenComCircular
	err := query.Order("effective_date DESC").Find(&circulars).Error

	return circulars, err
}

// GetPendingCirculars returns circulars that need OPA policy updates
func (s *PartXIIGapService) GetPendingCirculars() ([]models.PenComCircular, error) {
	db := database.GetDB()

	var circulars []models.PenComCircular
	err := db.Where("requires_opa_update = ? AND is_complied = ?", true, false).
		Order("effective_date").
		Find(&circulars).Error

	return circulars, err
}

// SeedDefaultData seeds default SEC rating agencies and exchanges
func (s *PartXIIGapService) SeedDefaultData(tenantID uuid.UUID) error {
	db := database.GetDB()

	// Seed Nigerian SEC-registered rating agencies
	agencies := []models.SECRatingAgency{
		{TenantID: tenantID, AgencyCode: "AGUSTO", AgencyName: "Agusto & Co. Limited", SECRegNumber: "SEC/07/001", LicenseDate: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), LicenseExpiry: time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), IsActive: true, SupportsCredit: true},
		{TenantID: tenantID, AgencyCode: "GCR", AgencyName: "Global Credit Rating Co.", SECRegNumber: "SEC/07/002", LicenseDate: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), LicenseExpiry: time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), IsActive: true, SupportsCredit: true},
		{TenantID: tenantID, AgencyCode: "DATAPRO", AgencyName: "DataPro Limited", SECRegNumber: "SEC/07/003", LicenseDate: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), LicenseExpiry: time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), IsActive: true, SupportsCredit: true},
		{TenantID: tenantID, AgencyCode: "FITCH", AgencyName: "Fitch Ratings", SECRegNumber: "SEC/07/004", LicenseDate: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), LicenseExpiry: time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), IsActive: true, SupportsCredit: true},
	}

	for _, agency := range agencies {
		var existing models.SECRatingAgency
		if db.Where("tenant_id = ? AND agency_code = ?", tenantID, agency.AgencyCode).First(&existing).RowsAffected == 0 {
			agency.ID = uuid.New()
			db.Create(&agency)
		}
	}

	// Seed Nigerian registered exchanges
	exchanges := []models.RegisteredExchange{
		{ExchangeCode: "NGX", ExchangeName: "Nigerian Exchange Limited", Country: "Nigeria", ISARegNumber: "ISA/EX/001", ExchangeType: "STOCK", IsActive: true},
		{ExchangeCode: "NASD", ExchangeName: "NASD OTC Securities Exchange", Country: "Nigeria", ISARegNumber: "ISA/EX/002", ExchangeType: "OTC", IsActive: true},
		{ExchangeCode: "FMDQ", ExchangeName: "FMDQ Securities Exchange", Country: "Nigeria", ISARegNumber: "ISA/EX/003", ExchangeType: "DEBT", IsActive: true},
	}

	for _, exchange := range exchanges {
		var existing models.RegisteredExchange
		if db.Where("exchange_code = ?", exchange.ExchangeCode).First(&existing).RowsAffected == 0 {
			exchange.ID = uuid.New()
			exchange.ISARegDate = time.Now()
			db.Create(&exchange)
		}
	}

	return nil
}
