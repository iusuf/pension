package services

import (
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

type PensionMemberService struct{}

func NewPensionMemberService() *PensionMemberService {
	return &PensionMemberService{}
}

// RegisterContributor creates a new RSA holder with optional NOK and Employer details
func (s *PensionMemberService) RegisterContributor(data models.PensionContributor, nok []models.PensionNextOfKin) (models.PensionContributor, error) {
	tx := database.DB.Begin()

	// 1. Create Contributor
	if err := tx.Create(&data).Error; err != nil {
		tx.Rollback()
		return data, err
	}

	// 2. Add Next of Kin
	for i := range nok {
		nok[i].ContributorID = data.ID
		if err := tx.Create(&nok[i]).Error; err != nil {
			tx.Rollback()
			return data, err
		}
	}

	// 3. Create Default RSA Account (if FundType selected)
	if data.CurrentFundTypeID != nil {
		// Find default Fund for this Type (Logic simplified: Pick first active fund of this type)
		var fund models.PensionFund
		if err := tx.Where("fund_type_id = ?", *data.CurrentFundTypeID).First(&fund).Error; err == nil {
			rsa := models.PensionRSAAccount{
				ContributorID: data.ID,
				FundID:        fund.ID,
				TotalUnits:    0,
				UnitPrice:     fund.UnitPrice,
				CurrentValue:  0,
			}
			if err := tx.Create(&rsa).Error; err != nil {
				tx.Rollback()
				return data, err
			}
		}
	}

	return data, tx.Commit().Error
}

// GetProfile fetches full contributor details including Employer, NOK, and Documents
func (s *PensionMemberService) GetProfile(id uuid.UUID) (models.PensionContributor, error) {
	var contributor models.PensionContributor
	err := database.DB.Preload("Employer").
		Preload("NextOfKins").
		Preload("Documents").
		Preload("CurrentFundType"). // Assuming relation exists or added
		First(&contributor, id).Error
	return contributor, err
}

// UpdateProfile allows updating permissible fields
func (s *PensionMemberService) UpdateProfile(id uuid.UUID, updates map[string]interface{}) (models.PensionContributor, error) {
	var contributor models.PensionContributor
	if err := database.DB.First(&contributor, id).Error; err != nil {
		return contributor, err
	}

	// Filter restricted fields if necessary (already done by controller DTO usually)
	if err := database.DB.Model(&contributor).Updates(updates).Error; err != nil {
		return contributor, err
	}

	return s.GetProfile(id)
}

// AddNextOfKin adds a beneficiary
func (s *PensionMemberService) AddNextOfKin(nok models.PensionNextOfKin) (models.PensionNextOfKin, error) {
	err := database.DB.Create(&nok).Error
	return nok, err
}

// UploadDocument records a KYC document
func (s *PensionMemberService) UploadDocument(doc models.PensionRegistrationDocument) (models.PensionRegistrationDocument, error) {
	// In a real scenario, we'd handle file storage here or in controller.
	// Here we just save the metadata record.
	err := database.DB.Create(&doc).Error
	return doc, err
}

// VerifyDocument (Admin only)
func (s *PensionMemberService) VerifyDocument(docID uuid.UUID, verifierID uuid.UUID, status string) error {
	return database.DB.Model(&models.PensionRegistrationDocument{}).
		Where("id = ?", docID).
		Updates(map[string]interface{}{
			"status":      status,
			"verified_by": verifierID,
		}).Error
}

// CreateEmployer registers a new employer
func (s *PensionMemberService) CreateEmployer(employer models.PensionEmployer) (models.PensionEmployer, error) {
	err := database.DB.Create(&employer).Error
	return employer, err
}

func (s *PensionMemberService) GetEmployer(id uuid.UUID) (models.PensionEmployer, error) {
	var emp models.PensionEmployer
	err := database.DB.First(&emp, id).Error
	return emp, err
}

// ContributorListItem is a DTO for contributor listing
type ContributorListItem struct {
	ID           uuid.UUID `json:"id"`
	RSAPIN       string    `json:"rsa_pin"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	PhoneNumber  string    `json:"phone_number"`
	EmployerName string    `json:"employer_name"`
	FundType     string    `json:"fund_type"`
	TotalUnits   float64   `json:"total_units"`
	UnitPrice    float64   `json:"unit_price"`
	CurrentValue float64   `json:"current_value"`
	Status       string    `json:"status"`
	CreatedAt    string    `json:"created_at"`
}

// ContributorListResponse wraps paginated results
type ContributorListResponse struct {
	Data       []ContributorListItem `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// GetContributors returns a paginated list of contributors with search
func (s *PensionMemberService) GetContributors(tenantID uuid.UUID, search string, page, pageSize int) (ContributorListResponse, error) {
	var result ContributorListResponse
	result.Page = page
	result.PageSize = pageSize

	query := database.DB.Model(&models.PensionContributor{}).
		Select(`
			pension_contributors.id,
			pension_contributors.pencom_id as rsa_pin,
			pension_contributors.first_name,
			pension_contributors.last_name,
			'' as email,
			'' as phone_number,
			'' as status,
			pension_contributors.created_at,
			COALESCE(pension_employers.name, '') as employer_name,
			COALESCE(pension_fund_types.name, '') as fund_type,
			COALESCE(pension_rsa_accounts.total_units, 0) as total_units,
			COALESCE(pension_rsa_accounts.unit_price, 0) as unit_price,
			COALESCE(pension_rsa_accounts.current_value, 0) as current_value
		`).
		Joins("LEFT JOIN pension_employers ON pension_contributors.employer_id = pension_employers.id").
		Joins("LEFT JOIN pension_fund_types ON pension_contributors.current_fund_type_id = pension_fund_types.id").
		Joins("LEFT JOIN pension_rsa_accounts ON pension_contributors.id = pension_rsa_accounts.contributor_id").
		Where("pension_contributors.tenant_id = ?", tenantID)

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where(
			"pension_contributors.pencom_id ILIKE ? OR pension_contributors.first_name ILIKE ? OR pension_contributors.last_name ILIKE ? OR pension_employers.name ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	// Count total
	query.Count(&result.Total)

	// Calculate total pages
	if result.Total > 0 {
		result.TotalPages = int((result.Total + int64(pageSize) - 1) / int64(pageSize))
	}

	// Fetch paginated data
	offset := (page - 1) * pageSize
	var items []ContributorListItem
	err := query.Order("pension_contributors.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&items).Error

	result.Data = items
	return result, err
}

// ContributorBalanceResponse is the balance summary for a contributor
type ContributorBalanceResponse struct {
	ContributorID   uuid.UUID `json:"contributor_id"`
	RSAPIN          string    `json:"rsa_pin"`
	FullName        string    `json:"full_name"`
	FundType        string    `json:"fund_type"`
	FundName        string    `json:"fund_name"`
	TotalUnits      float64   `json:"total_units"`
	UnitPrice       float64   `json:"unit_price"`
	CurrentValue    float64   `json:"current_value"`
	TotalContribs   float64   `json:"total_contributions"`
	EmployeeContrib float64   `json:"employee_contribution"`
	EmployerContrib float64   `json:"employer_contribution"`
	LastContribDate string    `json:"last_contribution_date"`
}

// GetContributorBalance returns the RSA balance summary
func (s *PensionMemberService) GetContributorBalance(contributorID uuid.UUID) (ContributorBalanceResponse, error) {
	var result ContributorBalanceResponse

	// Get contributor
	var contributor models.PensionContributor
	if err := database.DB.First(&contributor, contributorID).Error; err != nil {
		return result, err
	}

	result.ContributorID = contributor.ID
	result.RSAPIN = contributor.PencomID
	result.FullName = contributor.FirstName + " " + contributor.LastName

	// Get RSA account
	var rsa models.PensionRSAAccount
	if err := database.DB.Where("contributor_id = ?", contributorID).First(&rsa).Error; err == nil {
		result.TotalUnits = rsa.TotalUnits
		result.UnitPrice = rsa.UnitPrice
		result.CurrentValue = rsa.CurrentValue
		// Get fund name
		var fund models.PensionFund
		if database.DB.First(&fund, rsa.FundID).Error == nil {
			result.FundName = fund.Name
		}
	}

	// Get fund type name if exists
	if contributor.CurrentFundTypeID != nil {
		var fundType models.PensionFundType
		if database.DB.First(&fundType, *contributor.CurrentFundTypeID).Error == nil {
			result.FundType = fundType.Name
		}
	}

	// Sum contributions
	type ContribSums struct {
		TotalContrib    float64
		EmployeeContrib float64
		EmployerContrib float64
		LastDate        string
	}
	var sums ContribSums
	// PensionContributionLog doesn't have employee/employer split, only total Amount
	database.DB.Model(&models.PensionContributionLog{}).
		Select("COALESCE(SUM(amount), 0) as total_contrib, 0 as employee_contrib, 0 as employer_contrib, MAX(value_date)::text as last_date").
		Where("contributor_id = ?", contributorID).
		Scan(&sums)

	result.TotalContribs = sums.TotalContrib
	result.EmployeeContrib = sums.EmployeeContrib
	result.EmployerContrib = sums.EmployerContrib
	result.LastContribDate = sums.LastDate

	return result, nil
}

// ContributionHistoryItem represents a single contribution record
type ContributionHistoryItem struct {
	ID             uuid.UUID `json:"id"`
	ValueDate      string    `json:"value_date"`
	Amount         float64   `json:"amount"`
	EmployeeAmount float64   `json:"employee_amount"`
	EmployerAmount float64   `json:"employer_amount"`
	UnitsAllocated float64   `json:"units_allocated"`
	UnitPrice      float64   `json:"unit_price"`
	Source         string    `json:"source"`
	Reference      string    `json:"reference"`
	Status         string    `json:"status"`
}

// ContributionHistoryResponse wraps paginated contribution history
type ContributionHistoryResponse struct {
	Data       []ContributionHistoryItem `json:"data"`
	Total      int64                     `json:"total"`
	Page       int                       `json:"page"`
	PageSize   int                       `json:"page_size"`
	TotalPages int                       `json:"total_pages"`
}

// GetContributorContributions returns paginated contribution history
func (s *PensionMemberService) GetContributorContributions(contributorID uuid.UUID, page, pageSize int) (ContributionHistoryResponse, error) {
	var result ContributionHistoryResponse
	result.Page = page
	result.PageSize = pageSize

	query := database.DB.Model(&models.PensionContributionLog{}).
		Where("contributor_id = ?", contributorID)

	// Count total
	query.Count(&result.Total)

	// Calculate total pages
	if result.Total > 0 {
		result.TotalPages = int((result.Total + int64(pageSize) - 1) / int64(pageSize))
	}

	// Fetch paginated data
	offset := (page - 1) * pageSize
	var contributions []models.PensionContributionLog
	if err := query.Order("value_date DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&contributions).Error; err != nil {
		return result, err
	}

	// Map to DTO - PensionContributionLog has different fields
	for _, c := range contributions {
		result.Data = append(result.Data, ContributionHistoryItem{
			ID:             c.ID,
			ValueDate:      c.ValueDate.Format("2006-01-02"),
			Amount:         c.Amount,
			EmployeeAmount: 0, // Not tracked separately in this model
			EmployerAmount: 0, // Not tracked separately in this model
			UnitsAllocated: c.UnitsCreated,
			UnitPrice:      c.UnitPrice,
			Source:         "", // Not in this model
			Reference:      c.BatchID.String(),
			Status:         c.Status,
		})
	}

	return result, nil
}
