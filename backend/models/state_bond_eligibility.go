package models

import (
	"time"

	"github.com/google/uuid"
)

// Government Bond Issuer Types
const (
	IssuerTypeFG    = "FG"    // Federal Government
	IssuerTypeState = "STATE" // State Government
)

// GovernmentBondIssuer tracks a government entity's eligibility for pension fund investment
// State requirements per PENCOM Circular PENCOM/CIR/PSP/12/02 (30 November 2012)
// FG bonds are always eligible as sovereign securities
type GovernmentBondIssuer struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID   *uuid.UUID `gorm:"type:uuid;index" json:"tenant_id"`
	IssuerType string     `gorm:"size:20;not null;index" json:"issuer_type"` // FG or STATE
	IssuerName string     `gorm:"size:100;not null" json:"issuer_name"`      // e.g., "Federal Republic of Nigeria", "Lagos State"
	IssuerCode string     `gorm:"size:10;uniqueIndex" json:"issuer_code"`    // e.g., "FGN", "LA"

	// === STATE-SPECIFIC REQUIREMENTS (per PENCOM/CIR/PSP/12/02) ===
	// These only apply when IssuerType = "STATE"

	// Requirement 1: CPS Law Enacted
	CPSLawEnacted bool       `gorm:"default:false" json:"cps_law_enacted"`
	CPSLawDate    *time.Time `json:"cps_law_date,omitempty"`
	CPSLawRef     string     `gorm:"size:200" json:"cps_law_ref"`

	// Requirement 2: Pension Bureaus Established
	StatePensionBureauEstablished bool `gorm:"default:false" json:"state_pension_bureau_established"`
	LGPensionBureauEstablished    bool `gorm:"default:false" json:"lg_pension_bureau_established"`

	// Requirement 3: RSA Accounts Opened
	RSAAccountsOpened bool `gorm:"default:false" json:"rsa_accounts_opened"`
	RSACoveredCount   int  `json:"rsa_covered_count"`

	// Requirement 4: 6-Month Contribution History
	ContributionMonths     int        `gorm:"default:0" json:"contribution_months"`
	FirstContributionDate  *time.Time `json:"first_contribution_date,omitempty"`
	LatestContributionDate *time.Time `json:"latest_contribution_date,omitempty"`

	// Requirement 5: Group Life Insurance
	GroupLifeCoveragePct     float64 `gorm:"type:numeric(10,2);default:0" json:"group_life_coverage_pct"`
	GroupLifeInsurer         string  `gorm:"size:200" json:"group_life_insurer"`
	GroupLifeNAICOMApproved  bool    `gorm:"default:false" json:"group_life_naicom_approved"`
	GroupLifePENCOMCertified bool    `gorm:"default:false" json:"group_life_pencom_certified"`
	GroupLifePolicyRef       string  `gorm:"size:100" json:"group_life_policy_ref"`

	// Requirement 6: RBBF Funded
	RBBFFunded      bool   `gorm:"default:false" json:"rbbf_funded"`
	RBBFInstitution string `gorm:"size:200" json:"rbbf_institution"`

	// Requirement 7: ISPO Executed
	ISPOExecuted bool       `gorm:"default:false" json:"ispo_executed"`
	ISPODate     *time.Time `json:"ispo_date,omitempty"`
	ISPORef      string     `gorm:"size:100" json:"ispo_ref"`

	// === FG-SPECIFIC DATA ===
	// FG bonds are sovereign and always eligible, but we track the bond programs
	BondPrograms string `gorm:"type:text" json:"bond_programs,omitempty"` // e.g., "FGN Bonds, Treasury Bills, Savings Bonds"

	// === ELIGIBILITY STATUS ===
	IsEligible            bool       `gorm:"default:false;index" json:"is_eligible"`
	EligibilityVerifiedAt *time.Time `json:"eligibility_verified_at,omitempty"`
	VerifiedBy            *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`

	// === INVESTMENT LIMITS ===
	MaxSingleIssuePercent    float64 `gorm:"type:numeric(10,4);default:0" json:"max_single_issue_percent"`    // Max % of NAV in single issue
	MaxIssuerExposurePercent float64 `gorm:"type:numeric(10,4);default:0" json:"max_issuer_exposure_percent"` // Max total issuer exposure
	MaxTenorYears            int     `gorm:"default:0" json:"max_tenor_years"`                                // Max bond tenor allowed

	// Regulatory Reference
	CircularRef string `gorm:"size:100" json:"circular_ref"`
	Notes       string `gorm:"type:text" json:"notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (GovernmentBondIssuer) TableName() string {
	return "government_bond_issuers"
}

// CheckEligibility computes whether issuer is eligible for pension investment
func (g *GovernmentBondIssuer) CheckEligibility() bool {
	// FG is always eligible (sovereign)
	if g.IssuerType == IssuerTypeFG {
		return true
	}

	// STATE: Check all 7 requirements per PENCOM/CIR/PSP/12/02
	if g.IssuerType == IssuerTypeState {
		if !g.CPSLawEnacted {
			return false
		}
		if !g.StatePensionBureauEstablished || !g.LGPensionBureauEstablished {
			return false
		}
		if !g.RSAAccountsOpened {
			return false
		}
		if g.ContributionMonths < 6 {
			return false
		}
		if g.GroupLifeCoveragePct < 300.0 || !g.GroupLifeNAICOMApproved || !g.GroupLifePENCOMCertified {
			return false
		}
		if !g.RBBFFunded {
			return false
		}
		if !g.ISPOExecuted {
			return false
		}
		return true
	}

	return false
}

// StateBondEligibilityRequirement represents the 7 requirements as database-driven config
type StateBondEligibilityRequirement struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:200;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	AppliesTo   string    `gorm:"size:20;default:'STATE'" json:"applies_to"` // FG or STATE
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CircularRef string    `gorm:"size:100" json:"circular_ref"`
	CreatedAt   time.Time `json:"created_at"`
}

func (StateBondEligibilityRequirement) TableName() string {
	return "state_bond_eligibility_requirements"
}
