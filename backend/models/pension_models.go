package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ==========================================
// INSTITUTIONAL FRAMEWORK & SCHEMES
// ==========================================

// PensionAdminType defines whether an admin is a PFA (Public) or CPFA (Closed)
type PensionAdminType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // 'PFA', 'CPFA'
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PensionAdministrator links a Tenant to a Pension Admin Type
type PensionAdministrator struct {
	ID            uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	AdminTypeID   uuid.UUID        `gorm:"type:uuid;not null" json:"admin_type_id"`
	AdminType     PensionAdminType `gorm:"foreignKey:AdminTypeID" json:"admin_type"`
	LicenseNumber string           `gorm:"not null" json:"license_number"`
}

// PensionCustodian (PFC) - The entity holding the assets
type PensionCustodian struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name          string         `gorm:"not null" json:"name"`
	LicenseNumber string         `gorm:"not null" json:"license_number"`
	ContactInfo   datatypes.JSON `gorm:"type:jsonb" json:"contact_info"` // Address, Email, API Endpoint
}

// PensionGlobalCustodian - Third party foreign custodians
type PensionGlobalCustodian struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name           string    `gorm:"not null" json:"name"`
	CountryCode    string    `gorm:"size:3" json:"country_code"`      // ISO 3166-1 alpha-3
	RegulatoryBody string    `gorm:"size:100" json:"regulatory_body"` // e.g., "FCA", "SEC"
}

// PensionScheme groups funds (e.g., "Stanbic RSA Scheme", "Shell Closed Fund")
type PensionScheme struct {
	ID              uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	AdministratorID uuid.UUID            `gorm:"type:uuid;not null" json:"administrator_id"`
	Administrator   PensionAdministrator `gorm:"foreignKey:AdministratorID" json:"administrator"`
	Name            string               `gorm:"not null" json:"name"`
	SchemeType      string               `gorm:"size:50" json:"scheme_type"` // 'RSA', 'AES', 'CPFA'
	ApprovalDate    time.Time            `json:"approval_date"`
}

// ==========================================
// CONTRIBUTORS & RSA
// ==========================================

// PensionEmployer (Corporate/State Sponsor)
type PensionEmployer struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name          string         `gorm:"not null" json:"name"`
	RCNumber      string         `gorm:"size:50;uniqueIndex" json:"rc_number"`     // CAC Registration
	TaxID         string         `gorm:"size:50" json:"tax_id"`                    // TIN
	EmployerCode  string         `gorm:"size:50;uniqueIndex" json:"employer_code"` // PenCom Employer Code
	Sector        string         `gorm:"size:100" json:"sector"`                   // PUBLIC, PRIVATE, INFORMAL
	Address       datatypes.JSON `gorm:"type:jsonb" json:"address"`
	ContactPerson datatypes.JSON `gorm:"type:jsonb" json:"contact_person"`
	IsCompliant   bool           `gorm:"default:true" json:"is_compliant"` // Valid PenCom Certificate?
	CreatedAt     time.Time      `json:"created_at"`
}

// PensionNextOfKin (Beneficiary)
type PensionNextOfKin struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`
	Name          string    `gorm:"not null" json:"name"`
	Relationship  string    `gorm:"size:50" json:"relationship"` // SPOUSE, CHILD, PARENT, SIBLING
	Gender        string    `gorm:"size:10" json:"gender"`
	Email         string    `gorm:"size:100" json:"email"`
	PhoneNumber   string    `gorm:"size:20" json:"phone_number"`
	Address       string    `gorm:"type:text" json:"address"`
	Proportion    float64   `gorm:"type:numeric(5,2)" json:"proportion"` // % of benefit
}

// PensionRegistrationDocument (KYC)
type PensionRegistrationDocument struct {
	ID            uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID uuid.UUID  `gorm:"type:uuid;not null;index" json:"contributor_id"`
	DocumentType  string     `gorm:"size:50" json:"document_type"` // PASSPORT, EMPLOYMENT_LETTER, BIRTH_CERT
	FilePath      string     `gorm:"size:255" json:"file_path"`
	FileType      string     `gorm:"size:50" json:"file_type"`                // PDF, JPEG
	Status        string     `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, VERIFIED, REJECTED
	VerifiedBy    *uuid.UUID `gorm:"type:uuid" json:"verified_by"`
	UploadedAt    time.Time  `json:"uploaded_at"`
}

// PensionContributor is the employee/saver
type PensionContributor struct {
	ID                uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID          uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	SchemeID          uuid.UUID        `gorm:"type:uuid;not null" json:"scheme_id"`
	FirstName         string           `gorm:"not null" json:"first_name"`
	LastName          string           `gorm:"not null" json:"last_name"`
	PencomID          string           `gorm:"uniqueIndex;not null" json:"pencom_id"` // RSA PIN
	DateOfBirth       time.Time        `gorm:"not null" json:"date_of_birth"`
	EmployerID        *uuid.UUID       `gorm:"type:uuid" json:"employer_id"`
	Employer          *PensionEmployer `gorm:"foreignKey:EmployerID" json:"employer,omitempty"`
	EmployerCode      string           `json:"employer_code"` // Deprecated: Use EmployerID
	CurrentFundTypeID *uuid.UUID       `gorm:"type:uuid" json:"current_fund_type_id"`
	SelectionMode     string           `gorm:"default:'DEFAULT'" json:"selection_mode"` // 'DEFAULT', 'ACTIVE'

	// Next of Kin Relation (HasMany)
	NextOfKins []PensionNextOfKin            `gorm:"foreignKey:ContributorID" json:"next_of_kins"`
	Documents  []PensionRegistrationDocument `gorm:"foreignKey:ContributorID" json:"documents"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// PensionRSAAccount tracks unit holdings per fund
type PensionRSAAccount struct {
	ID            uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID uuid.UUID          `gorm:"type:uuid;not null;index" json:"contributor_id"`
	Contributor   PensionContributor `gorm:"foreignKey:ContributorID" json:"contributor"`
	FundID        uuid.UUID          `gorm:"type:uuid;not null;index" json:"fund_id"`
	TotalUnits    float64            `gorm:"type:numeric(18,4);default:0" json:"total_units"`
	UnitPrice     float64            `gorm:"type:numeric(10,4);default:0" json:"unit_price"`
	CurrentValue  float64            `gorm:"type:numeric(18,2);default:0" json:"current_value"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// ==========================================
// FUNDS & ASSETS
// ==========================================

// PensionFundType (I-VII)
type PensionFundType struct {
	ID                       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code                     string    `gorm:"uniqueIndex;not null" json:"code"` // 'FUND_I', 'FUND_II'
	Name                     string    `gorm:"not null" json:"name"`
	Description              string    `json:"description"`
	Currency                 string    `gorm:"default:'NGN'" json:"currency"`
	MinAge                   int       `json:"min_age"`
	MaxAge                   int       `json:"max_age"`
	RequiresFormalRequest    bool      `gorm:"default:false" json:"requires_formal_request"`
	MaxVariableIncomePercent float64   `gorm:"type:numeric(5,2)" json:"max_variable_income_percent"` // 95%, 75%, 20%
	RiskProfile              string    `json:"risk_profile"`
	IsShariahCompliant       bool      `gorm:"default:false" json:"is_shariah_compliant"`
	IsRetireeFund            bool      `gorm:"default:false" json:"is_retiree_fund"`
}

// PensionFund is the active investment vehicle
type PensionFund struct {
	ID                  uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID            uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	SchemeID            uuid.UUID        `gorm:"type:uuid;not null" json:"scheme_id"`
	FundTypeID          uuid.UUID        `gorm:"type:uuid;not null" json:"fund_type_id"`
	FundType            PensionFundType  `gorm:"foreignKey:FundTypeID" json:"fund_type"`
	Name                string           `gorm:"not null" json:"name"`
	NavBalance          float64          `gorm:"type:numeric(20,2);default:0" json:"nav_balance"`
	TotalUnits          float64          `gorm:"type:numeric(20,4);default:0" json:"total_units"`
	UnitPrice           float64          `gorm:"type:numeric(10,4);default:1.0000" json:"unit_price"`
	CustodianID         uuid.UUID        `gorm:"type:uuid;not null" json:"custodian_id"`
	Custodian           PensionCustodian `gorm:"foreignKey:CustodianID" json:"custodian"`
	AccountID           *uuid.UUID       `gorm:"type:uuid" json:"account_id"`
	ValuationCutoffTime string           `gorm:"size:5;default:'16:00'" json:"valuation_cutoff_time"` // HH:MM format, e.g. "16:00"
}

// PensionFundTransfer (Switching Logic)
type PensionFundTransfer struct {
	ID               uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID    uuid.UUID `gorm:"type:uuid;not null" json:"contributor_id"`
	FromFundID       uuid.UUID `gorm:"type:uuid;not null" json:"from_fund_id"`
	ToFundID         uuid.UUID `gorm:"type:uuid;not null" json:"to_fund_id"`
	TransferDate     time.Time `json:"transfer_date"`
	UnitsTransferred float64   `gorm:"type:numeric(18,4)" json:"units_transferred"`
	TransferReason   string    `gorm:"size:50" json:"transfer_reason"` // AGE_DEFAULT, ACTIVE_CHOICE
	Status           string    `gorm:"size:50" json:"status"`
}

// PensionEligibleEntity - State/Corporate that can issue instruments
type PensionEligibleEntity struct {
	ID                      uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name                    string                 `gorm:"not null" json:"name"`
	ParentEntityID          *uuid.UUID             `gorm:"type:uuid" json:"parent_entity_id"`
	ParentEntity            *PensionEligibleEntity `gorm:"foreignKey:ParentEntityID" json:"parent_entity,omitempty"`
	EntityType              string                 `gorm:"size:50" json:"entity_type"`  // STATE_GOVERNMENT (Includes FCTA), CORPORATE, SUPRANATIONAL
	CompanyType             string                 `gorm:"size:50" json:"company_type"` // PUBLIC_PLC, PRIVATE_LTD
	Sector                  string                 `gorm:"size:100" json:"sector"`      // FINANCIAL, AGRICULTURE, OIL_GAS
	IsCPSCompliant          bool                   `gorm:"default:false" json:"is_cps_compliant"`
	CPSExemptionDetails     string                 `gorm:"size:255" json:"cps_exemption_details"`           // MDFO_EXISTING_SCHEME, SPV_SPONSOR_COMPLIANT
	IsFMOFRecognized        bool                   `gorm:"default:false" json:"is_fmof_recognized"`         // Section 6.2.1.ii
	HasTaxableProfitHistory bool                   `gorm:"default:false" json:"has_taxable_profit_history"` // Section 6.2.7.1.iii (3 of 5 years)
	HasDividendHistory      bool                   `gorm:"default:false" json:"has_dividend_history"`       // Section 6.2.7.1.iii (1 of 5 years)
	PencomApprovalRef       string                 `gorm:"size:100" json:"pencom_approval_ref"`
	LastVerifiedDate        *time.Time             `json:"last_verified_date"`
}

// PensionSecuritiesExchange (ISA 2025 Definition)
type PensionSecuritiesExchange struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name          string    `gorm:"not null" json:"name"`
	Code          string    `gorm:"uniqueIndex;size:20" json:"code"` // NGX, FMDQ
	IsSECApproved bool      `gorm:"default:true" json:"is_sec_approved"`
	IsComposite   bool      `gorm:"default:true" json:"is_composite"`
}

// PensionRelatedPartyDisclosure (Conflict of Interest)
type PensionRelatedPartyDisclosure struct {
	ID               uuid.UUID             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID         uuid.UUID             `gorm:"type:uuid;not null;index" json:"tenant_id"`
	RelatedEntityID  uuid.UUID             `gorm:"type:uuid;not null" json:"related_entity_id"`
	RelatedEntity    PensionEligibleEntity `gorm:"foreignKey:RelatedEntityID" json:"related_entity"`
	RelationshipType string                `gorm:"size:100" json:"relationship_type"` // CONTROL, 5_PERCENT_HOLDING
	Description      string                `gorm:"type:text" json:"description"`
	DateDisclosed    time.Time             `json:"date_disclosed"`
	IsActive         bool                  `gorm:"default:true" json:"is_active"`

	// Conflict Resolution (Section 7.7)
	ResolutionDetails    string     `gorm:"type:text" json:"resolution_details"`
	BoardResolutionRef   string     `gorm:"size:100" json:"board_resolution_ref"`
	CommissionReportDate *time.Time `json:"commission_report_date"`
}

// PensionInvestmentLimit (Section 9 & 13)
type PensionInvestmentLimit struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Scope
	FundTypeID *uuid.UUID       `gorm:"type:uuid" json:"fund_type_id"` // Null = All Funds
	FundType   *PensionFundType `gorm:"foreignKey:FundTypeID" json:"fund_type,omitempty"`

	SchemeID *uuid.UUID     `gorm:"type:uuid" json:"scheme_id"` // For CPFA/AES Internal Guidelines (Sec 13)
	Scheme   *PensionScheme `gorm:"foreignKey:SchemeID" json:"scheme,omitempty"`

	AssetClassID uuid.UUID         `gorm:"type:uuid;not null" json:"asset_class_id"`
	AssetClass   PensionAssetClass `gorm:"foreignKey:AssetClassID" json:"asset_class"`

	// Limit Definition
	Scope      string  `gorm:"size:50" json:"scope"` // GLOBAL_ASSET_CLASS, PER_ISSUER, PER_ISSUE
	MaxPercent float64 `gorm:"type:numeric(5,2)" json:"max_percent"`

	// Conditions
	RatingCondition    string `gorm:"size:10" json:"rating_condition"` // e.g. "A", "BBB"
	GuaranteeCondition bool   `gorm:"default:false" json:"guarantee_condition"`

	// Meta
	GuidelineType string `gorm:"size:50;default:'REGULATORY'" json:"guideline_type"` // REGULATORY, INTERNAL
	ApprovalRef   string `gorm:"size:100" json:"approval_ref"`                       // PenCom Approval Ref for Internal Guidelines
	Description   string `gorm:"type:text" json:"description"`
}

// PensionAssetClass (Bonds, Equity, etc.)
type PensionAssetClass struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name               string    `gorm:"size:100;unique" json:"name"`
	Type               string    `gorm:"size:50" json:"type"`                     // FIXED_INCOME, VARIABLE_INCOME
	IsVariableIncome   bool      `gorm:"default:false" json:"is_variable_income"` // Crucial for Fund I-IV limits
	IsShariahCompliant bool      `gorm:"default:false" json:"is_shariah_compliant"`
}

// PensionInstrument (Specific Security)
type PensionInstrument struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID         `gorm:"type:uuid;not null;index" json:"tenant_id"`
	AssetClassID uuid.UUID         `gorm:"type:uuid;not null" json:"asset_class_id"`
	AssetClass   PensionAssetClass `gorm:"foreignKey:AssetClassID" json:"asset_class"`
	Symbol       string            `gorm:"size:50;not null" json:"symbol"`
	Name         string            `gorm:"not null" json:"name"`
	ISIN         string            `gorm:"size:20" json:"isin"`

	// Issuer Identity
	IssuerEntityID *uuid.UUID            `gorm:"type:uuid" json:"issuer_entity_id"`
	IssuerEntity   PensionEligibleEntity `gorm:"foreignKey:IssuerEntityID" json:"issuer_entity"`
	Issuer         string                `gorm:"not null" json:"issuer"` // Keep for legacy/simple use

	// Market / CSD
	ExchangeID                  *uuid.UUID                `gorm:"type:uuid" json:"exchange_id"`
	Exchange                    PensionSecuritiesExchange `gorm:"foreignKey:ExchangeID" json:"exchange"`
	CentralSecuritiesDepository string                    `gorm:"size:100" json:"central_securities_depository"` // CSCS

	// Authorized Markets (Section 4)
	IssuanceMethod   string `gorm:"size:50" json:"issuance_method"` // PUBLIC_OFFERING, PRIVATE_PLACEMENT
	IsOffshoreListed bool   `gorm:"default:false" json:"is_offshore_listed"`

	// Allowable Instruments
	IsSecRegistered   bool       `gorm:"default:true" json:"is_sec_registered"`      // Reg 2025 Requirement
	GuaranteeType     string     `gorm:"size:50" json:"guarantee_type"`              // FGN, ISPO, MDFO, BANK, NONE
	IsGuaranteed      bool       `gorm:"default:false" json:"is_guaranteed"`         // Explicit flag for OPA
	GuarantorEntityID *uuid.UUID `gorm:"type:uuid" json:"guarantor_entity_id"`       // Link to MDFO/Bank/Sponsor
	GuarantorRating   string     `gorm:"size:10" json:"guarantor_rating"`            // e.g. "AAA"
	GuaranteePercent  float64    `gorm:"type:numeric(5,2)" json:"guarantee_percent"` // Section 6.2.3.2.v (70%)

	// Private Debt & Structure
	IsPrivatelyIssued  bool `gorm:"default:false" json:"is_privately_issued"`
	HasEmbeddedOptions bool `gorm:"default:false" json:"has_embedded_options"`

	// Infrastructure Specifics (Section 6.2.4)
	ProjectValue  float64                   `gorm:"type:numeric(20,2)" json:"project_value"` // N10bn Min
	FundValue     float64                   `gorm:"type:numeric(20,2)" json:"fund_value"`    // N20bn Min
	FundManagerID *uuid.UUID                `gorm:"type:uuid" json:"fund_manager_id"`
	FundManager   *PensionThirdPartyManager `gorm:"foreignKey:FundManagerID" json:"fund_manager,omitempty"`

	// PPP Specifics (Section 6.2.4.1)
	IsPPPProject       bool   `gorm:"default:false" json:"is_ppp_project"`
	ICRCCertificateRef string `gorm:"size:100" json:"icrc_certificate_ref"`

	// Co-Investment (SPCV) - Section 6.2.11
	IsSPCV                     bool               `gorm:"default:false" json:"is_spcv"`
	MainFundInvestmentID       *uuid.UUID         `gorm:"type:uuid" json:"main_fund_investment_id"` // Link to Main PE/Infra Fund
	MainFundInvestment         *PensionInstrument `gorm:"foreignKey:MainFundInvestmentID" json:"main_fund_investment,omitempty"`
	SPCVGovernanceAgreementRef string             `gorm:"size:100" json:"spcv_governance_agreement_ref"`

	// Securitization (MBS/ABS - Section 6.2.5/6.2.6)
	FaceValue                float64 `gorm:"type:numeric(20,2)" json:"face_value"`                // N10bn Min for MBS/ABS
	CollateralValue          float64 `gorm:"type:numeric(20,2)" json:"collateral_value"`          // Ratio Check
	PromoterRetentionPercent float64 `gorm:"type:numeric(5,2)" json:"promoter_retention_percent"` // Skin in game

	// Definition Specifics (ETF, MBS, DN/DR, REIT, REPO, SUKUK, SWAP)
	PrimaryAssetClassType string         `gorm:"size:50" json:"primary_asset_class_type"`                // EQUITY, DEBT, ETF, MBS, FRA, REIT, REPO, SUKUK, SWAP, FCTA
	ReportingAssetClass   string         `gorm:"size:100" json:"reporting_asset_class"`                  // Section 6.2.2.2 (e.g. "FGN Securities", "Corporate Debt")
	ValuationMethod       string         `gorm:"size:50;default:'MARKET_PRICE'" json:"valuation_method"` // MARKET_PRICE, AMORTIZED_COST, FAIR_VALUE
	InstrumentMetadata    datatypes.JSON `gorm:"type:jsonb" json:"instrument_metadata"`

	// Fixed Income Specifics (Phase 24b)
	CouponFrequency    int        `gorm:"default:2" json:"coupon_frequency"` // 1=Annual, 2=Semi-Annual, 4=Quarterly
	DayCountConvention string     `gorm:"size:20;default:'ACT/365'" json:"day_count_convention"`
	FirstCouponDate    *time.Time `json:"first_coupon_date"`

	Currency string `gorm:"size:3;default:'NGN'" json:"currency"` // Base currency of the asset

	IssueDate    time.Time  `json:"issue_date"`
	MaturityDate *time.Time `json:"maturity_date"`
	CouponRate   float64    `gorm:"type:numeric(5,2)" json:"coupon_rate"`

	// ESG Integration (Section 3.15)
	ESGRating          string                `json:"esg_rating"`
	ESGPolicyCompliant bool                  `gorm:"default:true" json:"esg_policy_compliant"`
	IsESGFocused       bool                  `gorm:"default:false" json:"is_esg_focused"`
	ESGScores          []PensionESGScorecard `gorm:"foreignKey:InstrumentID" json:"esg_scores"`

	// Global / Depository Receipts (Section 6.2)
	IsDepositoryReceipt    bool               `gorm:"default:false" json:"is_depository_receipt"`
	UnderlyingInstrumentID *uuid.UUID         `gorm:"type:uuid" json:"underlying_instrument_id"`
	UnderlyingInstrument   *PensionInstrument `gorm:"foreignKey:UnderlyingInstrumentID" json:"underlying_instrument,omitempty"`
	DepositoryBank         string             `gorm:"size:100" json:"depository_bank"` // e.g. BONY, JPM

	// Fund VI Compliance
	IsShariahCompliant       bool    `gorm:"default:false" json:"is_shariah_compliant"`
	ShariahAdvisoryRef       string  `gorm:"size:100" json:"shariah_advisory_ref"`                // FRACE approval
	NigeriaInvestmentPercent float64 `gorm:"type:numeric(5,2)" json:"nigeria_investment_percent"` // Section 6.2.10.x (PE 30% Local Rule)

	// Safekeeping Receipts (SKR) - Section 6.2.12
	SKRWarehouseOperatorID *uuid.UUID             `gorm:"type:uuid" json:"skr_warehouse_operator_id"`
	SKRWarehouseOperator   *PensionEligibleEntity `gorm:"foreignKey:SKRWarehouseOperatorID" json:"skr_warehouse_operator,omitempty"`
	SKRInsurerRating       string                 `gorm:"size:10" json:"skr_insurer_rating"` // Min 'A'
	SKRUnderlyingCommodity string                 `gorm:"size:100" json:"skr_underlying_commodity"`

	// Derivatives Specifics (Section 6.2.13)
	DerivativePurpose           string                 `gorm:"size:50;default:'RISK_MANAGEMENT'" json:"derivative_purpose"` // Solely for Risk Management
	SwapHedgingType             string                 `gorm:"size:50" json:"swap_hedging_type"`                            // FX_HEDGING
	DerivativeCounterpartyID    *uuid.UUID             `gorm:"type:uuid" json:"derivative_counterparty_id"`                 // Min 'A' Rating
	DerivativeCounterparty      *PensionEligibleEntity `gorm:"foreignKey:DerivativeCounterpartyID" json:"derivative_counterparty,omitempty"`
	DerivativeUnderlyingAssetID *uuid.UUID             `gorm:"type:uuid" json:"derivative_underlying_asset_id"`
	DerivativeUnderlyingAsset   *PensionInstrument     `gorm:"foreignKey:DerivativeUnderlyingAssetID" json:"derivative_underlying_asset,omitempty"`

	// Relations
	Ratings []PensionInstrumentRating `gorm:"foreignKey:InstrumentID" json:"ratings"`

	// Valuation Extensions (Sections 4-9) - ZERO HARDCODING (Foreign Keys)

	// Link to Frequency Lookup
	ValuationFrequencyID *uuid.UUID                 `gorm:"type:uuid" json:"valuation_frequency_id"`
	ValuationFrequency   *PensionValuationFrequency `gorm:"foreignKey:ValuationFrequencyID" json:"valuation_frequency,omitempty"`

	LastExternalValuationDate *time.Time `json:"last_external_valuation_date"`

	// Link to Eligible Entity (Valuation Firm)
	ExternalValuerID *uuid.UUID             `gorm:"type:uuid" json:"external_valuer_id"`
	ExternalValuer   *PensionEligibleEntity `gorm:"foreignKey:ExternalValuerID" json:"external_valuer,omitempty"`

	// Link to Method Lookup
	AmortizationMethodID *uuid.UUID                 `gorm:"type:uuid" json:"amortization_method_id"`
	AmortizationMethod   *PensionAmortizationMethod `gorm:"foreignKey:AmortizationMethodID" json:"amortization_method,omitempty"`

	FairValue float64 `gorm:"type:numeric(18,2)" json:"fair_value"`
}

// PensionRatingAgency (Section 6.1.1)
type PensionRatingAgency struct {
	ID              uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name            string    `gorm:"not null" json:"name"`
	IsSECRegistered bool      `gorm:"default:true" json:"is_sec_registered"`
	IsInternational bool      `gorm:"default:false" json:"is_international"`
}

// PensionInstrumentRating (Section 3.2)
type PensionInstrumentRating struct {
	ID           uuid.UUID           `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstrumentID uuid.UUID           `gorm:"type:uuid;not null;index" json:"instrument_id"`
	AgencyID     uuid.UUID           `gorm:"type:uuid;not null" json:"agency_id"`
	Agency       PensionRatingAgency `gorm:"foreignKey:AgencyID" json:"agency"`
	RatingGrade  string              `gorm:"size:10;not null" json:"rating_grade"` // AAA, Bb
	RatingDate   time.Time           `json:"rating_date"`
	ExpiryDate   *time.Time          `json:"expiry_date"` // Section 6.1.9
	IsCurrent    bool                `gorm:"default:true" json:"is_current"`
}

// PensionPortfolioHolding (Current Position)
type PensionPortfolioHolding struct {
	ID            uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID        uuid.UUID         `gorm:"type:uuid;not null;index" json:"fund_id"`
	InstrumentID  uuid.UUID         `gorm:"type:uuid;not null" json:"instrument_id"`
	Instrument    PensionInstrument `gorm:"foreignKey:InstrumentID" json:"instrument"`
	Quantity      float64           `gorm:"type:numeric(18,4)" json:"quantity"`
	AverageCost   float64           `gorm:"type:numeric(18,4)" json:"average_cost"`
	MarketValue   float64           `gorm:"type:numeric(18,2)" json:"market_value"`
	WeightPercent float64           `gorm:"type:numeric(5,2)" json:"weight_percent"`
}

// ==========================================
// GOVERNANCE & COMPLIANCE
// ==========================================

// PensionCommitteeType (Strategy, Risk)
type PensionCommitteeType struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code          string    `gorm:"uniqueIndex;not null" json:"code"`
	Name          string    `gorm:"not null" json:"name"`
	Description   string    `json:"description"`
	RequiredByLaw bool      `gorm:"default:false" json:"required_by_law"`
}

// PensionCommittee (Active Instance)
type PensionCommittee struct {
	ID              uuid.UUID                `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID                `gorm:"type:uuid;not null" json:"tenant_id"`
	CommitteeTypeID uuid.UUID                `gorm:"type:uuid;not null" json:"committee_type_id"`
	Name            string                   `gorm:"not null" json:"name"`
	FormationDate   time.Time                `json:"formation_date"`
	Members         []PensionCommitteeMember `gorm:"foreignKey:CommitteeID" json:"members,omitempty"`
}

// PensionCommitteeMember
type PensionCommitteeMember struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CommitteeID   uuid.UUID `gorm:"type:uuid;not null" json:"committee_id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null" json:"user_id"` // System User
	Role          string    `gorm:"size:50" json:"role"`               // CHAIRMAN, SECRETARY
	DirectorType  string    `gorm:"size:50" json:"director_type"`      // EXECUTIVE, INDEPENDENT
	AppointedDate time.Time `json:"appointed_date"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
}

// PensionCommitteeResolution represents a decision made
type PensionCommitteeResolution struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CommitteeID    uuid.UUID `gorm:"type:uuid;not null" json:"committee_id"`
	ResolutionText string    `gorm:"type:text" json:"resolution_text"`
	VoteResult     string    `gorm:"size:50" json:"vote_result"`
	MeetingType    string    `gorm:"size:100" json:"meeting_type"` // Board, Management, Departmental, Unit
	MeetingDate    time.Time `json:"meeting_date"`
}

// PensionInvestmentStrategy - Annual Document
type PensionInvestmentStrategy struct {
	ID                  uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID            uuid.UUID      `gorm:"type:uuid;not null" json:"tenant_id"`
	FundTypeID          uuid.UUID      `gorm:"type:uuid;not null" json:"fund_type_id"`
	Title               string         `gorm:"not null" json:"title"`
	PlanningYear        int            `json:"planning_year"`
	MacroEconomicReview string         `gorm:"type:text" json:"macro_economic_review"`
	TargetAllocation    datatypes.JSON `gorm:"type:jsonb" json:"target_allocation"`
	Status              string         `gorm:"size:50" json:"status"` // DRAFT, APPROVED
	CreatedAt           time.Time      `json:"created_at"`
}

// PensionBoardApproval links strategy to board meeting
type PensionBoardApproval struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	StrategyID         uuid.UUID `gorm:"type:uuid;not null" json:"strategy_id"`
	MeetingDate        time.Time `json:"meeting_date"`
	BoardResolutionRef string    `gorm:"not null" json:"board_resolution_ref"`
	ApprovedByUserID   uuid.UUID `gorm:"type:uuid" json:"approved_by_user_id"`
}

// PensionRiskProfile (Risk Committee Output)
type PensionRiskProfile struct {
	ID                     uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CommitteeID            uuid.UUID `gorm:"type:uuid;not null" json:"committee_id"`
	FundTypeID             uuid.UUID `gorm:"type:uuid;not null" json:"fund_type_id"`
	MaxVaR                 float64   `gorm:"type:numeric(10,4)" json:"max_var"`
	VolatilityLimit        float64   `gorm:"type:numeric(10,4)" json:"volatility_limit"`
	LiquidityBufferPercent float64   `gorm:"type:numeric(5,2)" json:"liquidity_buffer_percent"`
	Status                 string    `gorm:"size:50" json:"status"`
}

// PensionRiskReport (Quarterly Report)
type PensionRiskReport struct {
	ID                       uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CommitteeID              uuid.UUID  `gorm:"type:uuid;not null" json:"committee_id"`
	QuarterEnding            time.Time  `json:"quarter_ending"`
	Title                    string     `gorm:"not null" json:"title"`
	ExecutiveSummary         string     `gorm:"type:text" json:"executive_summary"`
	BreachesCount            int        `json:"breaches_count"`
	MaterialRisksIdentified  string     `gorm:"type:text" json:"material_risks_identified"`
	BoardSubmissionDate      *time.Time `json:"board_submission_date"`
	CommissionSubmissionDate *time.Time `json:"commission_submission_date"`
	CreatedBy                uuid.UUID  `gorm:"type:uuid" json:"created_by"`
}

// ==========================================
// CUSTODY & TRADING
// ==========================================

// PensionTradeInstruction (PFA -> PFC)
// PensionTradeInstruction (PFA -> PFC)
type PensionTradeInstruction struct {
	ID              uuid.UUID                `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID                `gorm:"type:uuid;not null" json:"tenant_id"`
	SchemeID        uuid.UUID                `gorm:"type:uuid;not null" json:"scheme_id"`
	FundID          uuid.UUID                `gorm:"type:uuid;not null;index" json:"fund_id"` // Link to specific Fund (e.g. Fund I)
	CustodianID     uuid.UUID                `gorm:"type:uuid;not null" json:"custodian_id"`
	InstructionType string                   `gorm:"size:50" json:"instruction_type"` // BUY, SELL
	MarketType      string                   `gorm:"size:50" json:"market_type"`      // PRIMARY, SECONDARY
	Status          string                   `gorm:"size:50;default:'DRAFT'" json:"status"`
	AuthMethod      string                   `gorm:"size:50" json:"auth_method"`
	AuthorizedBy    uuid.UUID                `gorm:"type:uuid" json:"authorized_by"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
	BrokerEntityID  *uuid.UUID               `gorm:"type:uuid" json:"broker_entity_id"` // Section 7.5 (30% Rule)
	BrokerEntity    *PensionEligibleEntity   `gorm:"foreignKey:BrokerEntityID" json:"broker_entity,omitempty"`
	Lines           []PensionInstructionLine `gorm:"foreignKey:InstructionID" json:"lines"`
}

// PensionInstructionDocument (Trade Execution Slip, Safekeeping Receipt example)
type PensionInstructionDocument struct {
	ID            uuid.UUID               `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstructionID uuid.UUID               `gorm:"type:uuid;not null" json:"instruction_id"`
	Instruction   PensionTradeInstruction `gorm:"foreignKey:InstructionID" json:"-"`
	DocumentType  string                  `gorm:"size:50" json:"document_type"` // TRADE_EXECUTION_SLIP, SAFEKEEPING_RECEIPT
	FilePath      string                  `gorm:"size:255" json:"file_path"`
	FileHash      string                  `gorm:"size:64" json:"file_hash"`
	UploadedBy    uuid.UUID               `gorm:"type:uuid" json:"uploaded_by"`
	UploadedAt    time.Time               `json:"uploaded_at"`
}

type PensionInstructionLine struct {
	ID            uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstructionID uuid.UUID         `gorm:"type:uuid;not null" json:"instruction_id"`
	InstrumentID  uuid.UUID         `gorm:"type:uuid;not null" json:"instrument_id"`
	Instrument    PensionInstrument `gorm:"foreignKey:InstrumentID" json:"instrument"` // Added for Preload
	Quantity      float64           `gorm:"type:numeric(18,4)" json:"quantity"`
	PriceLimit    float64           `gorm:"type:numeric(18,4)" json:"price_limit"`
	Amount        float64           `gorm:"type:numeric(18,2)" json:"amount"`
}

// PensionRegulatoryApproval (For Foreign/Special Actions)
type PensionRegulatoryApproval struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	RequestType    string     `gorm:"size:100" json:"request_type"` // e.g. "OFFSHORE_INVESTMENT"
	Description    string     `gorm:"type:text" json:"description"`
	SubmissionDate time.Time  `json:"submission_date"`
	Status         string     `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED
	ApprovalDate   *time.Time `json:"approval_date"`
	ApprovalRef    string     `gorm:"size:100" json:"approval_ref"`
	Comments       string     `gorm:"type:text" json:"comments"`
}

// PensionLimitViolation (Section 10)
type PensionLimitViolation struct {
	ID           uuid.UUID               `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID               `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID       uuid.UUID               `gorm:"type:uuid;not null" json:"fund_id"`
	Fund         PensionFund             `gorm:"foreignKey:FundID" json:"fund"`
	LimitID      *uuid.UUID              `gorm:"type:uuid" json:"limit_id"`
	Limit        *PensionInvestmentLimit `gorm:"foreignKey:LimitID" json:"limit,omitempty"`
	AssetClassID *uuid.UUID              `gorm:"type:uuid" json:"asset_class_id"`
	AssetClass   *PensionAssetClass      `gorm:"foreignKey:AssetClassID" json:"asset_class,omitempty"`

	ViolationDate time.Time `gorm:"not null" json:"violation_date"`
	ViolationType string    `gorm:"size:50" json:"violation_type"`        // MARKET_APPRECIATION, WILLFUL, RATING_DOWNGRADE
	Status        string    `gorm:"size:50;default:'OPEN'" json:"status"` // OPEN, REBALANCING, RESOLVED

	DeadlineDate     *time.Time `json:"deadline_date"` // 30 days (Willful), 3 Months (Rating)
	ReportedToPencom bool       `gorm:"default:false" json:"reported_to_pencom"`

	LossAmount   float64 `gorm:"type:numeric(18,2);default:0" json:"loss_amount"`
	RefundStatus string  `gorm:"size:50;default:'NOT_APPLICABLE'" json:"refund_status"` // PENDING, REFUNDED
}

// PensionPerformanceReport (Section 11)
type PensionPerformanceReport struct {
	ID       uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID   `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FundID   uuid.UUID   `gorm:"type:uuid;not null;index" json:"fund_id"`
	Fund     PensionFund `gorm:"foreignKey:FundID" json:"fund"`

	ReportMonth time.Time `gorm:"not null" json:"report_month"` // e.g., 2023-10-01

	OpeningUnitPrice float64 `gorm:"type:numeric(18,4)" json:"opening_unit_price"` // 36 months ago
	ClosingUnitPrice float64 `gorm:"type:numeric(18,4)" json:"closing_unit_price"`

	Rolling3YrReturn float64 `gorm:"type:numeric(10,4)" json:"rolling_3yr_return"` // Section 11.2 Formula
	YearToDateReturn float64 `gorm:"type:numeric(10,4)" json:"year_to_date_return"`

	RiskFreeRate    float64 `gorm:"type:numeric(10,4)" json:"risk_free_rate"` // 3yr avg of 10yr FGN Bond
	PortfolioStdDev float64 `gorm:"type:numeric(10,4)" json:"portfolio_std_dev"`
	SharpeRatio     float64 `gorm:"type:numeric(10,4)" json:"sharpe_ratio"` // Section 11.6

	PublicationDate *time.Time `json:"publication_date"` // Must be <= 10th of month
	IsPublished     bool       `gorm:"default:false" json:"is_published"`
}

// PensionPerformanceBenchmark (Section 11.2) - Industry weighted average
type PensionPerformanceBenchmark struct {
	ID                    uuid.UUID       `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundTypeID            uuid.UUID       `gorm:"type:uuid;not null;index" json:"fund_type_id"`
	FundType              PensionFundType `gorm:"foreignKey:FundTypeID" json:"fund_type"`
	BenchmarkMonth        time.Time       `gorm:"not null" json:"benchmark_month"`
	IndustryAverageReturn float64         `gorm:"type:numeric(10,4)" json:"industry_average_return"`
	Source                string          `gorm:"size:100;default:'PENCOM'" json:"source"`
	CreatedAt             time.Time       `json:"created_at"`
}

// PensionESGScorecard (Section 3.15) - Granular ESG Metrics
type PensionESGScorecard struct {
	ID                 uuid.UUID           `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstrumentID       uuid.UUID           `gorm:"type:uuid;not null;index" json:"instrument_id"`
	Instrument         PensionInstrument   `gorm:"foreignKey:InstrumentID" json:"instrument"`
	EnvironmentalScore float64             `gorm:"type:numeric(5,2)" json:"environmental_score"`
	SocialScore        float64             `gorm:"type:numeric(5,2)" json:"social_score"`
	GovernanceScore    float64             `gorm:"type:numeric(5,2)" json:"governance_score"`
	TotalWeightedScore float64             `gorm:"type:numeric(5,2)" json:"total_weighted_score"`
	AgencyID           uuid.UUID           `gorm:"type:uuid;not null" json:"agency_id"`
	Agency             PensionRatingAgency `gorm:"foreignKey:AgencyID" json:"agency"`
	AssessmentDate     time.Time           `json:"assessment_date"`
}

// PensionSecuritiesLendingTransaction (State Machine) - Section 6.2.11
type PensionSecuritiesLendingTransaction struct {
	ID                     uuid.UUID             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID                 uuid.UUID             `gorm:"type:uuid;not null;index" json:"fund_id"`
	InstrumentID           uuid.UUID             `gorm:"type:uuid;not null;index" json:"instrument_id"` // Asset being lent
	CounterpartyAgentID    uuid.UUID             `gorm:"type:uuid;not null" json:"counterparty_agent_id"`
	CounterpartyAgent      PensionEligibleEntity `gorm:"foreignKey:CounterpartyAgentID" json:"counterparty_agent"`
	TransactionType        string                `gorm:"size:50" json:"transaction_type"` // LENDING, REPO
	Quantity               float64               `gorm:"type:numeric(18,4)" json:"quantity"`
	CollateralValue        float64               `gorm:"type:numeric(18,2)" json:"collateral_value"`
	CollateralInstrumentID *uuid.UUID            `gorm:"type:uuid" json:"collateral_instrument_id"` // Non-cash collateral
	StartDate              time.Time             `json:"start_date"`
	MaturityDate           time.Time             `json:"maturity_date"`
	Status                 string                `gorm:"size:50" json:"status"`         // INITIATED, ACTIVE, RETURNED
	AgreementType          string                `gorm:"size:50" json:"agreement_type"` // GMSLA, NMRA
	AssetsBucket           string                `gorm:"size:50" json:"assets_bucket"`  // AMORTIZED_COST, FAIR_VALUE
}

// LegacyPensionFund represents pre-Act funds (NSITF, DB Schemes) - Part XIII
type LegacyPensionFund struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	Name       string    `gorm:"size:200;not null" json:"name"`
	Type       string    `gorm:"size:50" json:"type"` // NSITF, DEFINED_BENEFIT_PRIVATE, DEFINED_BENEFIT_PUBLIC
	EmployerID uuid.UUID `gorm:"type:uuid;not null" json:"employer_id"`

	// Financial Position
	TotalAssets      float64 `gorm:"type:numeric(18,2)" json:"total_assets"`
	TotalLiabilities float64 `gorm:"type:numeric(18,2)" json:"total_liabilities"`
	MemberCount      int     `json:"member_count"`
	ActuarialDeficit float64 `gorm:"type:numeric(18,2)" json:"actuarial_deficit"`

	// Transfer & Custody (Section 3)
	TransferStatus       string     `gorm:"size:50;default:'NOT_STARTED'" json:"transfer_status"` // NOT_STARTED, IN_PROGRESS, TRANSFERRED_TO_CUSTODIAN
	CustodianID          *uuid.UUID `gorm:"type:uuid" json:"custodian_id"`                        // Transferred to which PFC?
	TransferDate         *time.Time `json:"transfer_date"`
	TransferAgreementID  *uuid.UUID `gorm:"type:uuid" json:"transfer_agreement_id"` // Link to formal agreement
	PenComApprovalRef    string     `gorm:"size:100" json:"pencom_approval_ref"`    // PenCom approval reference
	PenComApprovalDate   *time.Time `json:"pencom_approval_date"`                   // When approved
	CustodyAccountNumber string     `gorm:"size:50" json:"custody_account_number"`  // Account at PFC
	LastReportDate       *time.Time `json:"last_report_date"`                       // Last custody report
	NextReportDue        *time.Time `json:"next_report_due"`                        // Next reporting deadline

	// Actuarial Valuation (Section 4)
	LastValuationDate *time.Time     `json:"last_valuation_date"`
	NextValuationDue  *time.Time     `json:"next_valuation_due"` // 3 years from last
	ActuaryFirmID     *uuid.UUID     `gorm:"type:uuid" json:"actuary_firm_id"`
	ActuaryFirm       *ActuarialFirm `gorm:"foreignKey:ActuaryFirmID" json:"actuary_firm,omitempty"`

	// Asset Segregation (Section 5)
	IsSegregated          bool `gorm:"default:false" json:"is_segregated"`           // Segregated from CPS assets
	HasSeparateAccounting bool `gorm:"default:false" json:"has_separate_accounting"` // Separate books
	NoCPSCommingling      bool `gorm:"default:true" json:"no_cps_commingling"`       // No mixing with CPS

	// Investment Compliance (Section 6)
	InvestmentComplianceStatus string `gorm:"size:50;default:'PENDING'" json:"investment_compliance_status"` // COMPLIANT, NON_COMPLIANT, PENDING

	CreatedAt time.Time `json:"created_at"`
}

// LegacyAssetTransferAgreement - Formal agreement for asset transfer to PFC
type LegacyAssetTransferAgreement struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`
	CustodianID  uuid.UUID         `gorm:"type:uuid;not null" json:"custodian_id"`
	Custodian    PensionCustodian  `gorm:"foreignKey:CustodianID" json:"custodian"`

	AgreementNumber string     `gorm:"size:100;uniqueIndex" json:"agreement_number"`
	AgreementDate   time.Time  `json:"agreement_date"`
	EffectiveDate   *time.Time `json:"effective_date"`

	TermsConditions    string     `gorm:"type:text" json:"terms_conditions"`
	PenComApprovalRef  string     `gorm:"size:100" json:"pencom_approval_ref"`
	PenComApprovalDate *time.Time `json:"pencom_approval_date"`

	Status string `gorm:"size:50;default:'DRAFT'" json:"status"` // DRAFT, APPROVED, ACTIVE, TERMINATED

	// Workflow Tracking
	TransferWorkflowID string     `gorm:"size:100" json:"transfer_workflow_id"`
	CurrentStage       string     `gorm:"size:50" json:"current_stage"`
	StageDeadline      *time.Time `json:"stage_deadline"`
	AutoRetryCount     int        `json:"auto_retry_count"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LegacyAssetTransferHistory - Audit trail of transfer process
type LegacyAssetTransferHistory struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	Stage             string    `gorm:"size:50" json:"stage"` // INITIATED, PENCOM_APPROVAL, ASSETS_TRANSFERRED, VERIFIED
	Timestamp         time.Time `gorm:"not null;index" json:"timestamp"`
	PerformedBy       uuid.UUID `gorm:"type:uuid" json:"performed_by"` // User ID
	Notes             string    `gorm:"type:text" json:"notes"`
	SupportingDocPath string    `gorm:"size:255" json:"supporting_doc_path"`

	CreatedAt time.Time `json:"created_at"`
}

// LegacyAssetCustodyReport - PFC reporting to PenCom (Section 7)
type LegacyAssetCustodyReport struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	ReportPeriodStart time.Time `gorm:"not null" json:"report_period_start"`
	ReportPeriodEnd   time.Time `gorm:"not null" json:"report_period_end"`

	AssetsUnderCustody        float64   `gorm:"type:numeric(18,2)" json:"assets_under_custody"`
	ReportSubmissionDate      time.Time `json:"report_submission_date"`
	PenComReceiptConfirmation string    `gorm:"size:100" json:"pencom_receipt_confirmation"`

	Status    string    `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, SUBMITTED, ACKNOWLEDGED
	CreatedAt time.Time `json:"created_at"`
}

// ActuarialFirm - Qualified actuarial consulting firms
type ActuarialFirm struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name           string    `gorm:"not null;uniqueIndex" json:"name"`
	LicenseNumber  string    `gorm:"size:50;uniqueIndex" json:"license_number"`
	IsLicensed     bool      `gorm:"default:true" json:"is_licensed"`
	Specialization string    `gorm:"size:100" json:"specialization"` // Pension, Life, General
	ContactEmail   string    `gorm:"size:100" json:"contact_email"`
	ContactPhone   string    `gorm:"size:20" json:"contact_phone"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ActuarialValuationReport - Comprehensive actuarial assessment (Section 4)
type ActuarialValuationReport struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	// Report Identification
	ReportNumber  string    `gorm:"size:100;uniqueIndex" json:"report_number"`
	ValuationDate time.Time `gorm:"not null;index" json:"valuation_date"`
	ReportDate    time.Time `json:"report_date"`

	// Actuary Information
	ActuaryFirmID  uuid.UUID     `gorm:"type:uuid;not null" json:"actuary_firm_id"`
	ActuaryFirm    ActuarialFirm `gorm:"foreignKey:ActuaryFirmID" json:"actuary_firm"`
	LeadActuary    string        `gorm:"size:100" json:"lead_actuary"`
	ActuaryLicense string        `gorm:"size:50" json:"actuary_license"`

	// Valuation Method & Assumptions
	ValuationMethod      string  `gorm:"size:50" json:"valuation_method"`        // PROJECTED_UNIT_CREDIT, ENTRY_AGE_NORMAL
	DiscountRate         float64 `gorm:"type:numeric(5,2)" json:"discount_rate"` // e.g., 8.5%
	MortalityTable       string  `gorm:"size:50" json:"mortality_table"`         // e.g., "A67/70"
	SalaryEscalationRate float64 `gorm:"type:numeric(5,2)" json:"salary_escalation_rate"`
	PensionIncreaseRate  float64 `gorm:"type:numeric(5,2)" json:"pension_increase_rate"`

	// Financial Results
	TotalAssets      float64 `gorm:"type:numeric(18,2)" json:"total_assets"`
	TotalLiabilities float64 `gorm:"type:numeric(18,2)" json:"total_liabilities"`
	ActuarialDeficit float64 `gorm:"type:numeric(18,2)" json:"actuarial_deficit"`
	ActuarialSurplus float64 `gorm:"type:numeric(18,2)" json:"actuarial_surplus"`
	FundingRatio     float64 `gorm:"type:numeric(5,2)" json:"funding_ratio"` // %

	// Member Statistics
	ActiveMemberCount   int     `json:"active_member_count"`
	PensionerCount      int     `json:"pensioner_count"`
	DeferredMemberCount int     `json:"deferred_member_count"`
	AverageAge          float64 `gorm:"type:numeric(5,2)" json:"average_age"`

	// Recommendations
	RecommendedContributionRate float64 `gorm:"type:numeric(5,2)" json:"recommended_contribution_rate"` // % of payroll
	DeficitRecoveryPeriod       int     `json:"deficit_recovery_period"`                                // years

	// Regulatory Compliance
	PenComSubmissionDate *time.Time `json:"pencom_submission_date"`
	PenComApprovalDate   *time.Time `json:"pencom_approval_date"`
	Status               string     `gorm:"size:50;default:'DRAFT'" json:"status"` // DRAFT, SUBMITTED, APPROVED

	// Workflow Tracking
	ValuationWorkflowID   string `gorm:"size:100" json:"valuation_workflow_id"`
	DataCollectionStatus  string `gorm:"size:50" json:"data_collection_status"`
	ReviewStatus          string `gorm:"size:50" json:"review_status"`
	ApprovalWorkflowStage string `gorm:"size:50" json:"approval_workflow_stage"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Third-Party Investment Managers (if permitted)
type PensionThirdPartyManager struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name           string    `gorm:"not null" json:"name"`
	LicenseNumber  string    `gorm:"size:100" json:"license_number"`
	Specialization string    `gorm:"size:100" json:"specialization"` // Private Equity, Infrastructure

	// Infrastructure Manager Requirements (Section 6.2.4.2)
	MinPrincipalExperienceYears int     `json:"min_principal_experience_years"` // 10 years Min
	RetainedInvestmentPercent   float64 `gorm:"type:numeric(5,2)" json:"retained_investment_percent"`
	HasAdvisoryBoard            bool    `gorm:"default:false" json:"has_advisory_board"`
	HasExitedInvestment         bool    `gorm:"default:false" json:"has_exited_investment"` // Section 6.2.10.vi
	FundsManagedCount           int     `gorm:"default:1" json:"funds_managed_count"`       // Section 6.2.11.xvi (Must be > 1 for Co-Investment)
}

// PensionSystemConfig (Global Settings)
type PensionSystemConfig struct {
	Key               string    `gorm:"primaryKey;size:100" json:"key"`
	Value             string    `gorm:"size:255" json:"value"`
	EffectiveDate     time.Time `json:"effective_date"`
	CircularReference string    `gorm:"size:200" json:"circular_reference"`
	Description       string    `gorm:"size:255" json:"description"`
}

// ==========================================
// VALUATION & MARK-TO-MARKET
// ==========================================

// PensionMarketPrice (Daily Closing Prices)
type PensionMarketPrice struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID         `gorm:"type:uuid;not null;index" json:"tenant_id"`
	InstrumentID uuid.UUID         `gorm:"type:uuid;not null;index" json:"instrument_id"` // E.g., FGN Bond X
	Instrument   PensionInstrument `gorm:"foreignKey:InstrumentID" json:"instrument"`
	PriceDate    time.Time         `gorm:"not null;index" json:"price_date"`
	Price        float64           `gorm:"type:numeric(18,4)" json:"price"` // Per Unit
	Yield        float64           `gorm:"type:numeric(5,2)" json:"yield"`  // Effective Yield (for calculation)
	Source       string            `gorm:"size:50;default:'MANUAL_UPLOAD'" json:"source"`
	UploadedBy   uuid.UUID         `gorm:"type:uuid" json:"uploaded_by"`
	CreatedAt    time.Time         `json:"created_at"`
}

// --------------------------------------------------------
// SECTION 5: Corporate Actions & Income
// --------------------------------------------------------

type PensionCorporateAction struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstrumentID uuid.UUID         `gorm:"type:uuid;not null;index" json:"instrument_id"`
	Instrument   PensionInstrument `gorm:"foreignKey:InstrumentID" json:"instrument"`

	ActionType string  `gorm:"size:50" json:"action_type"`     // CASH_DIVIDEND, BOND_COUPON, BONUS_ISSUE
	Rate       float64 `gorm:"type:numeric(18,4)" json:"rate"` // Dividend per share OR Coupon %

	RecordDate  time.Time `json:"record_date"`
	PaymentDate time.Time `json:"payment_date"`

	Status      string     `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, PROCESSED
	ProcessedAt *time.Time `json:"processed_at"`
}

type PensionIncomeLog struct {
	ID       uuid.UUID               `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID   uuid.UUID               `gorm:"type:uuid;not null;index" json:"fund_id"`
	ActionID *uuid.UUID              `gorm:"type:uuid" json:"action_id"`
	Action   *PensionCorporateAction `gorm:"foreignKey:ActionID" json:"action,omitempty"`

	Amount       float64   `gorm:"type:numeric(18,2)" json:"amount"`
	DateReceived time.Time `json:"date_received"`
	CreatedAt    time.Time `json:"created_at"`
}

// PensionFundPriceHistory (Daily Fund NAV)
type PensionFundPriceHistory struct {
	ID            uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID        uuid.UUID   `gorm:"type:uuid;not null;index" json:"fund_id"`
	Fund          PensionFund `gorm:"foreignKey:FundID" json:"fund"`
	ValuationDate time.Time   `gorm:"not null;index" json:"valuation_date"`

	// Core Metrics
	NetAssetValue float64 `gorm:"type:numeric(20,2)" json:"net_asset_value"` // Assets - Liabilities
	TotalUnits    float64 `gorm:"type:numeric(20,4)" json:"total_units"`
	UnitPrice     float64 `gorm:"type:numeric(10,4)" json:"unit_price"`

	// Breakdowns
	GrossAssetValue float64 `gorm:"type:numeric(20,2)" json:"gross_asset_value"`
	Liabilities     float64 `gorm:"type:numeric(20,2)" json:"liabilities"`
	IncomeAccrued   float64 `gorm:"type:numeric(20,2)" json:"income_accrued"`
	FeesDeducted    float64 `gorm:"type:numeric(20,2)" json:"fees_deducted"`

	Status    string    `gorm:"size:20;default:'COMPLETED'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// --------------------------------------------------------
// SECTION 4: Fees & Liabilities
// Per PENCOM Circular PenCom/TECH/ISD/2018/71 (21 June 2018)
// --------------------------------------------------------

// PensionFeeEntityType - Database lookup for fee recipients (PFA, PFC, PENCOM)
type PensionFeeEntityType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (PensionFeeEntityType) TableName() string {
	return "pension_fee_entity_types"
}

// PensionFeeBasisType - Database lookup for fee calculation basis
type PensionFeeBasisType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"size:30;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (PensionFeeBasisType) TableName() string {
	return "pension_fee_basis_types"
}

// PensionFeeSchemeType - Database lookup for scheme types
type PensionFeeSchemeType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (PensionFeeSchemeType) TableName() string {
	return "pension_fee_scheme_types"
}

// PensionFeeStructure defines the recurring fees for a fund
// Enhanced per PENCOM Circular PenCom/TECH/ISD/2018/71
type PensionFeeStructure struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    *uuid.UUID `gorm:"type:uuid;index" json:"tenant_id"`
	Description string     `gorm:"size:100;not null" json:"description"`
	FeeType     string     `gorm:"size:50;not null" json:"fee_type"`

	// Entity Type FK (who receives this fee)
	EntityTypeID uuid.UUID             `gorm:"type:uuid;not null" json:"entity_type_id"`
	EntityType   *PensionFeeEntityType `gorm:"foreignKey:EntityTypeID" json:"entity_type,omitempty"`

	// Applicability
	FundTypeID *uuid.UUID `gorm:"type:uuid" json:"fund_type_id"`
	SchemeID   *uuid.UUID `gorm:"type:uuid" json:"scheme_id"`

	// Scheme Type FK
	SchemeTypeID *uuid.UUID            `gorm:"type:uuid" json:"scheme_type_id"`
	SchemeType   *PensionFeeSchemeType `gorm:"foreignKey:SchemeTypeID" json:"scheme_type,omitempty"`

	// Basis Type FK
	BasisTypeID uuid.UUID            `gorm:"type:uuid;not null" json:"basis_type_id"`
	BasisType   *PensionFeeBasisType `gorm:"foreignKey:BasisTypeID" json:"basis_type,omitempty"`

	RatePercent float64 `gorm:"type:numeric(10,4);not null" json:"rate_percent"`

	// Effective Date Range (for tiered rates)
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	// Regulatory Reference
	CircularRef string `gorm:"size:100" json:"circular_ref"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionFeeStructure) TableName() string {
	return "pension_fee_structures"
}

// PensionFeeAccrual tracks the daily fee deduction
type PensionFeeAccrual struct {
	ID             uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FundID         uuid.UUID            `gorm:"type:uuid;not null;index" json:"fund_id"`
	FeeStructureID uuid.UUID            `gorm:"type:uuid;not null" json:"fee_structure_id"`
	FeeStructure   *PensionFeeStructure `gorm:"foreignKey:FeeStructureID" json:"fee_structure,omitempty"`

	ValuationDate time.Time `gorm:"not null;index" json:"valuation_date"`
	BasisAmount   float64   `gorm:"type:numeric(20,2)" json:"basis_amount"`
	AccruedAmount float64   `gorm:"type:numeric(20,2)" json:"accrued_amount"`

	// Entity Type FK
	EntityTypeID *uuid.UUID            `gorm:"type:uuid" json:"entity_type_id"`
	EntityType   *PensionFeeEntityType `gorm:"foreignKey:EntityTypeID" json:"entity_type,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// --------------------------------------------------------
// SECTION 6: Contributions & Benefits (Phase 30/31)
// --------------------------------------------------------

type PensionContributionBatch struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	EmployerID  uuid.UUID `gorm:"type:uuid;not null;index" json:"employer_id"`
	Description string    `gorm:"size:255" json:"description"`
	Month       int       `json:"month"`
	Year        int       `json:"year"`
	TotalAmount float64   `gorm:"type:numeric(18,2);default:0" json:"total_amount"`
	Status      string    `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, PROCESSING, VALIDATED, COMPLETED, FAILED
	UploadedBy  uuid.UUID `gorm:"type:uuid" json:"uploaded_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PensionContributionLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	BatchID       uuid.UUID `gorm:"type:uuid;index" json:"batch_id"`
	ContributorID uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`
	FundID        uuid.UUID `gorm:"type:uuid;not null" json:"fund_id"`

	Amount       float64 `gorm:"type:numeric(18,2)" json:"amount"`
	UnitPrice    float64 `gorm:"type:numeric(10,4)" json:"unit_price"`
	UnitsCreated float64 `gorm:"type:numeric(18,4)" json:"units_created"` // Amount / UnitPrice

	ValueDate   time.Time `json:"value_date"`
	ProcessedAt time.Time `json:"processed_at"`
	Status      string    `gorm:"size:20;default:'COMPLETED'" json:"status"`
}

type PensionBenefitApplication struct {
	ID            uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContributorID uuid.UUID          `gorm:"type:uuid;not null;index" json:"contributor_id"`
	Contributor   PensionContributor `gorm:"foreignKey:ContributorID" json:"contributor"`

	Type   string `gorm:"size:50" json:"type"`                       // PROGRAMMED_WITHDRAWAL, ANNUITY, PREMATURE_25
	Status string `gorm:"size:50;default:'SUBMITTED'" json:"status"` // SUBMITTED, APPROVED, REJECTED, PAID

	// Computation
	FinalSalary         float64 `gorm:"type:numeric(18,2)" json:"final_salary"`
	RSABalance          float64 `gorm:"type:numeric(18,2)" json:"rsa_balance"`
	ComputedLumpSum     float64 `gorm:"type:numeric(18,2)" json:"computed_lump_sum"`
	ComputedMonthlyDraw float64 `gorm:"type:numeric(18,2)" json:"computed_monthly_draw"`

	ApprovalDate *time.Time `json:"approval_date"`
	PayoutDate   *time.Time `json:"payout_date"`
	CreatedAt    time.Time  `json:"created_at"`
}

type PensionPayoutLog struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ApplicationID      uuid.UUID `gorm:"type:uuid;not null" json:"application_id"`
	Amount             float64   `gorm:"type:numeric(18,2)" json:"amount"`
	UnitsDebited       float64   `gorm:"type:numeric(18,4)" json:"units_debited"`
	BeneficiaryAccount string    `json:"beneficiary_account"`
	ProcessedAt        time.Time `json:"processed_at"`
}

// ==========================================
// LOOKUP TABLES (Zero Hardcoding)
// ==========================================

// PensionValuationFrequency (Daily, Monthly, Quarterly, Annual)
type PensionValuationFrequency struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // DAILY, ANNUAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PensionAmortizationMethod (Straight Line, Effective Interest)
type PensionAmortizationMethod struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // STRAIGHT_LINE, EFFECTIVE_INTEREST
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// ANNUITY MODELS (Retiree Life Annuity)
// ==========================================

// PensionAnnuityInsurer - Life Insurance Companies offering Annuity
type PensionAnnuityInsurer struct {
	ID                  uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name                string                 `gorm:"not null" json:"name"`
	NAICOMLicenseNumber string                 `gorm:"size:50;uniqueIndex" json:"naicom_license_number"`
	IsNAICOMLicensed    bool                   `gorm:"default:true" json:"is_naicom_licensed"`
	PaidUpCapital       float64                `gorm:"type:numeric(18,2)" json:"paid_up_capital"` // Min N2bn
	SolvencyRatio       float64                `gorm:"type:numeric(5,2)" json:"solvency_ratio"`   // Min 150%
	EntityID            *uuid.UUID             `gorm:"type:uuid" json:"entity_id"`
	Entity              *PensionEligibleEntity `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// PensionAnnuityContract - The formal agreement between Retiree and Insurer
type PensionAnnuityContract struct {
	ID                   uuid.UUID                 `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID                 `gorm:"type:uuid;not null;index" json:"tenant_id"`
	BenefitApplicationID uuid.UUID                 `gorm:"type:uuid;not null" json:"benefit_application_id"`
	BenefitApplication   PensionBenefitApplication `gorm:"foreignKey:BenefitApplicationID" json:"benefit_application"`

	InsurerID uuid.UUID             `gorm:"type:uuid;not null" json:"insurer_id"`
	Insurer   PensionAnnuityInsurer `gorm:"foreignKey:InsurerID" json:"insurer"`

	ContractNumber string `gorm:"size:100;uniqueIndex" json:"contract_number"`

	// Product Type (Zero Hardcoding)
	ProductTypeID *uuid.UUID                 `gorm:"type:uuid" json:"product_type_id"`
	ProductType   *PensionAnnuityProductType `gorm:"foreignKey:ProductTypeID" json:"product_type,omitempty"`

	// Premium Details
	PremiumAmount float64    `gorm:"type:numeric(18,2)" json:"premium_amount"`
	TransferDate  *time.Time `json:"transfer_date"`

	// Annuity Terms
	GuaranteePeriodYears int     `json:"guarantee_period_years"` // Min 10
	MonthlyPaymentAmount float64 `gorm:"type:numeric(18,2)" json:"monthly_payment_amount"`

	// Payment Frequency (Zero Hardcoding)
	PaymentFrequencyID *uuid.UUID               `gorm:"type:uuid" json:"payment_frequency_id"`
	PaymentFrequency   *PensionPaymentFrequency `gorm:"foreignKey:PaymentFrequencyID" json:"payment_frequency,omitempty"`

	FirstPaymentDate *time.Time `json:"first_payment_date"`

	// Status (Zero Hardcoding)
	StatusID          *uuid.UUID             `gorm:"type:uuid" json:"status_id"`
	Status            *PensionContractStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	ActivationDate    *time.Time             `json:"activation_date"`
	TerminationDate   *time.Time             `json:"termination_date"`
	TerminationReason string                 `gorm:"size:100" json:"termination_reason"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PensionAnnuityBeneficiary - Designated beneficiaries for the annuity
type PensionAnnuityBeneficiary struct {
	ID         uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContractID uuid.UUID              `gorm:"type:uuid;not null;index" json:"contract_id"`
	Contract   PensionAnnuityContract `gorm:"foreignKey:ContractID" json:"contract"`

	NextOfKinID uuid.UUID        `gorm:"type:uuid;not null" json:"next_of_kin_id"`
	NextOfKin   PensionNextOfKin `gorm:"foreignKey:NextOfKinID" json:"next_of_kin"`

	AllocationPercent float64 `gorm:"type:numeric(5,2)" json:"allocation_percent"` // Must total 100%
	IsPrimary         bool    `gorm:"default:false" json:"is_primary"`

	CreatedAt time.Time `json:"created_at"`
}

// PensionAnnuityPayment - Record of monthly annuity payments
type PensionAnnuityPayment struct {
	ID         uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ContractID uuid.UUID              `gorm:"type:uuid;not null;index" json:"contract_id"`
	Contract   PensionAnnuityContract `gorm:"foreignKey:ContractID" json:"contract"`

	PaymentDate time.Time `gorm:"not null;index" json:"payment_date"`
	Amount      float64   `gorm:"type:numeric(18,2)" json:"amount"`
	Status      string    `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, PAID, FAILED

	BankAccount    string `gorm:"size:50" json:"bank_account"`
	TransactionRef string `gorm:"size:100" json:"transaction_ref"`

	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ==========================================
// ANNUITY LOOKUP TABLES (Zero Hardcoding)
// ==========================================

// PensionAnnuityProductType - Types of annuity products
type PensionAnnuityProductType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // LIFE_ANNUITY, JOINT_LIFE, DEFERRED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PensionPaymentFrequency - Payment frequency options
type PensionPaymentFrequency struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // MONTHLY, QUARTERLY, ANNUALLY
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PensionContractStatus - Contract lifecycle statuses
type PensionContractStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PENDING, ACTIVE, TERMINATED, SUSPENDED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// SECTION 5: ASSET SEGREGATION TABLES
// ==========================================

// LegacyAssetSegregatedAccount - Separate custody accounts for legacy assets
type LegacyAssetSegregatedAccount struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`
	CustodianID  uuid.UUID         `gorm:"type:uuid;not null" json:"custodian_id"`
	Custodian    PensionCustodian  `gorm:"foreignKey:CustodianID" json:"custodian"`

	AccountNumber  string             `gorm:"size:50;uniqueIndex" json:"account_number"`
	AccountTypeID  *uuid.UUID         `gorm:"type:uuid" json:"account_type_id"` // Zero hardcoding
	AccountType    *LegacyAccountType `gorm:"foreignKey:AccountTypeID" json:"account_type,omitempty"`
	OpeningDate    time.Time          `json:"opening_date"`
	CurrentBalance float64            `gorm:"type:numeric(18,2)" json:"current_balance"`

	IsPhysicallySeparated bool `gorm:"default:true" json:"is_physically_separated"`
	HasSeparateGL         bool `gorm:"default:true" json:"has_separate_gl"`

	StatusID  *uuid.UUID     `gorm:"type:uuid" json:"status_id"` // Zero hardcoding
	Status    *AccountStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// LegacyAssetTransaction - Transaction-level classification tracking
type LegacyAssetTransaction struct {
	ID                  uuid.UUID                    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SegregatedAccountID uuid.UUID                    `gorm:"type:uuid;not null;index" json:"segregated_account_id"`
	SegregatedAccount   LegacyAssetSegregatedAccount `gorm:"foreignKey:SegregatedAccountID" json:"segregated_account"`

	TransactionDate   time.Time        `gorm:"not null;index" json:"transaction_date"`
	TransactionTypeID *uuid.UUID       `gorm:"type:uuid" json:"transaction_type_id"` // Zero hardcoding
	TransactionType   *TransactionType `gorm:"foreignKey:TransactionTypeID" json:"transaction_type,omitempty"`
	Description       string           `gorm:"type:text" json:"description"`

	Amount             float64 `gorm:"type:numeric(18,2)" json:"amount"`
	DebitCredit        string  `gorm:"size:10" json:"debit_credit"`                         // DEBIT, CREDIT
	FundClassification string  `gorm:"size:20;default:'LEGACY'" json:"fund_classification"` // Must be LEGACY
	GLCode             string  `gorm:"size:50" json:"gl_code"`

	RecordedBy uuid.UUID `gorm:"type:uuid" json:"recorded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

// LegacyAssetSegregationAudit - Audit trail for segregation compliance
type LegacyAssetSegregationAudit struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	AuditDate   time.Time  `gorm:"not null;index" json:"audit_date"`
	AuditTypeID *uuid.UUID `gorm:"type:uuid" json:"audit_type_id"` // Zero hardcoding
	AuditType   *AuditType `gorm:"foreignKey:AuditTypeID" json:"audit_type,omitempty"`

	IsSegregated          bool              `json:"is_segregated"`
	HasSeparateAccounting bool              `json:"has_separate_accounting"`
	NoCPSCommingling      bool              `json:"no_cps_commingling"`
	ComplianceStatusID    *uuid.UUID        `gorm:"type:uuid" json:"compliance_status_id"` // Zero hardcoding
	ComplianceStatus      *ComplianceStatus `gorm:"foreignKey:ComplianceStatusID" json:"compliance_status,omitempty"`

	IssuesIdentified  string `gorm:"type:text" json:"issues_identified"`
	CorrectiveActions string `gorm:"type:text" json:"corrective_actions"`
	AuditorName       string `gorm:"size:100" json:"auditor_name"`
	AuditorFirm       string `gorm:"size:100" json:"auditor_firm"`

	// Workflow Tracking
	AuditWorkflowID       string `gorm:"size:100" json:"audit_workflow_id"`
	ReconciliationStatus  string `gorm:"size:50" json:"reconciliation_status"`
	DiscrepanciesFound    int    `json:"discrepancies_found"`
	DiscrepanciesResolved int    `json:"discrepancies_resolved"`

	CreatedAt time.Time `json:"created_at"`
}

// ==========================================
// SECTION 5: LOOKUP TABLES (Zero Hardcoding)
// ==========================================

// LegacyAccountType - Types of legacy accounts
type LegacyAccountType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // LEGACY_DB, LEGACY_NSITF
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// AccountStatus - Account lifecycle statuses
type AccountStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // ACTIVE, CLOSED, SUSPENDED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// TransactionType - Types of transactions
type TransactionType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // CONTRIBUTION, BENEFIT_PAYMENT, INVESTMENT, DIVESTMENT
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// AuditType - Types of audits
type AuditType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PERIODIC, INCIDENT, REGULATORY
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ComplianceStatus - Compliance assessment statuses
type ComplianceStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // COMPLIANT, NON_COMPLIANT, REMEDIATION
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// SECTION 6: INVESTMENT COMPLIANCE TABLES
// ==========================================

// LegacyInvestmentHolding - Investment positions for legacy funds
type LegacyInvestmentHolding struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`
	InstrumentID uuid.UUID         `gorm:"type:uuid;not null" json:"instrument_id"`
	Instrument   PensionInstrument `gorm:"foreignKey:InstrumentID" json:"instrument"`

	Quantity        float64   `gorm:"type:numeric(18,4)" json:"quantity"`
	AverageCost     float64   `gorm:"type:numeric(18,4)" json:"average_cost"`
	MarketValue     float64   `gorm:"type:numeric(18,2)" json:"market_value"`
	AcquisitionDate time.Time `json:"acquisition_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LegacyInvestmentLimit - Investment limits for legacy funds
type LegacyInvestmentLimit struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	LimitTypeID  *uuid.UUID           `gorm:"type:uuid" json:"limit_type_id"`
	LimitType    *InvestmentLimitType `gorm:"foreignKey:LimitTypeID" json:"limit_type,omitempty"`
	AssetClassID *uuid.UUID           `gorm:"type:uuid" json:"asset_class_id"`
	AssetClass   *PensionAssetClass   `gorm:"foreignKey:AssetClassID" json:"asset_class,omitempty"`

	MaximumPercent  float64 `gorm:"type:numeric(5,2)" json:"maximum_percent"`
	CurrentExposure float64 `gorm:"type:numeric(5,2)" json:"current_exposure"`
	IsBreached      bool    `json:"is_breached"`

	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date"`

	// Workflow Tracking
	MonitoringWorkflowID  string     `gorm:"size:100" json:"monitoring_workflow_id"`
	BreachDetectedAt      *time.Time `json:"breach_detected_at"`
	RemediationDeadline   *time.Time `json:"remediation_deadline"`
	RemediationWorkflowID string     `gorm:"size:100" json:"remediation_workflow_id"`
	AutoRebalanceEnabled  bool       `gorm:"default:false" json:"auto_rebalance_enabled"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LegacyInvestmentPolicy - Investment policy for legacy funds
type LegacyInvestmentPolicy struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	PolicyDocument    string    `gorm:"size:255" json:"policy_document"`
	EffectiveDate     time.Time `gorm:"not null" json:"effective_date"`
	ApprovalDate      time.Time `json:"approval_date"`
	BoardApprovalRef  string    `gorm:"size:100" json:"board_approval_ref"`
	PenComApprovalRef string    `gorm:"size:100" json:"pencom_approval_ref"`

	StatusID *uuid.UUID    `gorm:"type:uuid" json:"status_id"`
	Status   *PolicyStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LegacyInvestmentComplianceReport - Periodic compliance reporting
type LegacyInvestmentComplianceReport struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	ReportPeriodStart   time.Time `gorm:"not null" json:"report_period_start"`
	ReportPeriodEnd     time.Time `gorm:"not null" json:"report_period_end"`
	TotalPortfolioValue float64   `gorm:"type:numeric(18,2)" json:"total_portfolio_value"`
	BreachesCount       int       `json:"breaches_count"`

	SubmissionDate       *time.Time `json:"submission_date"`
	PenComAcknowledgment string     `gorm:"size:100" json:"pencom_acknowledgment"`
	CreatedAt            time.Time  `json:"created_at"`
}

// InvestmentLimitType - Types of investment limits
type InvestmentLimitType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // ASSET_CLASS, SINGLE_ISSUER, SECTOR
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PolicyStatus - Investment policy statuses
type PolicyStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // DRAFT, APPROVED, ACTIVE, SUPERSEDED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// SECTION 7: REPORTING TO PENCOM FRAMEWORK
// ==========================================

// LegacyPensionReport - Unified reporting framework
type LegacyPensionReport struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	ReportTypeID *uuid.UUID  `gorm:"type:uuid;not null" json:"report_type_id"`
	ReportType   *ReportType `gorm:"foreignKey:ReportTypeID" json:"report_type"`

	ReportPeriodStart time.Time  `gorm:"not null;index" json:"report_period_start"`
	ReportPeriodEnd   time.Time  `gorm:"not null;index" json:"report_period_end"`
	DueDate           time.Time  `json:"due_date"`
	SubmissionDate    *time.Time `json:"submission_date"`

	StatusID         *uuid.UUID    `gorm:"type:uuid" json:"status_id"`
	Status           *ReportStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	PenComReceiptRef string        `gorm:"size:100" json:"pencom_receipt_ref"`

	// Workflow Tracking
	GenerationWorkflowID string     `gorm:"size:100" json:"generation_workflow_id"`
	AutoGenerated        bool       `gorm:"default:false" json:"auto_generated"`
	GenerationAttempts   int        `json:"generation_attempts"`
	LastReminderSent     *time.Time `json:"last_reminder_sent"`
	EscalatedToCEO       bool       `gorm:"default:false" json:"escalated_to_ceo"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ReportSubmission - Track submission attempts
type ReportSubmission struct {
	ID       uuid.UUID           `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID uuid.UUID           `gorm:"type:uuid;not null;index" json:"report_id"`
	Report   LegacyPensionReport `gorm:"foreignKey:ReportID" json:"report"`

	SubmittedBy       uuid.UUID         `gorm:"type:uuid;not null" json:"submitted_by"`
	SubmissionDate    time.Time         `gorm:"not null" json:"submission_date"`
	MethodID          *uuid.UUID        `gorm:"type:uuid" json:"method_id"`
	Method            *SubmissionMethod `gorm:"foreignKey:MethodID" json:"method,omitempty"`
	AcknowledgmentNum string            `gorm:"size:100" json:"acknowledgment_num"`
	FilePath          string            `gorm:"size:255" json:"file_path"`

	CreatedAt time.Time `json:"created_at"`
}

// ReportDeficiency - Track PenCom issues
type ReportDeficiency struct {
	ID       uuid.UUID           `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID uuid.UUID           `gorm:"type:uuid;not null;index" json:"report_id"`
	Report   LegacyPensionReport `gorm:"foreignKey:ReportID" json:"report"`

	IssueDescription    string              `gorm:"type:text;not null" json:"issue_description"`
	SeverityID          *uuid.UUID          `gorm:"type:uuid" json:"severity_id"`
	Severity            *DeficiencySeverity `gorm:"foreignKey:SeverityID" json:"severity,omitempty"`
	RemediationRequired string              `gorm:"type:text" json:"remediation_required"`
	RemediationDeadline time.Time           `json:"remediation_deadline"`
	ResolutionStatusID  *uuid.UUID          `gorm:"type:uuid" json:"resolution_status_id"`
	ResolutionStatus    *ResolutionStatus   `gorm:"foreignKey:ResolutionStatusID" json:"resolution_status,omitempty"`
	ResolvedDate        *time.Time          `json:"resolved_date"`

	// Workflow Tracking
	ResolutionWorkflowID string    `gorm:"size:100" json:"resolution_workflow_id"`
	OwnerID              uuid.UUID `gorm:"type:uuid" json:"owner_id"`
	RemindersSent        int       `json:"reminders_sent"`
	EscalationPath       string    `gorm:"type:text" json:"escalation_path"`

	CreatedAt time.Time `json:"created_at"`
}

// ReportingSchedule - Automated reporting schedule
type ReportingSchedule struct {
	ID           uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LegacyFundID uuid.UUID         `gorm:"type:uuid;not null;index" json:"legacy_fund_id"`
	LegacyFund   LegacyPensionFund `gorm:"foreignKey:LegacyFundID" json:"legacy_fund"`

	ReportTypeID *uuid.UUID          `gorm:"type:uuid;not null" json:"report_type_id"`
	ReportType   *ReportType         `gorm:"foreignKey:ReportTypeID" json:"report_type"`
	FrequencyID  *uuid.UUID          `gorm:"type:uuid" json:"frequency_id"`
	Frequency    *ReportingFrequency `gorm:"foreignKey:FrequencyID" json:"frequency,omitempty"`
	NextDueDate  time.Time           `json:"next_due_date"`
	AutoGenerate bool                `gorm:"default:false" json:"auto_generate"`

	CreatedAt time.Time `json:"created_at"`
}

// ReportType - Types of reports
type ReportType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // CUSTODY, ACTUARIAL, SEGREGATION, INVESTMENT
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ReportStatus - Report statuses
type ReportStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PENDING, SUBMITTED, ACKNOWLEDGED, REJECTED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// SubmissionMethod - Submission methods
type SubmissionMethod struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PORTAL, EMAIL, PHYSICAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// DeficiencySeverity - Deficiency severity levels
type DeficiencySeverity struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // MINOR, MAJOR, CRITICAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ResolutionStatus - Resolution statuses
type ResolutionStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // OPEN, IN_PROGRESS, RESOLVED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ReportingFrequency - Reporting frequencies
type ReportingFrequency struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // MONTHLY, QUARTERLY, ANNUAL, TRIENNIAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// PENSION FUND AUDIT MODELS
// ==========================================

// ProfessionalBody - Accounting professional bodies
type ProfessionalBody struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // ICAN, ACCA, ICAEW
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// AuditStatus - Audit engagement statuses
type AuditStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PLANNED, IN_PROGRESS, COMPLETED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// AuditOpinion - Types of audit opinions
type AuditOpinion struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // UNQUALIFIED, QUALIFIED, ADVERSE, DISCLAIMER
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PensionAuditFirm - External audit firms
type PensionAuditFirm struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name               string    `gorm:"not null;uniqueIndex" json:"name"`
	RegistrationNumber string    `gorm:"size:50;uniqueIndex" json:"registration_number"`

	ProfessionalBodyID *uuid.UUID        `gorm:"type:uuid" json:"professional_body_id"`
	ProfessionalBody   *ProfessionalBody `gorm:"foreignKey:ProfessionalBodyID" json:"professional_body,omitempty"`

	IsRegistered         bool   `gorm:"default:true" json:"is_registered"`
	HasPensionExperience bool   `gorm:"default:false" json:"has_pension_experience"`
	ContactEmail         string `gorm:"size:100" json:"contact_email"`
	ContactPhone         string `gorm:"size:20" json:"contact_phone"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PensionAuditEngagement - Audit assignments
type PensionAuditEngagement struct {
	ID          uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	AuditFirmID uuid.UUID        `gorm:"type:uuid;not null" json:"audit_firm_id"`
	AuditFirm   PensionAuditFirm `gorm:"foreignKey:AuditFirmID" json:"audit_firm"`

	FinancialYear int       `gorm:"not null" json:"financial_year"`
	YearEndDate   time.Time `json:"year_end_date"`

	ScopeFinancialStatements bool `gorm:"default:true" json:"scope_financial_statements"`
	ScopeCompliance          bool `gorm:"default:true" json:"scope_compliance"`
	ScopeInternalControls    bool `gorm:"default:true" json:"scope_internal_controls"`

	IsIndependent  bool       `json:"is_independent"`
	EngagementDate time.Time  `json:"engagement_date"`
	FieldworkStart *time.Time `json:"fieldwork_start"`
	FieldworkEnd   *time.Time `json:"fieldwork_end"`
	ReportDate     *time.Time `json:"report_date"`

	StatusID *uuid.UUID   `gorm:"type:uuid" json:"status_id"`
	Status   *AuditStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	// Workflow Tracking
	WorkflowID       string     `gorm:"size:100" json:"workflow_id"`
	WorkflowRunID    string     `gorm:"size:100" json:"workflow_run_id"`
	WorkflowStatus   string     `gorm:"size:50" json:"workflow_status"`
	NextReminderDate *time.Time `json:"next_reminder_date"`
	EscalationLevel  int        `json:"escalation_level"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PensionAuditReport - Audit report details
type PensionAuditReport struct {
	ID           uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EngagementID uuid.UUID              `gorm:"type:uuid;not null;index" json:"engagement_id"`
	Engagement   PensionAuditEngagement `gorm:"foreignKey:EngagementID" json:"engagement"`

	ReportNumber string    `gorm:"size:100;uniqueIndex" json:"report_number"`
	ReportDate   time.Time `gorm:"not null" json:"report_date"`

	OpinionID *uuid.UUID    `gorm:"type:uuid" json:"opinion_id"`
	Opinion   *AuditOpinion `gorm:"foreignKey:OpinionID" json:"opinion,omitempty"`

	OpinionBasis    string `gorm:"type:text" json:"opinion_basis"`
	KeyFindings     string `gorm:"type:text" json:"key_findings"`
	Recommendations string `gorm:"type:text" json:"recommendations"`

	SubmittedToPenCom    bool       `gorm:"default:false" json:"submitted_to_pencom"`
	PenComSubmissionDate *time.Time `json:"pencom_submission_date"`
	PenComAcknowledgment string     `gorm:"size:100" json:"pencom_acknowledgment"`

	ReportFilePath string `gorm:"size:255" json:"report_file_path"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PensionAuditFinding - Individual audit findings
type PensionAuditFinding struct {
	ID       uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ReportID uuid.UUID          `gorm:"type:uuid;not null;index" json:"report_id"`
	Report   PensionAuditReport `gorm:"foreignKey:ReportID" json:"report"`

	FindingTitle  string `gorm:"size:200;not null" json:"finding_title"`
	FindingDetail string `gorm:"type:text" json:"finding_detail"`

	SeverityID *uuid.UUID          `gorm:"type:uuid" json:"severity_id"`
	Severity   *DeficiencySeverity `gorm:"foreignKey:SeverityID" json:"severity,omitempty"`

	Recommendation     string `gorm:"type:text" json:"recommendation"`
	ManagementResponse string `gorm:"type:text" json:"management_response"`

	ResolutionStatusID *uuid.UUID        `gorm:"type:uuid" json:"resolution_status_id"`
	ResolutionStatus   *ResolutionStatus `gorm:"foreignKey:ResolutionStatusID" json:"resolution_status,omitempty"`

	TargetResolutionDate *time.Time `json:"target_resolution_date"`
	ActualResolutionDate *time.Time `json:"actual_resolution_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// TEMPORAL WORKFLOW INFRASTRUCTURE
// ==========================================

// WorkflowType - Types of workflows
type WorkflowType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // AUDIT_SCHEDULE, REPORT_DEADLINE, LIMIT_MONITOR
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// WorkflowStatus - Workflow execution statuses
type WorkflowStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // RUNNING, COMPLETED, FAILED, CANCELLED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// WorkflowExecution - Centralized workflow tracking
type WorkflowExecution struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID    string    `gorm:"size:100;index" json:"workflow_id"`
	WorkflowRunID string    `gorm:"size:100;uniqueIndex" json:"workflow_run_id"`

	WorkflowTypeID *uuid.UUID    `gorm:"type:uuid" json:"workflow_type_id"`
	WorkflowType   *WorkflowType `gorm:"foreignKey:WorkflowTypeID" json:"workflow_type,omitempty"`

	EntityType string    `gorm:"size:50" json:"entity_type"` // AUDIT, REPORT, TRANSFER, VALUATION
	EntityID   uuid.UUID `gorm:"type:uuid;index" json:"entity_id"`

	StatusID *uuid.UUID      `gorm:"type:uuid" json:"status_id"`
	Status   *WorkflowStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	StartedAt    time.Time  `gorm:"not null;index" json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	RetryCount   int        `json:"retry_count"`
	InitiatedBy  uuid.UUID  `gorm:"type:uuid" json:"initiated_by"`
	Metadata     string     `gorm:"type:jsonb" json:"metadata"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// NOTIFICATION SYSTEM (Zero Hardcoding)
// ==========================================

// NotificationType - Types of notifications
type NotificationType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // EMAIL, SMS, IN_APP, PUSH
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// NotificationPriority - Priority levels
type NotificationPriority struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // LOW, MEDIUM, HIGH, CRITICAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// NotificationTemplate - Reusable notification templates
type NotificationTemplate struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code         string    `gorm:"uniqueIndex;not null" json:"code"` // AUDIT_REMINDER, REPORT_OVERDUE
	Subject      string    `gorm:"size:200" json:"subject"`
	BodyTemplate string    `gorm:"type:text" json:"body_template"` // HTML with {{placeholders}}

	NotificationTypeID *uuid.UUID        `gorm:"type:uuid" json:"notification_type_id"`
	NotificationType   *NotificationType `gorm:"foreignKey:NotificationTypeID" json:"notification_type,omitempty"`

	PriorityID *uuid.UUID            `gorm:"type:uuid" json:"priority_id"`
	Priority   *NotificationPriority `gorm:"foreignKey:PriorityID" json:"priority,omitempty"`

	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DeliveryStatus - Notification delivery statuses
type DeliveryStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // SENT, DELIVERED, FAILED, BOUNCED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// NotificationLog - Notification delivery tracking
type NotificationLog struct {
	ID         uuid.UUID            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TemplateID uuid.UUID            `gorm:"type:uuid;not null;index" json:"template_id"`
	Template   NotificationTemplate `gorm:"foreignKey:TemplateID" json:"template"`

	RecipientID uuid.UUID `gorm:"type:uuid;not null;index" json:"recipient_id"` // User ID
	SentAt      time.Time `gorm:"not null;index" json:"sent_at"`

	DeliveryStatusID *uuid.UUID      `gorm:"type:uuid" json:"delivery_status_id"`
	DeliveryStatus   *DeliveryStatus `gorm:"foreignKey:DeliveryStatusID" json:"delivery_status,omitempty"`

	EntityType string    `gorm:"size:50" json:"entity_type"` // AUDIT, REPORT, LIMIT
	EntityID   uuid.UUID `gorm:"type:uuid;index" json:"entity_id"`

	ErrorMessage string    `gorm:"type:text" json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}

// ==========================================
// COMPLIANCE OFFICERS (Zero Hardcoding)
// ==========================================

// ComplianceOfficer - Designated compliance officers
type ComplianceOfficer struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	EmployeeID uuid.UUID `gorm:"type:uuid;not null" json:"employee_id"`
	Employee   Employee  `gorm:"foreignKey:EmployeeID" json:"employee"`

	// Qualifications
	HasDegree                 bool   `json:"has_degree"`
	DegreeField               string `gorm:"size:100" json:"degree_field"`
	ProfessionalCertification string `gorm:"size:100" json:"professional_certification"`
	YearsOfExperience         int    `json:"years_of_experience"`
	HasComplianceBackground   bool   `json:"has_compliance_background"`

	// Appointment
	AppointedBy            string     `gorm:"size:50" json:"appointed_by"` // BOARD
	AppointmentDate        time.Time  `json:"appointment_date"`
	PenComNotified         bool       `gorm:"default:false" json:"pencom_notified"`
	PenComNotificationDate *time.Time `json:"pencom_notification_date"`

	// Independence
	ReportsTo            string `gorm:"size:50" json:"reports_to"` // BOARD, CEO
	HasOperationalDuties bool   `gorm:"default:false" json:"has_operational_duties"`

	// Reporting
	SubmitsBoardReports  bool `gorm:"default:true" json:"submits_board_reports"`
	SubmitsPenComReports bool `gorm:"default:true" json:"submits_pencom_reports"`

	StatusID *uuid.UUID               `gorm:"type:uuid" json:"status_id"`
	Status   *ComplianceOfficerStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	EffectiveDate time.Time  `json:"effective_date"`
	EndDate       *time.Time `json:"end_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ComplianceOfficerStatus - Status of compliance officer
type ComplianceOfficerStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // ACTIVE, INACTIVE, SUSPENDED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ComplianceReport - Reports submitted by compliance officer
type ComplianceReport struct {
	ID                  uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ComplianceOfficerID uuid.UUID         `gorm:"type:uuid;not null;index" json:"compliance_officer_id"`
	ComplianceOfficer   ComplianceOfficer `gorm:"foreignKey:ComplianceOfficerID" json:"compliance_officer"`

	ReportPeriodStart time.Time `gorm:"not null" json:"report_period_start"`
	ReportPeriodEnd   time.Time `gorm:"not null" json:"report_period_end"`

	ReportTypeID *uuid.UUID  `gorm:"type:uuid" json:"report_type_id"`
	ReportType   *ReportType `gorm:"foreignKey:ReportTypeID" json:"report_type,omitempty"`

	FindingsSummary        string `gorm:"type:text" json:"findings_summary"`
	RecommendationsSummary string `gorm:"type:text" json:"recommendations_summary"`

	SubmittedToBoard    bool       `gorm:"default:false" json:"submitted_to_board"`
	BoardSubmissionDate *time.Time `json:"board_submission_date"`

	SubmittedToPenCom    bool       `gorm:"default:false" json:"submitted_to_pencom"`
	PenComSubmissionDate *time.Time `json:"pencom_submission_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ComplianceOfficerTraining - Training and CPD tracking
type ComplianceOfficerTraining struct {
	ID                  uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ComplianceOfficerID uuid.UUID         `gorm:"type:uuid;not null;index" json:"compliance_officer_id"`
	ComplianceOfficer   ComplianceOfficer `gorm:"foreignKey:ComplianceOfficerID" json:"compliance_officer"`

	TrainingTypeID *uuid.UUID    `gorm:"type:uuid" json:"training_type_id"`
	TrainingType   *TrainingType `gorm:"foreignKey:TrainingTypeID" json:"training_type,omitempty"`

	TrainingProvider  string     `gorm:"size:200" json:"training_provider"`
	TrainingDate      time.Time  `gorm:"not null" json:"training_date"`
	ExpiryDate        *time.Time `json:"expiry_date"`
	CertificateNumber string     `gorm:"size:100" json:"certificate_number"`
	CPDHours          int        `json:"cpd_hours"` // Continuing Professional Development

	StatusID *uuid.UUID      `gorm:"type:uuid" json:"status_id"`
	Status   *TrainingStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	// Workflow tracking
	ReminderWorkflowID string     `gorm:"size:100" json:"reminder_workflow_id"`
	NextReminderDate   *time.Time `json:"next_reminder_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ComplianceBreachLog - Compliance breaches identified
type ComplianceBreachLog struct {
	ID                  uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ComplianceOfficerID uuid.UUID         `gorm:"type:uuid;not null;index" json:"compliance_officer_id"`
	ComplianceOfficer   ComplianceOfficer `gorm:"foreignKey:ComplianceOfficerID" json:"compliance_officer"`

	BreachTypeID *uuid.UUID  `gorm:"type:uuid" json:"breach_type_id"`
	BreachType   *BreachType `gorm:"foreignKey:BreachTypeID" json:"breach_type,omitempty"`

	BreachDate     time.Time `gorm:"not null;index" json:"breach_date"`
	IdentifiedDate time.Time `gorm:"not null" json:"identified_date"`

	Description  string `gorm:"type:text;not null" json:"description"`
	AffectedArea string `gorm:"size:200" json:"affected_area"`
	RootCause    string `gorm:"type:text" json:"root_cause"`

	SeverityID *uuid.UUID          `gorm:"type:uuid" json:"severity_id"`
	Severity   *DeficiencySeverity `gorm:"foreignKey:SeverityID" json:"severity,omitempty"`

	// Reporting
	ReportedToBoard  bool       `gorm:"default:false" json:"reported_to_board"`
	BoardReportDate  *time.Time `json:"board_report_date"`
	ReportedToPenCom bool       `gorm:"default:false" json:"reported_to_pencom"`
	PenComReportDate *time.Time `json:"pencom_report_date"`

	// Remediation
	RemediationPlan     string    `gorm:"type:text" json:"remediation_plan"`
	RemediationDeadline time.Time `json:"remediation_deadline"`

	RemediationStatusID *uuid.UUID        `gorm:"type:uuid" json:"remediation_status_id"`
	RemediationStatus   *ResolutionStatus `gorm:"foreignKey:RemediationStatusID" json:"remediation_status,omitempty"`

	// Workflow tracking
	RemediationWorkflowID string `gorm:"size:100" json:"remediation_workflow_id"`
	EscalationLevel       int    `json:"escalation_level"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// COMPLIANCE OFFICERS LOOKUP TABLES
// ==========================================

// TrainingType - Types of compliance training
type TrainingType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // AML, DATA_PROTECTION, ETHICS, REGULATORY_UPDATE
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	IsRequired  bool      `gorm:"default:false" json:"is_required"`
	Frequency   string    `gorm:"size:50" json:"frequency"` // ANNUAL, BIENNIAL, ONE_TIME
}

// TrainingStatus - Training completion statuses
type TrainingStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // COMPLETED, EXPIRED, IN_PROGRESS, SCHEDULED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// BreachType - Types of compliance breaches
type BreachType struct {
	ID                         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code                       string    `gorm:"uniqueIndex;not null" json:"code"` // INVESTMENT_LIMIT, REPORTING_DELAY, GOVERNANCE, AML
	Name                       string    `gorm:"not null" json:"name"`
	Description                string    `json:"description"`
	RequiresPenComNotification bool      `gorm:"default:false" json:"requires_pencom_notification"`
}

// ==========================================
// DATA PRIVACY & PROTECTION (Zero Hardcoding)
// ==========================================

// DataSubject - Individuals whose data is processed
type DataSubject struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	SubjectTypeID *uuid.UUID       `gorm:"type:uuid" json:"subject_type_id"`
	SubjectType   *DataSubjectType `gorm:"foreignKey:SubjectTypeID" json:"subject_type,omitempty"`

	ReferenceID uuid.UUID `gorm:"type:uuid;not null;index" json:"reference_id"` // Employee, Retiree, etc.

	ConsentObtained   bool       `gorm:"default:false" json:"consent_obtained"`
	ConsentDate       *time.Time `json:"consent_date"`
	ConsentMethod     string     `gorm:"size:50" json:"consent_method"` // DIGITAL, WRITTEN, VERBAL
	ConsentExpiryDate *time.Time `json:"consent_expiry_date"`

	// Workflow tracking
	ConsentRenewalWorkflowID string     `gorm:"size:100" json:"consent_renewal_workflow_id"`
	NextRenewalReminder      *time.Time `json:"next_renewal_reminder"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DataProcessingActivity - Track data processing activities
type DataProcessingActivity struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	ActivityName string `gorm:"size:200;not null" json:"activity_name"`
	Purpose      string `gorm:"type:text;not null" json:"purpose"`

	LegalBasisID *uuid.UUID  `gorm:"type:uuid" json:"legal_basis_id"`
	LegalBasis   *LegalBasis `gorm:"foreignKey:LegalBasisID" json:"legal_basis,omitempty"`

	DataCategories string `gorm:"type:text" json:"data_categories"` // JSON array

	RetentionPeriodDays int  `json:"retention_period_days"`
	SecureDisposal      bool `gorm:"default:true" json:"secure_disposal"`

	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DataBreachIncident - Data breach tracking (extends ComplianceBreachLog)
type DataBreachIncident struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	BreachDate   time.Time `gorm:"not null;index" json:"breach_date"`
	DetectedDate time.Time `gorm:"not null" json:"detected_date"`

	BreachTypeID *uuid.UUID  `gorm:"type:uuid" json:"breach_type_id"`
	BreachType   *BreachType `gorm:"foreignKey:BreachTypeID" json:"breach_type,omitempty"`

	Description     string `gorm:"type:text;not null" json:"description"`
	AffectedRecords int    `json:"affected_records"`
	DataCategories  string `gorm:"type:text" json:"data_categories"` // JSON array

	SeverityID *uuid.UUID          `gorm:"type:uuid" json:"severity_id"`
	Severity   *DeficiencySeverity `gorm:"foreignKey:SeverityID" json:"severity,omitempty"`

	// Notifications
	AuthorityNotified         bool       `gorm:"default:false" json:"authority_notified"`
	AuthorityNotificationDate *time.Time `json:"authority_notification_date"`
	SubjectsNotified          bool       `gorm:"default:false" json:"subjects_notified"`
	SubjectsNotificationDate  *time.Time `json:"subjects_notification_date"`

	// Remediation
	ContainmentActions  string `gorm:"type:text" json:"containment_actions"`
	RemediationPlan     string `gorm:"type:text" json:"remediation_plan"`
	RemediationComplete bool   `gorm:"default:false" json:"remediation_complete"`

	// Workflow tracking
	BreachWorkflowID     string    `gorm:"size:100" json:"breach_workflow_id"`
	NotificationDeadline time.Time `json:"notification_deadline"` // 72 hours from detection
	EscalationLevel      int       `json:"escalation_level"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DataSubjectRequest - Track data subject rights requests
type DataSubjectRequest struct {
	ID            uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DataSubjectID uuid.UUID   `gorm:"type:uuid;not null;index" json:"data_subject_id"`
	DataSubject   DataSubject `gorm:"foreignKey:DataSubjectID" json:"data_subject"`

	RequestTypeID *uuid.UUID   `gorm:"type:uuid" json:"request_type_id"`
	RequestType   *RequestType `gorm:"foreignKey:RequestTypeID" json:"request_type,omitempty"`

	RequestDate time.Time `gorm:"not null;index" json:"request_date"`
	DueDate     time.Time `json:"due_date"` // 30 days from request

	RequestDetails string `gorm:"type:text" json:"request_details"`

	StatusID *uuid.UUID     `gorm:"type:uuid" json:"status_id"`
	Status   *RequestStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	ResponseDate    *time.Time `json:"response_date"`
	ResponseDetails string     `gorm:"type:text" json:"response_details"`

	// Workflow tracking
	RequestWorkflowID  string `gorm:"size:100" json:"request_workflow_id"`
	RemindersSent      int    `json:"reminders_sent"`
	EscalatedToManager bool   `gorm:"default:false" json:"escalated_to_manager"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// DATA PRIVACY LOOKUP TABLES
// ==========================================

// DataSubjectType - Types of data subjects
type DataSubjectType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // EMPLOYEE, RETIREE, BENEFICIARY, CONTRACTOR
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// LegalBasis - Legal basis for data processing
type LegalBasis struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // CONSENT, CONTRACT, LEGAL_OBLIGATION, LEGITIMATE_INTEREST
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// RequestType - Types of data subject requests
type RequestType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // ACCESS, RECTIFICATION, ERASURE, PORTABILITY, OBJECTION
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// RequestStatus - Status of data subject requests
type RequestStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // RECEIVED, IN_PROGRESS, COMPLETED, REJECTED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// FEES STRUCTURE (Zero Hardcoding)
// ==========================================

// FeeStructure - Regulatory fee structure for operators
type FeeStructure struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	FeeTypeID *uuid.UUID `gorm:"type:uuid" json:"fee_type_id"`
	FeeType   *FeeType   `gorm:"foreignKey:FeeTypeID" json:"fee_type,omitempty"`

	FeePercent float64 `gorm:"type:numeric(5,4)" json:"fee_percent"` // e.g., 0.5% = 0.0050
	FeeAmount  float64 `gorm:"type:numeric(18,2)" json:"fee_amount"` // Fixed amount if applicable

	FeeBasis string `gorm:"size:50" json:"fee_basis"` // AUM, TRANSACTION, FIXED

	RegulatoryCapPercent float64 `gorm:"type:numeric(5,4)" json:"regulatory_cap_percent"`
	IsCompliant          bool    `gorm:"default:true" json:"is_compliant"`

	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FeeTransaction - Track fee charges
type FeeTransaction struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	FeeStructureID uuid.UUID    `gorm:"type:uuid;not null" json:"fee_structure_id"`
	FeeStructure   FeeStructure `gorm:"foreignKey:FeeStructureID" json:"fee_structure"`

	RSAID uuid.UUID `gorm:"type:uuid;index" json:"rsa_id"` // If applicable

	TransactionDate time.Time `gorm:"not null;index" json:"transaction_date"`
	BaseAmount      float64   `gorm:"type:numeric(18,2)" json:"base_amount"` // AUM or transaction amount
	FeeCharged      float64   `gorm:"type:numeric(18,2)" json:"fee_charged"`

	StatusID *uuid.UUID            `gorm:"type:uuid" json:"status_id"`
	Status   *FeeTransactionStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SupervisoryFeePayment - Track PenCom supervisory fee payments
type SupervisoryFeePayment struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	PaymentPeriod time.Time  `gorm:"not null;index" json:"payment_period"` // Month/Quarter
	DueDate       time.Time  `json:"due_date"`
	PaymentDate   *time.Time `json:"payment_date"`

	AmountDue  float64 `gorm:"type:numeric(18,2)" json:"amount_due"`
	AmountPaid float64 `gorm:"type:numeric(18,2)" json:"amount_paid"`

	StatusID *uuid.UUID     `gorm:"type:uuid" json:"status_id"`
	Status   *PaymentStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	PenComReceiptRef string `gorm:"size:100" json:"pencom_receipt_ref"`

	// Workflow tracking
	PaymentWorkflowID string `gorm:"size:100" json:"payment_workflow_id"`
	RemindersSent     int    `json:"reminders_sent"`
	EscalationLevel   int    `json:"escalation_level"`
	OverdueNotified   bool   `gorm:"default:false" json:"overdue_notified"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FeeDisclosure - Track fee disclosure to RSA holders
type FeeDisclosure struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	DisclosurePeriod time.Time `gorm:"not null;index" json:"disclosure_period"` // Annual

	FeeSchedulePublished bool       `gorm:"default:false" json:"fee_schedule_published"`
	PublicationDate      *time.Time `json:"publication_date"`

	AnnualStatementsSent bool       `gorm:"default:false" json:"annual_statements_sent"`
	StatementsSentDate   *time.Time `json:"statements_sent_date"`
	RSAHoldersNotified   int        `json:"rsa_holders_notified"`

	// Workflow tracking
	DisclosureWorkflowID string `gorm:"size:100" json:"disclosure_workflow_id"`
	StatementsGenerated  int    `json:"statements_generated"`
	DeliveryFailures     int    `json:"delivery_failures"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// FEES STRUCTURE LOOKUP TABLES
// ==========================================

// FeeType - Types of fees
type FeeType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // MANAGEMENT, CUSTODIAN, TRANSFER, WITHDRAWAL, SUPERVISORY
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// FeeTransactionStatus - Status of fee transactions
type FeeTransactionStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // CHARGED, REVERSED, WAIVED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// PaymentStatus - Payment statuses
type PaymentStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PENDING, PAID, OVERDUE
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// VIDEO MEETINGS (Zero Hardcoding)
// ==========================================

// VideoMeeting - Multi-tenant video conferencing
type VideoMeeting struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Meeting Details
	Title       string `gorm:"size:200;not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`

	MeetingTypeID *uuid.UUID   `gorm:"type:uuid" json:"meeting_type_id"`
	MeetingType   *MeetingType `gorm:"foreignKey:MeetingTypeID" json:"meeting_type,omitempty"`

	// Scheduling
	ScheduledStart time.Time  `gorm:"not null;index" json:"scheduled_start"`
	ScheduledEnd   time.Time  `gorm:"not null" json:"scheduled_end"`
	ActualStart    *time.Time `json:"actual_start"`
	ActualEnd      *time.Time `json:"actual_end"`
	Timezone       string     `gorm:"size:50;default:'UTC'" json:"timezone"`

	// Host
	HostID    uuid.UUID `gorm:"type:uuid;not null" json:"host_id"`
	CoHostIDs string    `gorm:"type:text" json:"co_host_ids"` // JSON array

	// Meeting Link (Galأ¨ne)
	MeetingURL         string `gorm:"size:500" json:"meeting_url"`
	MeetingPassword    string `gorm:"size:100" json:"meeting_password"`
	GaleneRoomName     string `gorm:"size:100;uniqueIndex" json:"galene_room_name"`
	WaitingRoomEnabled bool   `gorm:"default:false" json:"waiting_room_enabled"`

	// Status
	StatusID *uuid.UUID     `gorm:"type:uuid" json:"status_id"`
	Status   *MeetingStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	// Compliance
	RequiresRecording  bool `gorm:"default:false" json:"requires_recording"`
	RecordingMandatory bool `gorm:"default:false" json:"recording_mandatory"`
	MinutesRequired    bool `gorm:"default:false" json:"minutes_required"`
	QuorumRequired     int  `json:"quorum_required"`

	// Flexible Integration
	RelatedEntityType string     `gorm:"size:50" json:"related_entity_type"` // Committee, Project, Case
	RelatedEntityID   *uuid.UUID `gorm:"type:uuid" json:"related_entity_id"`
	Metadata          string     `gorm:"type:jsonb" json:"metadata"` // Custom fields

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MeetingParticipant - Meeting participants
type MeetingParticipant struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	MeetingID uuid.UUID    `gorm:"type:uuid;not null;index" json:"meeting_id"`
	Meeting   VideoMeeting `gorm:"foreignKey:MeetingID" json:"meeting"`

	ParticipantID uuid.UUID `gorm:"type:uuid;not null" json:"participant_id"` // User ID

	ParticipantTypeID *uuid.UUID       `gorm:"type:uuid" json:"participant_type_id"`
	ParticipantType   *ParticipantType `gorm:"foreignKey:ParticipantTypeID" json:"participant_type,omitempty"`

	RoleID *uuid.UUID       `gorm:"type:uuid" json:"role_id"`
	Role   *ParticipantRole `gorm:"foreignKey:RoleID" json:"role,omitempty"`

	// Attendance
	InvitedAt time.Time  `gorm:"not null" json:"invited_at"`
	JoinedAt  *time.Time `json:"joined_at"`
	LeftAt    *time.Time `json:"left_at"`
	Duration  int        `json:"duration"` // Minutes

	StatusID *uuid.UUID         `gorm:"type:uuid" json:"status_id"`
	Status   *ParticipantStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	// Permissions
	CanShare  bool `gorm:"default:true" json:"can_share"`
	CanRecord bool `gorm:"default:false" json:"can_record"`
	CanSpeak  bool `gorm:"default:true" json:"can_speak"`

	CreatedAt time.Time `json:"created_at"`
}

// MeetingRecording - Meeting recordings
type MeetingRecording struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	MeetingID uuid.UUID    `gorm:"type:uuid;not null;index" json:"meeting_id"`
	Meeting   VideoMeeting `gorm:"foreignKey:MeetingID" json:"meeting"`

	RecordingURL string `gorm:"size:500" json:"recording_url"`
	FilePath     string `gorm:"size:500" json:"file_path"`
	FileSize     int64  `json:"file_size"`
	Duration     int    `json:"duration"` // Minutes

	RecordingTypeID *uuid.UUID     `gorm:"type:uuid" json:"recording_type_id"`
	RecordingType   *RecordingType `gorm:"foreignKey:RecordingTypeID" json:"recording_type,omitempty"`

	StartedAt time.Time `gorm:"not null" json:"started_at"`
	EndedAt   time.Time `gorm:"not null" json:"ended_at"`

	// Storage
	StorageProvider string `gorm:"size:50" json:"storage_provider"` // S3, Azure, Local
	IsEncrypted     bool   `gorm:"default:true" json:"is_encrypted"`

	// Compliance
	RetentionPeriodDays int       `json:"retention_period_days"`
	DeleteAfter         time.Time `json:"delete_after"`
	IsArchived          bool      `gorm:"default:false" json:"is_archived"`

	// Access Control
	IsPublic       bool   `gorm:"default:false" json:"is_public"`
	AllowedViewers string `gorm:"type:text" json:"allowed_viewers"` // JSON array

	CreatedAt time.Time `json:"created_at"`
}

// MeetingMinutes - Meeting minutes
type MeetingMinutes struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	MeetingID uuid.UUID    `gorm:"type:uuid;not null;index" json:"meeting_id"`
	Meeting   VideoMeeting `gorm:"foreignKey:MeetingID" json:"meeting"`

	MinutesContent string `gorm:"type:text" json:"minutes_content"` // Rich text/HTML

	// Approval
	PreparedBy uuid.UUID  `gorm:"type:uuid;not null" json:"prepared_by"`
	PreparedAt time.Time  `gorm:"not null" json:"prepared_at"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`

	StatusID *uuid.UUID     `gorm:"type:uuid" json:"status_id"`
	Status   *MinutesStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	DocumentPath string `gorm:"size:500" json:"document_path"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MeetingAgenda - Meeting agenda items
type MeetingAgenda struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	MeetingID uuid.UUID    `gorm:"type:uuid;not null;index" json:"meeting_id"`
	Meeting   VideoMeeting `gorm:"foreignKey:MeetingID" json:"meeting"`

	ItemNumber  int    `gorm:"not null" json:"item_number"`
	Title       string `gorm:"size:200;not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`

	PresenterID *uuid.UUID `gorm:"type:uuid" json:"presenter_id"`
	Duration    int        `json:"duration"` // Minutes allocated

	AttachmentPaths string `gorm:"type:text" json:"attachment_paths"` // JSON array

	StatusID *uuid.UUID    `gorm:"type:uuid" json:"status_id"`
	Status   *AgendaStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MeetingAction - Action items from meetings
type MeetingAction struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	MeetingID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"meeting_id"`
	Meeting      VideoMeeting   `gorm:"foreignKey:MeetingID" json:"meeting"`
	AgendaItemID *uuid.UUID     `gorm:"type:uuid" json:"agenda_item_id"`
	AgendaItem   *MeetingAgenda `gorm:"foreignKey:AgendaItemID" json:"agenda_item,omitempty"`

	ActionDescription string    `gorm:"type:text;not null" json:"action_description"`
	AssignedTo        uuid.UUID `gorm:"type:uuid;not null" json:"assigned_to"`
	DueDate           time.Time `gorm:"not null" json:"due_date"`

	PriorityID *uuid.UUID      `gorm:"type:uuid" json:"priority_id"`
	Priority   *ActionPriority `gorm:"foreignKey:PriorityID" json:"priority,omitempty"`

	StatusID *uuid.UUID    `gorm:"type:uuid" json:"status_id"`
	Status   *ActionStatus `gorm:"foreignKey:StatusID" json:"status,omitempty"`

	CompletedAt *time.Time `json:"completed_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TenantMeetingType - Tenant-specific meeting types
type TenantMeetingType struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	Code        string `gorm:"size:50;not null" json:"code"`
	Name        string `gorm:"size:100;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	// Default Settings
	DefaultDuration   int  `json:"default_duration"` // Minutes
	RequiresRecording bool `gorm:"default:false" json:"requires_recording"`
	RequiresMinutes   bool `gorm:"default:false" json:"requires_minutes"`
	RequiresApproval  bool `gorm:"default:false" json:"requires_approval"`

	IsActive bool `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// VIDEO MEETINGS LOOKUP TABLES
// ==========================================

// MeetingType - Types of meetings
type MeetingType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // BOARD, COMMITTEE, TRAINING, CLIENT
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// MeetingStatus - Meeting statuses
type MeetingStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // SCHEDULED, IN_PROGRESS, COMPLETED, CANCELLED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ParticipantType - Types of participants
type ParticipantType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // INTERNAL, EXTERNAL, CLIENT, VENDOR
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ParticipantRole - Participant roles
type ParticipantRole struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // HOST, CO_HOST, PARTICIPANT, OBSERVER
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ParticipantStatus - Participant statuses
type ParticipantStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // INVITED, ACCEPTED, DECLINED, ATTENDED, ABSENT
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// RecordingType - Types of recordings
type RecordingType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // FULL, AUDIO_ONLY, SCREEN_SHARE
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// MinutesStatus - Minutes statuses
type MinutesStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // DRAFT, SUBMITTED, APPROVED, PUBLISHED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// AgendaStatus - Agenda item statuses
type AgendaStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // PENDING, DISCUSSED, DEFERRED, COMPLETED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ActionPriority - Action item priorities
type ActionPriority struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // LOW, MEDIUM, HIGH, CRITICAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ActionStatus - Action item statuses
type ActionStatus struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // OPEN, IN_PROGRESS, COMPLETED, CANCELLED
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// DOCUMENT MANAGEMENT (Zero Hardcoding)
// ==========================================

// DocumentRepository - Centralized document storage
type DocumentRepository struct {
	ID uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`

	DocumentTypeID *uuid.UUID    `gorm:"type:uuid" json:"document_type_id"`
	DocumentType   *DocumentType `gorm:"foreignKey:DocumentTypeID" json:"document_type,omitempty"`

	EntityType string    `gorm:"size:50;index" json:"entity_type"` // AUDIT, REPORT, CONTRACT
	EntityID   uuid.UUID `gorm:"type:uuid;index" json:"entity_id"`

	FileName string `gorm:"size:255;not null" json:"file_name"`
	FilePath string `gorm:"size:500;not null" json:"file_path"`
	FileSize int64  `json:"file_size"`
	MimeType string `gorm:"size:100" json:"mime_type"`

	Version    int       `gorm:"default:1" json:"version"`
	UploadedBy uuid.UUID `gorm:"type:uuid;not null" json:"uploaded_by"`
	UploadedAt time.Time `gorm:"not null;index" json:"uploaded_at"`

	IsArchived bool       `gorm:"default:false" json:"is_archived"`
	ArchivedAt *time.Time `json:"archived_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// AUDIT TRAIL (Zero Hardcoding)
// ==========================================

// AuditAction - Types of audit actions
type AuditAction struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // CREATE, UPDATE, DELETE, VIEW
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
}

// ==========================================
// USER AUTHORIZATION LIMITS (Per-Tenant-User)
// ==========================================

// PensionAuthLimitType - Lookup table for authorization limit types
const (
	PensionLimitSingleTrade  = "SINGLE_TRADE"
	PensionLimitDailyTotal   = "DAILY_TOTAL"
	PensionLimitMonthlyTotal = "MONTHLY_TOTAL"
)

type PensionAuthLimitType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"` // SINGLE_TRADE, DAILY_TOTAL, MONTHLY_TOTAL
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
}

func (PensionAuthLimitType) TableName() string {
	return "pension_auth_limit_types"
}

// PensionUserAuthorizationLimit - Per-user trading/authorization limits
type PensionUserAuthorizationLimit struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User     User      `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// Limit Type (zero hardcoding)
	LimitTypeID uuid.UUID             `gorm:"type:uuid;not null" json:"limit_type_id"`
	LimitType   *PensionAuthLimitType `gorm:"foreignKey:LimitTypeID" json:"limit_type,omitempty"`

	// What this limit applies to (optional filters)
	FundID       *uuid.UUID         `gorm:"type:uuid" json:"fund_id"` // Null = all funds
	Fund         *PensionFund       `gorm:"foreignKey:FundID" json:"fund,omitempty"`
	AssetClassID *uuid.UUID         `gorm:"type:uuid" json:"asset_class_id"` // Null = all asset classes
	AssetClass   *PensionAssetClass `gorm:"foreignKey:AssetClassID" json:"asset_class,omitempty"`

	// Limit Values
	MaxAmount  float64  `gorm:"type:numeric(18,2);not null" json:"max_amount"` // Absolute value limit
	MaxPercent *float64 `gorm:"type:numeric(5,2)" json:"max_percent"`          // Optional % of NAV

	// Approval Workflow
	RequiresApproval bool       `gorm:"default:true" json:"requires_approval"` // If exceeded, needs approval
	ApprovalRoleID   *uuid.UUID `gorm:"type:uuid" json:"approval_role_id"`     // Who can approve
	ApprovalRole     *Role      `gorm:"foreignKey:ApprovalRoleID" json:"approval_role,omitempty"`

	// Validity
	EffectiveFrom time.Time  `gorm:"not null" json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"` // Null = no expiry
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionUserAuthorizationLimit) TableName() string {
	return "pension_user_authorization_limits"
}

// PensionAuthorizationRequest - Request for approval when limit exceeded
type PensionAuthorizationRequest struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Who is requesting
	RequestedBy   uuid.UUID `gorm:"type:uuid;not null" json:"requested_by"`
	RequestedUser User      `gorm:"foreignKey:RequestedBy" json:"requested_user,omitempty"`

	// What they want to do
	TradeInstructionID *uuid.UUID               `gorm:"type:uuid" json:"trade_instruction_id"`
	TradeInstruction   *PensionTradeInstruction `gorm:"foreignKey:TradeInstructionID" json:"trade_instruction,omitempty"`
	RequestedAmount    float64                  `gorm:"type:numeric(18,2)" json:"requested_amount"`

	// Which limit was exceeded
	LimitID uuid.UUID                      `gorm:"type:uuid;not null" json:"limit_id"`
	Limit   *PensionUserAuthorizationLimit `gorm:"foreignKey:LimitID" json:"limit,omitempty"`

	// Approval Status
	Status       string     `gorm:"size:50;default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED
	ApprovedBy   *uuid.UUID `gorm:"type:uuid" json:"approved_by"`
	ApproverUser *User      `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
	ApprovedAt   *time.Time `json:"approved_at"`
	RejectedAt   *time.Time `json:"rejected_at"`
	Comments     string     `gorm:"type:text" json:"comments"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PensionAuthorizationRequest) TableName() string {
	return "pension_authorization_requests"
}
