package services

import (
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
)

// PencomFeeService manages PENCOM fee rates per Circular PenCom/TECH/ISD/2018/71
type PencomFeeService struct{}

func NewPencomFeeService() *PencomFeeService {
	return &PencomFeeService{}
}

// GetActiveFeeRate gets the active fee rate for a specific entity type, fund type, and scheme type
func (s *PencomFeeService) GetActiveFeeRate(entityTypeCode, fundTypeCode, schemeTypeCode string) (*models.PensionFeeStructure, error) {
	var fee models.PensionFeeStructure
	now := time.Now()

	query := database.DB.
		Preload("EntityType").
		Preload("BasisType").
		Preload("SchemeType").
		Joins("JOIN pension_fee_entity_types ON pension_fee_entity_types.id = pension_fee_structures.entity_type_id").
		Where("pension_fee_entity_types.code = ?", entityTypeCode).
		Where("pension_fee_structures.is_active = ?", true).
		Where("pension_fee_structures.effective_from <= ?", now).
		Where("(pension_fee_structures.effective_to IS NULL OR pension_fee_structures.effective_to > ?)", now)

	if fundTypeCode != "" {
		var fundType models.PensionFundType
		if err := database.DB.Where("code = ?", fundTypeCode).First(&fundType).Error; err == nil {
			query = query.Where("pension_fee_structures.fund_type_id = ?", fundType.ID)
		}
	}

	if schemeTypeCode != "" {
		query = query.Joins("JOIN pension_fee_scheme_types ON pension_fee_scheme_types.id = pension_fee_structures.scheme_type_id").
			Where("pension_fee_scheme_types.code = ?", schemeTypeCode)
	}

	if err := query.First(&fee).Error; err != nil {
		return nil, err
	}
	return &fee, nil
}

// SeedPencomFeeRates seeds the PENCOM fee rates per Circular PenCom/TECH/ISD/2018/71
// This should be called after seeding lookup tables
func (s *PencomFeeService) SeedPencomFeeRates() error {
	// Get lookup table IDs
	var pfaEntity, pfcEntity, pencomEntity models.PensionFeeEntityType
	var assetBasis, incomeBasis models.PensionFeeBasisType
	var rsaScheme models.PensionFeeSchemeType

	if err := database.DB.Where("code = ?", "PFA").First(&pfaEntity).Error; err != nil {
		return err
	}
	if err := database.DB.Where("code = ?", "PFC").First(&pfcEntity).Error; err != nil {
		return err
	}
	if err := database.DB.Where("code = ?", "PENCOM").First(&pencomEntity).Error; err != nil {
		return err
	}
	if err := database.DB.Where("code = ?", "ASSET_BASED").First(&assetBasis).Error; err != nil {
		return err
	}
	if err := database.DB.Where("code = ?", "INCOME_BASED").First(&incomeBasis).Error; err != nil {
		return err
	}
	if err := database.DB.Where("code = ?", "RSA").First(&rsaScheme).Error; err != nil {
		return err
	}

	// Get fund types
	var fundI, fundII, fundIII, fundIV models.PensionFundType
	database.DB.Where("code = ?", "FUND_I").First(&fundI)
	database.DB.Where("code = ?", "FUND_II").First(&fundII)
	database.DB.Where("code = ?", "FUND_III").First(&fundIII)
	database.DB.Where("code = ?", "FUND_IV").First(&fundIV)

	circularRef := "PenCom/TECH/ISD/2018/71"

	// Helper function to create/update fee structure
	createFee := func(desc, feeType string, entityID, basisID uuid.UUID, fundTypeID *uuid.UUID, schemeTypeID *uuid.UUID, rate float64, effectiveFrom time.Time, effectiveTo *time.Time) {
		fee := models.PensionFeeStructure{
			Description:   desc,
			FeeType:       feeType,
			EntityTypeID:  entityID,
			BasisTypeID:   basisID,
			FundTypeID:    fundTypeID,
			SchemeTypeID:  schemeTypeID,
			RatePercent:   rate,
			EffectiveFrom: effectiveFrom,
			EffectiveTo:   effectiveTo,
			IsActive:      effectiveTo == nil,
			CircularRef:   circularRef,
		}
		database.DB.Where("description = ? AND effective_from = ?", desc, effectiveFrom).FirstOrCreate(&fee)
	}

	// Parse dates
	jul2018 := time.Date(2018, 7, 1, 0, 0, 0, 0, time.UTC)
	jan2019 := time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)
	jan2020 := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	// Fund I Rates (Asset-Based)
	// Effective 1-Jul-18: PFA 1.6%, PFC 0.4%, PENCOM 0.25%
	createFee("Fund I PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 1.6000, jul2018, &jan2019)
	createFee("Fund I PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 0.4000, jul2018, &jan2019)
	createFee("Fund I PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 0.2500, jul2018, &jan2019)

	// Effective 1-Jan-19: PFA 1.5%, PFC 0.3%, PENCOM 0.225%
	createFee("Fund I PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 1.5000, jan2019, nil)
	createFee("Fund I PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 0.3000, jan2019, nil)
	createFee("Fund I PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundI.ID, &rsaScheme.ID, 0.2250, jan2019, nil)

	// Fund II Rates (Asset-Based) - 3 tiers
	// 1-Jul-18: PFA 1.4%, PFC 0.3%, PENCOM 0.225%
	createFee("Fund II PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 1.4000, jul2018, &jan2019)
	createFee("Fund II PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.3000, jul2018, &jan2019)
	createFee("Fund II PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.2250, jul2018, &jan2019)

	// 1-Jan-19: PFA 1.3%, PFC 0.275%, PENCOM 0.215%
	createFee("Fund II PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 1.3000, jan2019, &jan2020)
	createFee("Fund II PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.2750, jan2019, &jan2020)
	createFee("Fund II PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.2150, jan2019, &jan2020)

	// 1-Jan-20 (Current): PFA 1.2%, PFC 0.25%, PENCOM 0.2%
	createFee("Fund II PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 1.2000, jan2020, nil)
	createFee("Fund II PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.2500, jan2020, nil)
	createFee("Fund II PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundII.ID, &rsaScheme.ID, 0.2000, jan2020, nil)

	// Fund III Rates (Asset-Based) - 3 tiers
	// 1-Jul-18: PFA 1.3%, PFC 0.275%, PENCOM 0.225%
	createFee("Fund III PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 1.3000, jul2018, &jan2019)
	createFee("Fund III PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.2750, jul2018, &jan2019)
	createFee("Fund III PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.2250, jul2018, &jan2019)

	// 1-Jan-19: PFA 1.2%, PFC 0.25%, PENCOM 0.2%
	createFee("Fund III PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 1.2000, jan2019, &jan2020)
	createFee("Fund III PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.2500, jan2019, &jan2020)
	createFee("Fund III PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.2000, jan2019, &jan2020)

	// 1-Jan-20 (Current): PFA 1.1%, PFC 0.225%, PENCOM 0.175%
	createFee("Fund III PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 1.1000, jan2020, nil)
	createFee("Fund III PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.2250, jan2020, nil)
	createFee("Fund III PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, assetBasis.ID, &fundIII.ID, &rsaScheme.ID, 0.1750, jan2020, nil)

	// Fund IV Rates (INCOME-BASED - % of monthly pension income)
	// 1-Jul-18: PFA 5%, PFC 1.5%, PENCOM 1%
	createFee("Fund IV PFA Fee", "MANAGEMENT_FEE", pfaEntity.ID, incomeBasis.ID, &fundIV.ID, &rsaScheme.ID, 5.0000, jul2018, nil)
	createFee("Fund IV PFC Fee", "CUSTODIAN_FEE", pfcEntity.ID, incomeBasis.ID, &fundIV.ID, &rsaScheme.ID, 1.5000, jul2018, nil)
	createFee("Fund IV PENCOM Fee", "REGULATORY_FEE", pencomEntity.ID, incomeBasis.ID, &fundIV.ID, &rsaScheme.ID, 1.0000, jul2018, nil)

	return nil
}

// GetAllFeeRates returns all fee rates with relationships preloaded
func (s *PencomFeeService) GetAllFeeRates() ([]models.PensionFeeStructure, error) {
	var fees []models.PensionFeeStructure
	err := database.DB.
		Preload("EntityType").
		Preload("BasisType").
		Preload("SchemeType").
		Order("effective_from DESC").
		Find(&fees).Error
	return fees, err
}

// GetCurrentFeeRates returns only currently active fee rates
func (s *PencomFeeService) GetCurrentFeeRates() ([]models.PensionFeeStructure, error) {
	var fees []models.PensionFeeStructure
	now := time.Now()
	err := database.DB.
		Preload("EntityType").
		Preload("BasisType").
		Preload("SchemeType").
		Where("is_active = ?", true).
		Where("effective_from <= ?", now).
		Where("(effective_to IS NULL OR effective_to > ?)", now).
		Order("fund_type_id, entity_type_id").
		Find(&fees).Error
	return fees, err
}

// CalculateTotalFee calculates total fee for a fund based on active rates
func (s *PencomFeeService) CalculateTotalFee(fundTypeCode string, basisAmount float64) (map[string]float64, error) {
	result := map[string]float64{
		"pfa_fee":    0,
		"pfc_fee":    0,
		"pencom_fee": 0,
		"total_fee":  0,
	}

	fees, err := s.GetCurrentFeeRates()
	if err != nil {
		return result, err
	}

	var fundType models.PensionFundType
	if err := database.DB.Where("code = ?", fundTypeCode).First(&fundType).Error; err != nil {
		return result, err
	}

	for _, fee := range fees {
		if fee.FundTypeID != nil && *fee.FundTypeID == fundType.ID {
			feeAmount := basisAmount * (fee.RatePercent / 100.0) / 365.0 // Daily fee
			if fee.EntityType != nil {
				switch fee.EntityType.Code {
				case "PFA":
					result["pfa_fee"] = feeAmount
				case "PFC":
					result["pfc_fee"] = feeAmount
				case "PENCOM":
					result["pencom_fee"] = feeAmount
				}
			}
		}
	}

	result["total_fee"] = result["pfa_fee"] + result["pfc_fee"] + result["pencom_fee"]
	return result, nil
}
