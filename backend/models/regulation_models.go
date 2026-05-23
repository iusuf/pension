package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ==========================================
// REGULATION/POLICY MANAGEMENT MODELS
// OPA-based Policy Engine with Document Repository
// ==========================================

// RegulatoryDocument represents a regulatory document (laws, acts, guidelines)
type RegulatoryDocument struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code          string         `gorm:"uniqueIndex:idx_reg_doc_tenant_code;size:50;not null" json:"code"` // PRA_2014, PENCOM_GUIDELINE_2023
	Title         string         `gorm:"size:500;not null" json:"title"`
	Description   string         `gorm:"type:text" json:"description"`
	DocumentType  string         `gorm:"size:50;not null" json:"document_type"` // act, regulation, guideline, circular, policy
	Regulator     string         `gorm:"size:100" json:"regulator"`             // PenCom, SEC, CBN, Internal
	Jurisdiction  string         `gorm:"size:100" json:"jurisdiction"`          // Nigeria, Federal, State
	EffectiveDate time.Time      `json:"effective_date"`
	ExpiryDate    *time.Time     `json:"expiry_date"`
	Status        string         `gorm:"size:30;default:'active'" json:"status"` // draft, active, superseded, archived
	FilePath      string         `gorm:"size:500" json:"file_path"`              // Original PDF/document path
	FileFormat    string         `gorm:"size:20" json:"file_format"`             // pdf, docx, txt
	FileSize      int64          `json:"file_size"`                              // Size in bytes
	Hash          string         `gorm:"size:64;index" json:"hash"`              // MD5/SHA256 for deduplication
	ExtractedText string         `gorm:"type:text" json:"extracted_text"`        // OCR/parsed full text
	Metadata      datatypes.JSON `gorm:"type:jsonb" json:"metadata"`             // Additional metadata
	SupersededBy  *uuid.UUID     `gorm:"type:uuid" json:"superseded_by"`         // Reference to newer version
	TenantID      uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_reg_doc_tenant_code" json:"tenant_id"`
	CreatedBy     uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	UpdatedBy     *uuid.UUID     `gorm:"type:uuid" json:"updated_by"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Versions    []DocumentVersion `gorm:"foreignKey:DocumentID" json:"versions,omitempty"`
	Sections    []DocumentSection `gorm:"foreignKey:DocumentID" json:"sections,omitempty"`
	PolicyRules []PolicyRule      `gorm:"foreignKey:DocumentID" json:"policy_rules,omitempty"`
}

// DocumentVersion represents version history for regulatory documents
type DocumentVersion struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DocumentID  uuid.UUID `gorm:"type:uuid;not null;index" json:"document_id"`
	VersionNum  int       `gorm:"not null" json:"version_num"`
	ChangeNotes string    `gorm:"type:text" json:"change_notes"`
	Content     string    `gorm:"type:text" json:"content"`       // Full content at this version
	FilePath    string    `gorm:"size:500" json:"file_path"`      // File for this version
	IsActive    bool      `gorm:"default:false" json:"is_active"` // Currently active version
	CreatedBy   uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`

	// Relationships
	Document *RegulatoryDocument `gorm:"foreignKey:DocumentID" json:"document,omitempty"`
}

// DocumentSection represents parsed sections from regulatory documents
type DocumentSection struct {
	ID         uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DocumentID uuid.UUID      `gorm:"type:uuid;not null;index" json:"document_id"`
	SectionNum string         `gorm:"size:50" json:"section_num"` // "4", "4.1", "PART II", "Schedule 1"
	Title      string         `gorm:"size:500" json:"title"`
	Content    string         `gorm:"type:text" json:"content"`
	ParentID   *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id"` // For nested sections
	OrderIndex int            `gorm:"default:0" json:"order_index"`
	Level      int            `gorm:"default:1" json:"level"`     // Nesting level (1=top, 2=subsection, etc.)
	Keywords   datatypes.JSON `gorm:"type:jsonb" json:"keywords"` // Extracted keywords for search
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`

	// Relationships
	Document *RegulatoryDocument `gorm:"foreignKey:DocumentID" json:"document,omitempty"`
	Parent   *DocumentSection    `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []DocumentSection   `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// PolicyRule represents a business rule derived from regulations
type PolicyRule struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code          string         `gorm:"uniqueIndex:idx_policy_tenant_code;size:100;not null" json:"code"` // MIN_CONTRIBUTION_RATE, MAX_EQUITY_ALLOCATION
	Name          string         `gorm:"size:200;not null" json:"name"`
	Description   string         `gorm:"type:text" json:"description"`
	Category      string         `gorm:"size:50" json:"category"`                 // contribution, investment, benefit, reporting
	RuleType      string         `gorm:"size:50" json:"rule_type"`                // validation, calculation, threshold, constraint
	DocumentID    *uuid.UUID     `gorm:"type:uuid;index" json:"document_id"`      // Source regulation
	SectionRef    string         `gorm:"size:100" json:"section_ref"`             // "Section 4(1)", "Part XII Clause 85"
	RegoPolicy    string         `gorm:"type:text" json:"rego_policy"`            // The Rego policy code
	InputSchema   datatypes.JSON `gorm:"type:jsonb" json:"input_schema"`          // Expected input structure (JSON Schema)
	OutputSchema  datatypes.JSON `gorm:"type:jsonb" json:"output_schema"`         // Expected output structure
	Severity      string         `gorm:"size:20;default:'error'" json:"severity"` // error, warning, info
	IsActive      bool           `gorm:"default:true" json:"is_active"`
	EffectiveFrom time.Time      `json:"effective_from"`
	EffectiveTo   *time.Time     `json:"effective_to"`
	Version       int            `gorm:"default:1" json:"version"`
	TenantID      uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_policy_tenant_code" json:"tenant_id"`
	CreatedBy     uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	UpdatedBy     *uuid.UUID     `gorm:"type:uuid" json:"updated_by"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Document *RegulatoryDocument `gorm:"foreignKey:DocumentID" json:"document,omitempty"`
}

// PolicyBundle represents a collection of related policies
type PolicyBundle struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex:idx_bundle_tenant_code;size:100;not null" json:"code"`
	Name        string    `gorm:"size:200;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_bundle_tenant_code" json:"tenant_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships - Many-to-Many with PolicyRule via PolicyBundleRule
	Rules []PolicyRule `gorm:"many2many:policy_bundle_rules;" json:"rules,omitempty"`
}

// PolicyBundleRule is the join table for PolicyBundle and PolicyRule
type PolicyBundleRule struct {
	BundleID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"bundle_id"`
	PolicyID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"policy_id"`
	OrderIndex int       `gorm:"default:0" json:"order_index"`
	CreatedAt  time.Time `json:"created_at"`
}

// PolicyDecisionLog represents an audit trail for policy evaluations
type PolicyDecisionLog struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PolicyRuleID uuid.UUID      `gorm:"type:uuid;not null;index" json:"policy_rule_id"`
	BundleID     *uuid.UUID     `gorm:"type:uuid;index" json:"bundle_id"`
	Input        datatypes.JSON `gorm:"type:jsonb" json:"input"`
	Decision     bool           `gorm:"not null" json:"decision"`     // allow=true, deny=false
	DecisionType string         `gorm:"size:30" json:"decision_type"` // allow, deny, partial
	Reason       string         `gorm:"type:text" json:"reason"`
	Violations   datatypes.JSON `gorm:"type:jsonb" json:"violations"` // List of violations if denied
	Details      datatypes.JSON `gorm:"type:jsonb" json:"details"`    // Additional decision details
	DurationMs   int64          `json:"duration_ms"`                  // Evaluation time
	UserID       *uuid.UUID     `gorm:"type:uuid;index" json:"user_id"`
	EntityType   string         `gorm:"size:50;index" json:"entity_type"` // contribution, member, fund, investment
	EntityID     *uuid.UUID     `gorm:"type:uuid;index" json:"entity_id"`
	RequestID    string         `gorm:"size:100" json:"request_id"` // For correlation
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	CreatedAt    time.Time      `gorm:"index" json:"created_at"`

	// Relationships
	PolicyRule *PolicyRule `gorm:"foreignKey:PolicyRuleID" json:"policy_rule,omitempty"`
}

// ComplianceViolation represents a specific compliance violation
type ComplianceViolation struct {
	ID              uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DecisionLogID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"decision_log_id"`
	PolicyRuleID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"policy_rule_id"`
	ViolationType   string     `gorm:"size:50" json:"violation_type"` // threshold_exceeded, missing_data, invalid_value
	Message         string     `gorm:"type:text" json:"message"`
	Field           string     `gorm:"size:100" json:"field"` // Which field caused violation
	ExpectedValue   string     `gorm:"size:200" json:"expected_value"`
	ActualValue     string     `gorm:"size:200" json:"actual_value"`
	Severity        string     `gorm:"size:20" json:"severity"`      // error, warning, info
	DocumentRef     string     `gorm:"size:200" json:"document_ref"` // "PRA 2014 Section 4(1)"
	IsResolved      bool       `gorm:"default:false" json:"is_resolved"`
	ResolvedBy      *uuid.UUID `gorm:"type:uuid" json:"resolved_by"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	ResolutionNotes string     `gorm:"type:text" json:"resolution_notes"`
	CreatedAt       time.Time  `json:"created_at"`

	// Relationships
	DecisionLog *PolicyDecisionLog `gorm:"foreignKey:DecisionLogID" json:"decision_log,omitempty"`
	PolicyRule  *PolicyRule        `gorm:"foreignKey:PolicyRuleID" json:"policy_rule,omitempty"`
}

// ContributionBatch represents a batch of pension contributions for processing
type ContributionBatch struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null" json:"tenant_id"`
	Status      string         `gorm:"size:20" json:"status"` // pending, validated, rejected, processed
	SubmittedBy uuid.UUID      `gorm:"type:uuid" json:"submitted_by"`
	SubmittedAt time.Time      `json:"submitted_at"`
	Items       datatypes.JSON `json:"items"` // Array of ContributionPayload
	Violations  datatypes.JSON `json:"violations"`
}

// ==========================================
// GORM HOOKS
// ==========================================

func (r *RegulatoryDocument) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (v *DocumentVersion) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

func (s *DocumentSection) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (p *PolicyRule) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (b *PolicyBundle) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

func (d *PolicyDecisionLog) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

func (v *ComplianceViolation) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

// ==========================================
// TABLE NAMES
// ==========================================

func (RegulatoryDocument) TableName() string {
	return "regulatory_documents"
}

func (DocumentVersion) TableName() string {
	return "document_versions"
}

func (DocumentSection) TableName() string {
	return "document_sections"
}

func (PolicyRule) TableName() string {
	return "policy_rules"
}

func (PolicyBundle) TableName() string {
	return "policy_bundles"
}

func (PolicyBundleRule) TableName() string {
	return "policy_bundle_rules"
}

func (PolicyDecisionLog) TableName() string {
	return "policy_decision_logs"
}

func (ComplianceViolation) TableName() string {
	return "compliance_violations"
}

// ==========================================
// OPA / Policy Structures
// ==========================================

// PolicyDecision represents the result of a policy evaluation
type PolicyDecision struct {
	RuleCode   string                 `json:"rule_code"`
	Allowed    bool                   `json:"allowed"`
	Violations []PolicyViolation      `json:"violations,omitempty"`
	Warnings   []PolicyViolation      `json:"warnings,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
	DurationMs int64                  `json:"duration_ms"`
}

// PolicyViolation represents a specific policy violation
type PolicyViolation struct {
	RuleCode      string `json:"rule_code"`
	Message       string `json:"message"`
	Field         string `json:"field,omitempty"`
	ExpectedValue string `json:"expected_value,omitempty"`
	ActualValue   string `json:"actual_value,omitempty"`
	Severity      string `json:"severity"` // error, warning, info
	DocumentRef   string `json:"document_ref,omitempty"`
}

// OPAComplianceRequest represents a request to check compliance via OPA
type OPAComplianceRequest struct {
	EntityType string                 `json:"entity_type"` // contribution, investment, member
	EntityID   uuid.UUID              `json:"entity_id"`
	Data       map[string]interface{} `json:"data"`
	RuleCodes  []string               `json:"rule_codes,omitempty"` // Optional: check specific rules only
}

// OPAComplianceResult represents the result of an OPA compliance check
type OPAComplianceResult struct {
	IsCompliant bool                 `json:"is_compliant"`
	Decisions   []PolicyDecision     `json:"decisions"`
	Summary     OPAComplianceSummary `json:"summary"`
}

// OPAComplianceSummary summarizes OPA compliance check results
type OPAComplianceSummary struct {
	TotalRules   int `json:"total_rules"`
	PassedRules  int `json:"passed_rules"`
	FailedRules  int `json:"failed_rules"`
	WarningRules int `json:"warning_rules"`
}
