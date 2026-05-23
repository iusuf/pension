package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// REGULATORY CONFIGURATION
// PRA 2014 Configurable Parameters
// ==========================================

// PensionRegConfig stores configurable regulatory parameters
type PensionRegConfig struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Configuration key (unique per tenant)
	ConfigKey   string `gorm:"size:100;not null;uniqueIndex:idx_tenant_config" json:"config_key"`
	ConfigValue string `gorm:"type:text;not null" json:"config_value"` // JSON for complex values
	ValueType   string `gorm:"size:20;not null" json:"value_type"`     // STRING, NUMBER, PERCENT, JSON

	// Regulatory reference
	SectionRef  string `gorm:"size:50" json:"section_ref"` // e.g., Section 89(2)
	Description string `gorm:"type:text" json:"description"`

	// Validity
	EffectiveFrom time.Time  `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	// Audit
	CreatedBy uuid.UUID `gorm:"type:uuid" json:"created_by"`
	UpdatedBy uuid.UUID `gorm:"type:uuid" json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PensionRegConfig
func (PensionRegConfig) TableName() string {
	return "pension_reg_configs"
}

// ==========================================
// COMMON CONFIGURATION KEYS
// ==========================================

const (
	// Section 89(2) - Mortgage Equity
	ConfigMortgageEquityMaxPct = "MORTGAGE_EQUITY_MAX_PCT" // Default: 25

	// Section 91 - Penalties
	ConfigDailyPenaltyAmount = "DAILY_PENALTY_AMOUNT" // Default: 500000

	// Section 87 - Offshore Limits
	ConfigOffshoreLimitFundI   = "OFFSHORE_LIMIT_FUND_I"   // Default: 30
	ConfigOffshoreLimitFundII  = "OFFSHORE_LIMIT_FUND_II"  // Default: 25
	ConfigOffshoreLimitFundIII = "OFFSHORE_LIMIT_FUND_III" // Default: 20
	ConfigOffshoreLimitFundIV  = "OFFSHORE_LIMIT_FUND_IV"  // Default: 10
	ConfigOffshoreLimitFundV   = "OFFSHORE_LIMIT_FUND_V"   // Default: 0
	ConfigOffshoreLimitFundVI  = "OFFSHORE_LIMIT_FUND_VI"  // Default: 25
	ConfigOffshoreLimitFundVII = "OFFSHORE_LIMIT_FUND_VII" // Default: 20

	// Section 90 - Rating Requirements
	ConfigMinRatingCorporateBonds  = "MIN_RATING_CORPORATE_BONDS"  // Default: BBB-
	ConfigMinRatingBankDeposits    = "MIN_RATING_BANK_DEPOSITS"    // Default: A-
	ConfigMinRatingCommercialPaper = "MIN_RATING_COMMERCIAL_PAPER" // Default: A1
	ConfigMinRatingInfrastructure  = "MIN_RATING_INFRASTRUCTURE"   // Default: BBB

	// Section 6 - Investment Limits
	ConfigInfraProjectMinValue = "INFRA_PROJECT_MIN_VALUE" // Default: 10000000000
	ConfigInfraFundMinValue    = "INFRA_FUND_MIN_VALUE"    // Default: 20000000000
	ConfigInfraLocalMinPct     = "INFRA_LOCAL_MIN_PCT"     // Default: 30

	// Variable Income Limits
	ConfigVarIncomeFundI   = "VAR_INCOME_FUND_I"   // Default: 95
	ConfigVarIncomeFundII  = "VAR_INCOME_FUND_II"  // Default: 75
	ConfigVarIncomeFundIII = "VAR_INCOME_FUND_III" // Default: 50
	ConfigVarIncomeFundIV  = "VAR_INCOME_FUND_IV"  // Default: 20
	ConfigVarIncomeFundV   = "VAR_INCOME_FUND_V"   // Default: 0
	ConfigVarIncomeFundVI  = "VAR_INCOME_FUND_VI"  // Default: 95
	ConfigVarIncomeFundVII = "VAR_INCOME_FUND_VII" // Default: 75

	// Private Equity Limits
	ConfigPESingleFundMaxPct = "PE_SINGLE_FUND_MAX_PCT" // Default: 5
	ConfigPEAggregateMaxPct  = "PE_AGGREGATE_MAX_PCT"   // Default: 35

	// Concentration Limits
	ConfigIssuerRatedMaxPct   = "ISSUER_RATED_MAX_PCT"   // Default: 10
	ConfigIssuerUnratedMaxPct = "ISSUER_UNRATED_MAX_PCT" // Default: 5
	ConfigPerIssueMaxPct      = "PER_ISSUE_MAX_PCT"      // Default: 25

	// MBS/ABS
	ConfigMBSMinFaceValue       = "MBS_MIN_FACE_VALUE"       // Default: 10000000000
	ConfigMBSMinCollateralRatio = "MBS_MIN_COLLATERAL_RATIO" // Default: 1.0
)

// DefaultRegConfigs returns the default regulatory configuration values
func DefaultRegConfigs() []PensionRegConfig {
	now := time.Now()
	return []PensionRegConfig{
		// Section 89(2)
		{ConfigKey: ConfigMortgageEquityMaxPct, ConfigValue: "25", ValueType: "PERCENT", SectionRef: "Section 89(2)", Description: "Maximum percentage of RSA balance for mortgage equity withdrawal", EffectiveFrom: now, IsActive: true},

		// Section 91
		{ConfigKey: ConfigDailyPenaltyAmount, ConfigValue: "500000", ValueType: "NUMBER", SectionRef: "Section 91", Description: "Daily penalty amount in Naira for non-compliance", EffectiveFrom: now, IsActive: true},

		// Section 87 - Offshore
		{ConfigKey: ConfigOffshoreLimitFundI, ConfigValue: "30", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund I", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundII, ConfigValue: "25", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund II", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundIII, ConfigValue: "20", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund III", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundIV, ConfigValue: "10", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund IV", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundV, ConfigValue: "0", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund V (non-interest)", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundVI, ConfigValue: "25", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund VI", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigOffshoreLimitFundVII, ConfigValue: "20", ValueType: "PERCENT", SectionRef: "Section 87", Description: "Maximum offshore investment for Fund VII", EffectiveFrom: now, IsActive: true},

		// Section 90 - Ratings
		{ConfigKey: ConfigMinRatingCorporateBonds, ConfigValue: "BBB-", ValueType: "STRING", SectionRef: "Section 90", Description: "Minimum rating for corporate bonds", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigMinRatingBankDeposits, ConfigValue: "A-", ValueType: "STRING", SectionRef: "Section 90", Description: "Minimum rating for bank deposits", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigMinRatingCommercialPaper, ConfigValue: "A1", ValueType: "STRING", SectionRef: "Section 90", Description: "Minimum rating for commercial paper", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigMinRatingInfrastructure, ConfigValue: "BBB", ValueType: "STRING", SectionRef: "Section 90", Description: "Minimum rating for infrastructure", EffectiveFrom: now, IsActive: true},

		// Variable Income
		{ConfigKey: ConfigVarIncomeFundI, ConfigValue: "95", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund I", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundII, ConfigValue: "75", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund II", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundIII, ConfigValue: "50", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund III", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundIV, ConfigValue: "20", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund IV", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundV, ConfigValue: "0", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund V", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundVI, ConfigValue: "95", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund VI", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigVarIncomeFundVII, ConfigValue: "75", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum variable income for Fund VII", EffectiveFrom: now, IsActive: true},

		// PE Limits
		{ConfigKey: ConfigPESingleFundMaxPct, ConfigValue: "5", ValueType: "PERCENT", SectionRef: "Section 6.2.10", Description: "Maximum single PE fund allocation", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigPEAggregateMaxPct, ConfigValue: "35", ValueType: "PERCENT", SectionRef: "Section 6.2.10", Description: "Maximum aggregate PE exposure", EffectiveFrom: now, IsActive: true},

		// Concentration
		{ConfigKey: ConfigIssuerRatedMaxPct, ConfigValue: "10", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum per-issuer exposure for rated instruments", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigIssuerUnratedMaxPct, ConfigValue: "5", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum per-issuer exposure for unrated instruments", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigPerIssueMaxPct, ConfigValue: "25", ValueType: "PERCENT", SectionRef: "Section 6", Description: "Maximum per-issue exposure (% of total issue)", EffectiveFrom: now, IsActive: true},

		// Infrastructure
		{ConfigKey: ConfigInfraProjectMinValue, ConfigValue: "10000000000", ValueType: "NUMBER", SectionRef: "Section 6.2.4", Description: "Minimum infrastructure project value (N10bn)", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigInfraFundMinValue, ConfigValue: "20000000000", ValueType: "NUMBER", SectionRef: "Section 6.2.4", Description: "Minimum infrastructure fund value (N20bn)", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigInfraLocalMinPct, ConfigValue: "30", ValueType: "PERCENT", SectionRef: "Section 6.2.4", Description: "Minimum Nigeria investment for infrastructure", EffectiveFrom: now, IsActive: true},

		// MBS/ABS
		{ConfigKey: ConfigMBSMinFaceValue, ConfigValue: "10000000000", ValueType: "NUMBER", SectionRef: "Section 6.2.5", Description: "Minimum MBS/ABS face value (N10bn)", EffectiveFrom: now, IsActive: true},
		{ConfigKey: ConfigMBSMinCollateralRatio, ConfigValue: "1.0", ValueType: "NUMBER", SectionRef: "Section 6.2.5", Description: "Minimum collateral ratio for MBS/ABS", EffectiveFrom: now, IsActive: true},
	}
}
