package models

import (
	"time"

	"github.com/google/uuid"
)

// ==========================================
// PART XII GAP CLOSURE MODELS
// SEC Rating Agencies, Listing Verification,
// Related Party Relationships, PenCom Circulars
// ==========================================

// SECRatingAgency tracks SEC-registered rating companies (Section 90.2)
type SECRatingAgency struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Agency Details
	AgencyCode   string `gorm:"size:20;uniqueIndex" json:"agency_code"` // e.g., "AGUSTO", "GCR", "FITCH"
	AgencyName   string `gorm:"size:200;not null" json:"agency_name"`
	SECRegNumber string `gorm:"size:50;not null" json:"sec_reg_number"` // SEC registration
	ISARegNumber string `gorm:"size:50" json:"isa_reg_number"`          // ISA registration

	// Contact
	Website string `gorm:"size:200" json:"website"`
	Phone   string `gorm:"size:50" json:"phone"`
	Email   string `gorm:"size:100" json:"email"`

	// Address Normalization (Gap Closure)
	Address          string          `gorm:"type:text" json:"address"` // Full text backup
	StreetID         *uuid.UUID      `gorm:"type:uuid;index" json:"street_id,omitempty"`
	Street           *Street         `gorm:"foreignKey:StreetID" json:"street,omitempty"`
	BuildingNumberID *uuid.UUID      `gorm:"type:uuid;index" json:"building_number_id,omitempty"`
	BuildingNumber   *BuildingNumber `gorm:"foreignKey:BuildingNumberID" json:"building_number,omitempty"`

	// License Status
	LicenseDate   time.Time `json:"license_date"`
	LicenseExpiry time.Time `json:"license_expiry"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`

	// Supported Rating Types
	SupportsCredit    bool `gorm:"default:true" json:"supports_credit"`
	SupportsEquity    bool `gorm:"default:false" json:"supports_equity"`
	SupportsFund      bool `gorm:"default:false" json:"supports_fund"`
	SupportsInsurance bool `gorm:"default:false" json:"supports_insurance"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for SECRatingAgency
func (SECRatingAgency) TableName() string {
	return "sec_rating_agencies"
}

// IsLicenseValid checks if the agency license is currently valid
func (a *SECRatingAgency) IsLicenseValid() bool {
	return a.IsActive && time.Now().Before(a.LicenseExpiry)
}

// ==========================================
// LISTING VERIFICATION (Section 86 c,d,f)
// ==========================================

// ExchangeListing tracks securities listings on registered exchanges
type ExchangeListing struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`

	// Exchange Details
	ExchangeCode  string `gorm:"size:20;not null" json:"exchange_code"` // NGX, NASD, FMDQ
	ExchangeName  string `gorm:"size:100" json:"exchange_name"`
	ISARegistered bool   `gorm:"default:true" json:"isa_registered"` // Registered under ISA

	// Listing Details
	Symbol        string     `gorm:"size:20" json:"symbol"`
	ListingDate   time.Time  `json:"listing_date"`
	DelistingDate *time.Time `json:"delisting_date,omitempty"`
	ListingType   string     `gorm:"size:30" json:"listing_type"`   // FULL, QUOTATION, ALP
	MarketSegment string     `gorm:"size:50" json:"market_segment"` // MAIN_BOARD, PREMIUM, GROWTH

	// Status
	IsListed    bool `gorm:"default:true" json:"is_listed"`
	IsSuspended bool `gorm:"default:false" json:"is_suspended"`

	// Verification
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	VerifiedBy         *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`
	VerificationSource string     `gorm:"size:100" json:"verification_source"` // API, MANUAL, IMPORT

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for ExchangeListing
func (ExchangeListing) TableName() string {
	return "exchange_listings"
}

// RegisteredExchange tracks exchanges registered under ISA
type RegisteredExchange struct {
	ID uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`

	ExchangeCode string `gorm:"size:20;uniqueIndex" json:"exchange_code"`
	ExchangeName string `gorm:"size:100;not null" json:"exchange_name"`
	Country      string `gorm:"size:50" json:"country"`

	// ISA Registration
	ISARegNumber string     `gorm:"size:50" json:"isa_reg_number"`
	ISARegDate   time.Time  `json:"isa_reg_date"`
	ISARegExpiry *time.Time `json:"isa_reg_expiry,omitempty"`

	// Type
	ExchangeType string `gorm:"size:30" json:"exchange_type"` // STOCK, DEBT, COMMODITY, OTC

	// Status
	IsActive bool `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for RegisteredExchange
func (RegisteredExchange) TableName() string {
	return "registered_exchanges"
}

// ==========================================
// RELATED PARTY RELATIONSHIPS (Section 88-89)
// ==========================================

// RelatedPartyRelationship tracks family/business relationships
type RelatedPartyRelationship struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Parties
	PersonID   uuid.UUID `gorm:"type:uuid;not null;index" json:"person_id"`
	PersonName string    `gorm:"size:200" json:"person_name"`
	PersonType string    `gorm:"size:30" json:"person_type"` // INDIVIDUAL, COMPANY, TRUST

	RelatedToID   uuid.UUID `gorm:"type:uuid;not null;index" json:"related_to_id"`
	RelatedToName string    `gorm:"size:200" json:"related_to_name"`
	RelatedToType string    `gorm:"size:30" json:"related_to_type"`

	// Relationship
	RelationType   string `gorm:"size:30;not null" json:"relation_type"` // SPOUSE, DIRECTOR, SHAREHOLDER, EMPLOYEE, AFFILIATE
	RelationDetail string `gorm:"size:100" json:"relation_detail"`       // Additional context

	// Ownership (for SHAREHOLDER type)
	OwnershipPct float64 `gorm:"type:numeric(5,2)" json:"ownership_pct"`
	IsController bool    `json:"is_controller"` // Control without majority

	// Validity
	EffectiveFrom time.Time  `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`

	// Source
	SourceDocument string     `gorm:"size:200" json:"source_document"` // CAC filings, marriage certificate, etc.
	VerifiedAt     *time.Time `json:"verified_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for RelatedPartyRelationship
func (RelatedPartyRelationship) TableName() string {
	return "related_party_relationships"
}

// Relationship type constants
const (
	RelationSpouse      = "SPOUSE"
	RelationDirector    = "DIRECTOR"
	RelationShareholder = "SHAREHOLDER"
	RelationEmployee    = "EMPLOYEE"
	RelationAffiliate   = "AFFILIATE"
	RelationSubsidiary  = "SUBSIDIARY"
	RelationAssociate   = "ASSOCIATE"
	RelationParent      = "PARENT"
	RelationChild       = "CHILD"
	RelationSibling     = "SIBLING"
)

// ==========================================
// PENCOM CIRCULARS (Section 90.1)
// ==========================================

// PenComCircular tracks regulatory circulars and guidelines
type PenComCircular struct {
	ID uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`

	// Reference
	CircularRef string `gorm:"size:50;uniqueIndex" json:"circular_ref"` // e.g., "PEN.COM/CIRC/2024/001"
	Title       string `gorm:"size:200;not null" json:"title"`
	Subject     string `gorm:"type:text" json:"subject"`

	// Classification
	CircularType string `gorm:"size:30" json:"circular_type"` // GUIDELINE, REGULATION, DIRECTIVE, NOTICE
	Category     string `gorm:"size:50" json:"category"`      // INVESTMENT, COMPLIANCE, REPORTING, etc.

	// Dates
	IssueDate     time.Time  `json:"issue_date"`
	EffectiveDate time.Time  `json:"effective_date"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`

	// Content
	DocumentPath string `gorm:"size:500" json:"document_path"` // Path to PDF
	Summary      string `gorm:"type:text" json:"summary"`

	// Impact on System
	RequiresOPAUpdate bool   `json:"requires_opa_update"`
	OPAPolicyFile     string `gorm:"size:100" json:"opa_policy_file,omitempty"`

	// Status
	IsActive   bool `gorm:"default:true" json:"is_active"`
	IsComplied bool `gorm:"default:false" json:"is_complied"` // System updated for this

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PenComCircular
func (PenComCircular) TableName() string {
	return "pencom_circulars"
}

// ==========================================
// OFFSHORE APPROVAL TRACKING (Section 87.2)
// ==========================================

// OffshoreApproval tracks presidential/commission approvals for offshore limits
type OffshoreApproval struct {
	ID       uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	// Fund Type
	FundType string `gorm:"size:20;not null" json:"fund_type"` // FUND_I, FUND_II, etc.

	// Limit Details
	PreviousLimit float64 `gorm:"type:numeric(5,2)" json:"previous_limit"`
	ApprovedLimit float64 `gorm:"type:numeric(5,2);not null" json:"approved_limit"`

	// Approval Chain
	PenComRecommendRef  string     `gorm:"size:100" json:"pencom_recommend_ref"`
	PenComRecommendDate *time.Time `json:"pencom_recommend_date,omitempty"`

	PresidentialRef  string     `gorm:"size:100" json:"presidential_ref"`
	PresidentialDate *time.Time `json:"presidential_date,omitempty"`

	CBNForexRef  string     `gorm:"size:100" json:"cbn_forex_ref"`
	CBNForexDate *time.Time `json:"cbn_forex_date,omitempty"`

	// Validity
	EffectiveFrom time.Time  `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`

	// Status
	Status string `gorm:"size:20" json:"status"` // PENDING, APPROVED, REJECTED, SUPERSEDED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for OffshoreApproval
func (OffshoreApproval) TableName() string {
	return "offshore_approvals"
}

// ==========================================
// BENEFICIARY FORFEITURE (Section 91)
// ==========================================

// PenaltyDistribution tracks forfeited profit distribution to beneficiaries
type PenaltyDistribution struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PenaltyID uuid.UUID `gorm:"type:uuid;not null;index" json:"penalty_id"`

	// Forfeiture Details
	TotalForfeiture   float64   `gorm:"type:numeric(18,2)" json:"total_forfeiture"`
	DistributionDate  time.Time `json:"distribution_date"`
	DistributionBasis string    `gorm:"size:30" json:"distribution_basis"` // PRO_RATA, EQUAL

	// Fund Details
	FundID        uuid.UUID `gorm:"type:uuid;not null" json:"fund_id"`
	TotalUnits    float64   `gorm:"type:numeric(18,4)" json:"total_units"`
	AmountPerUnit float64   `gorm:"type:numeric(18,10)" json:"amount_per_unit"`

	// Status
	Status string `gorm:"size:20" json:"status"` // CALCULATED, DISTRIBUTED, NOTIFIED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for PenaltyDistribution
func (PenaltyDistribution) TableName() string {
	return "penalty_distributions"
}

// BeneficiaryShare tracks individual beneficiary's share of forfeiture
type BeneficiaryShare struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DistributionID uuid.UUID `gorm:"type:uuid;not null;index" json:"distribution_id"`
	ContributorID  uuid.UUID `gorm:"type:uuid;not null;index" json:"contributor_id"`
	RSAAccountID   uuid.UUID `gorm:"type:uuid;not null" json:"rsa_account_id"`

	// Share Calculation
	Units       float64 `gorm:"type:numeric(18,4)" json:"units"`
	ShareAmount float64 `gorm:"type:numeric(18,2)" json:"share_amount"`

	// Credit Status
	CreditedAt *time.Time `json:"credited_at,omitempty"`
	Notified   bool       `gorm:"default:false" json:"notified"`
	NotifiedAt *time.Time `json:"notified_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName for BeneficiaryShare
func (BeneficiaryShare) TableName() string {
	return "beneficiary_shares"
}
