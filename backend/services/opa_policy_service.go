package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// OPAPolicyService handles policy evaluation using Open Policy Agent
type OPAPolicyService struct {
	db           *gorm.DB
	policyCache  map[string]*rego.PreparedEvalQuery
	cacheMutex   sync.RWMutex
	compiler     *ast.Compiler
	lastRefresh  time.Time
	refreshMutex sync.Mutex
}

// OPAComplianceSummary was moved to models

// NewOPAPolicyService creates a new OPA policy service
func NewOPAPolicyService(db *gorm.DB) *OPAPolicyService {
	return &OPAPolicyService{
		db:          db,
		policyCache: make(map[string]*rego.PreparedEvalQuery),
	}
}

// LoadPolicies loads all active policies from the database and compiles them
func (s *OPAPolicyService) LoadPolicies(ctx context.Context, tenantID uuid.UUID) error {
	s.refreshMutex.Lock()
	defer s.refreshMutex.Unlock()

	var policies []models.PolicyRule
	if err := s.db.Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to > ?", time.Now()).
		Find(&policies).Error; err != nil {
		return fmt.Errorf("failed to load policies: %w", err)
	}

	// Build modules map for OPA compiler
	modules := make(map[string]*ast.Module)
	for _, policy := range policies {
		if policy.RegoPolicy == "" {
			continue
		}

		moduleName := fmt.Sprintf("policy/%s.rego", policy.Code)
		module, err := ast.ParseModule(moduleName, policy.RegoPolicy)
		if err != nil {
			log.Printf("Failed to parse policy %s: %v", policy.Code, err)
			continue
		}
		modules[moduleName] = module
	}

	// Compile all modules together
	compiler := ast.NewCompiler()
	compiler.Compile(modules)
	if compiler.Failed() {
		return fmt.Errorf("failed to compile policies: %v", compiler.Errors)
	}

	s.compiler = compiler
	s.lastRefresh = time.Now()

	// Clear and rebuild cache
	s.cacheMutex.Lock()
	s.policyCache = make(map[string]*rego.PreparedEvalQuery)
	s.cacheMutex.Unlock()

	log.Printf("Loaded %d policies for tenant %s", len(policies), tenantID)
	return nil
}

// EvaluatePolicy evaluates a single policy rule against input data
func (s *OPAPolicyService) EvaluatePolicy(ctx context.Context, ruleCode string, input map[string]interface{}, tenantID uuid.UUID) (*models.PolicyDecision, error) {
	startTime := time.Now()

	// Get policy rule from database
	var rule models.PolicyRule
	if err := s.db.Where("code = ? AND tenant_id = ? AND is_active = ?", ruleCode, tenantID, true).
		First(&rule).Error; err != nil {
		return nil, fmt.Errorf("policy rule not found: %s", ruleCode)
	}

	// Parse and prepare the query if not cached
	query, err := s.getPreparedQuery(rule)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare policy: %w", err)
	}

	// Evaluate the policy
	results, err := query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return nil, fmt.Errorf("policy evaluation failed: %w", err)
	}

	// Parse results
	decision := s.parseEvalResults(results, rule)
	decision.DurationMs = time.Since(startTime).Milliseconds()

	// Log the decision
	if err := s.logDecision(ctx, rule, input, decision, tenantID, nil, "", nil); err != nil {
		log.Printf("Failed to log policy decision: %v", err)
	}

	return decision, nil
}

// CheckCompliance runs multiple policy checks against an entity
func (s *OPAPolicyService) CheckCompliance(ctx context.Context, req models.OPAComplianceRequest, tenantID uuid.UUID) (*models.OPAComplianceResult, error) {
	// Get applicable rules
	query := s.db.Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to > ?", time.Now())

	// Filter by specific rule codes if provided
	if len(req.RuleCodes) > 0 {
		query = query.Where("code IN ?", req.RuleCodes)
	}

	// Filter by category matching entity type
	query = query.Where("category = ? OR category = ?", req.EntityType, "general")

	var rules []models.PolicyRule
	if err := query.Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to load rules: %w", err)
	}

	result := &models.OPAComplianceResult{
		IsCompliant: true,
		Decisions:   make([]models.PolicyDecision, 0, len(rules)),
		Summary: models.OPAComplianceSummary{
			TotalRules: len(rules),
		},
	}

	// Evaluate each rule
	for _, rule := range rules {
		decision, err := s.EvaluatePolicy(ctx, rule.Code, req.Data, tenantID)
		if err != nil {
			log.Printf("Error evaluating rule %s: %v", rule.Code, err)
			continue
		}

		result.Decisions = append(result.Decisions, *decision)

		if decision.Allowed {
			result.Summary.PassedRules++
		} else {
			result.IsCompliant = false
			if len(decision.Violations) > 0 {
				result.Summary.FailedRules++
			}
		}
		if len(decision.Warnings) > 0 {
			result.Summary.WarningRules++
		}
	}

	return result, nil
}

// ValidateContribution checks if a contribution data map meets regulatory requirements
// Use this with a map containing: employer_rate, employee_rate, voluntary_amount, total_contribution
func (s *OPAPolicyService) ValidateContribution(ctx context.Context, entityID uuid.UUID, data map[string]interface{}, tenantID uuid.UUID) (*models.OPAComplianceResult, error) {
	req := models.OPAComplianceRequest{
		EntityType: "contribution",
		EntityID:   entityID,
		Data:       data,
	}
	return s.CheckCompliance(ctx, req, tenantID)
}

// ValidateInvestment checks if an investment data map meets asset allocation limits
// Use this with a map containing: asset_class, allocation_pct, market_value
func (s *OPAPolicyService) ValidateInvestment(ctx context.Context, entityID uuid.UUID, data map[string]interface{}, tenantID uuid.UUID) (*models.OPAComplianceResult, error) {
	req := models.OPAComplianceRequest{
		EntityType: "investment",
		EntityID:   entityID,
		Data:       data,
	}
	return s.CheckCompliance(ctx, req, tenantID)
}

// CreatePolicyRule creates a new policy rule
func (s *OPAPolicyService) CreatePolicyRule(ctx context.Context, rule *models.PolicyRule) error {
	// Validate Rego syntax
	if rule.RegoPolicy != "" {
		moduleName := fmt.Sprintf("policy/%s.rego", rule.Code)
		_, err := ast.ParseModule(moduleName, rule.RegoPolicy)
		if err != nil {
			return fmt.Errorf("invalid Rego policy syntax: %w", err)
		}
	}

	if err := s.db.Create(rule).Error; err != nil {
		return err
	}

	// Invalidate cache
	s.cacheMutex.Lock()
	delete(s.policyCache, rule.Code)
	s.cacheMutex.Unlock()

	return nil
}

// UpdatePolicyRule updates an existing policy rule
func (s *OPAPolicyService) UpdatePolicyRule(ctx context.Context, ruleID uuid.UUID, updates map[string]interface{}) error {
	// If updating Rego, validate syntax
	if regoPolicy, ok := updates["rego_policy"].(string); ok && regoPolicy != "" {
		_, err := ast.ParseModule("validation.rego", regoPolicy)
		if err != nil {
			return fmt.Errorf("invalid Rego policy syntax: %w", err)
		}
	}

	var rule models.PolicyRule
	if err := s.db.First(&rule, ruleID).Error; err != nil {
		return err
	}

	// Increment version
	updates["version"] = rule.Version + 1

	if err := s.db.Model(&rule).Updates(updates).Error; err != nil {
		return err
	}

	// Invalidate cache
	s.cacheMutex.Lock()
	delete(s.policyCache, rule.Code)
	s.cacheMutex.Unlock()

	return nil
}

// TestPolicy tests a policy against sample input without logging
func (s *OPAPolicyService) TestPolicy(ctx context.Context, regoPolicy string, input map[string]interface{}) (*models.PolicyDecision, error) {
	startTime := time.Now()

	// Parse the policy
	module, err := ast.ParseModule("test.rego", regoPolicy)
	if err != nil {
		return nil, fmt.Errorf("invalid Rego syntax: %w", err)
	}

	// Compile
	compiler := ast.NewCompiler()
	compiler.Compile(map[string]*ast.Module{"test.rego": module})
	if compiler.Failed() {
		return nil, fmt.Errorf("compilation failed: %v", compiler.Errors)
	}

	// Prepare query - look for common decision paths
	r := rego.New(
		rego.Query("data.test"),
		rego.Compiler(compiler),
		rego.Input(input),
	)

	results, err := r.Eval(ctx)
	if err != nil {
		return nil, fmt.Errorf("evaluation failed: %w", err)
	}

	decision := &models.PolicyDecision{
		Allowed:    true,
		Details:    make(map[string]interface{}),
		DurationMs: time.Since(startTime).Milliseconds(),
	}

	// Parse results
	for _, result := range results {
		for _, expr := range result.Expressions {
			if data, ok := expr.Value.(map[string]interface{}); ok {
				// Check for violations
				if violations, ok := data["violation"]; ok {
					decision.Allowed = false
					if msgs, ok := violations.([]interface{}); ok {
						for _, msg := range msgs {
							decision.Violations = append(decision.Violations, models.PolicyViolation{
								Message:  fmt.Sprintf("%v", msg),
								Severity: "error",
							})
						}
					}
				}
				// Check for allow/deny
				if allow, ok := data["allow"].(bool); ok {
					decision.Allowed = allow
				}
				// Store all data in details
				decision.Details = data
			}
		}
	}

	return decision, nil
}

// GetPolicyRules returns all policy rules for a tenant
func (s *OPAPolicyService) GetPolicyRules(ctx context.Context, tenantID uuid.UUID, category string, activeOnly bool) ([]models.PolicyRule, error) {
	query := s.db.Where("tenant_id = ?", tenantID)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if activeOnly {
		query = query.Where("is_active = ?", true)
	}

	var rules []models.PolicyRule
	if err := query.Order("category, name").Find(&rules).Error; err != nil {
		return nil, err
	}

	return rules, nil
}

// GetDecisionLogs returns policy decision audit logs
func (s *OPAPolicyService) GetDecisionLogs(ctx context.Context, tenantID uuid.UUID, entityType string, limit int) ([]models.PolicyDecisionLog, error) {
	query := s.db.Where("tenant_id = ?", tenantID).
		Preload("PolicyRule").
		Order("created_at DESC")

	if entityType != "" {
		query = query.Where("entity_type = ?", entityType)
	}

	if limit > 0 {
		query = query.Limit(limit)
	}

	var logs []models.PolicyDecisionLog
	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// Helper functions

func (s *OPAPolicyService) getPreparedQuery(rule models.PolicyRule) (*rego.PreparedEvalQuery, error) {
	s.cacheMutex.RLock()
	if cached, ok := s.policyCache[rule.Code]; ok {
		s.cacheMutex.RUnlock()
		return cached, nil
	}
	s.cacheMutex.RUnlock()

	// Parse and compile
	moduleName := fmt.Sprintf("policy/%s.rego", rule.Code)
	module, err := ast.ParseModule(moduleName, rule.RegoPolicy)
	if err != nil {
		return nil, err
	}

	compiler := ast.NewCompiler()
	compiler.Compile(map[string]*ast.Module{moduleName: module})
	if compiler.Failed() {
		return nil, fmt.Errorf("compilation failed: %v", compiler.Errors)
	}

	// Prepare query
	packagePath := module.Package.Path.String()
	// Fix: module.Package.Path.String() includes "data." prefix already
	r := rego.New(
		rego.Query(packagePath),
		rego.Compiler(compiler),
	)

	query, err := r.PrepareForEval(context.Background())
	if err != nil {
		return nil, err
	}

	// Cache
	s.cacheMutex.Lock()
	s.policyCache[rule.Code] = &query
	s.cacheMutex.Unlock()

	return &query, nil
}

func (s *OPAPolicyService) parseEvalResults(results rego.ResultSet, rule models.PolicyRule) *models.PolicyDecision {
	decision := &models.PolicyDecision{
		RuleCode: rule.Code,
		Allowed:  true,
		Details:  make(map[string]interface{}),
	}

	for _, result := range results {
		for _, expr := range result.Expressions {
			if data, ok := expr.Value.(map[string]interface{}); ok {
				// Look for standard Rego patterns
				if violations, ok := data["violation"]; ok {
					decision.Allowed = false
					if msgs, ok := violations.([]interface{}); ok {
						for _, msg := range msgs {
							decision.Violations = append(decision.Violations, models.PolicyViolation{
								RuleCode:    rule.Code,
								Message:     fmt.Sprintf("%v", msg),
								Severity:    rule.Severity,
								DocumentRef: rule.SectionRef,
							})
						}
					}
				}

				if warnings, ok := data["warning"]; ok {
					if msgs, ok := warnings.([]interface{}); ok {
						for _, msg := range msgs {
							decision.Warnings = append(decision.Warnings, models.PolicyViolation{
								RuleCode:    rule.Code,
								Message:     fmt.Sprintf("%v", msg),
								Severity:    "warning",
								DocumentRef: rule.SectionRef,
							})
						}
					}
				}

				if allow, ok := data["allow"].(bool); ok {
					decision.Allowed = allow
				}

				decision.Details = data
			}
		}
	}

	return decision
}

func (s *OPAPolicyService) logDecision(ctx context.Context, rule models.PolicyRule, input map[string]interface{}, decision *models.PolicyDecision, tenantID uuid.UUID, userID *uuid.UUID, entityType string, entityID *uuid.UUID) error {
	inputJSON, _ := json.Marshal(input)
	violationsJSON, _ := json.Marshal(decision.Violations)
	detailsJSON, _ := json.Marshal(decision.Details)

	decisionType := "allow"
	if !decision.Allowed {
		decisionType = "deny"
	}

	log := models.PolicyDecisionLog{
		PolicyRuleID: rule.ID,
		Input:        datatypes.JSON(inputJSON),
		Decision:     decision.Allowed,
		DecisionType: decisionType,
		Violations:   datatypes.JSON(violationsJSON),
		Details:      datatypes.JSON(detailsJSON),
		DurationMs:   decision.DurationMs,
		UserID:       userID,
		EntityType:   entityType,
		EntityID:     entityID,
		TenantID:     tenantID,
	}

	return s.db.Create(&log).Error
}
