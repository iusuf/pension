package controllers

import (
	"net/http"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ==========================================
// TIMING RULES ENDPOINTS
// ==========================================

// CreateOperationRule creates a new operation timing rule
func CreateOperationRule(c *gin.Context) {
	var rule models.InvestmentOperationRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	rule.TenantID = tenantID.(uuid.UUID)

	userID, _ := c.Get("userID")
	uid := userID.(uuid.UUID)
	rule.CreatedBy = &uid

	if rule.EffectiveFrom.IsZero() {
		rule.EffectiveFrom = time.Now()
	}

	if err := database.DB.Create(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, rule)
}

// GetOperationRules lists all timing rules for tenant
func GetOperationRules(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var rules []models.InvestmentOperationRule
	query := database.DB.Where("tenant_id = ?", tenantID)

	// Optional filter by operation type
	if opType := c.Query("operation_type"); opType != "" {
		query = query.Where("operation_type = ?", opType)
	}

	// Only active rules
	if c.Query("active_only") == "true" {
		query = query.Where("effective_from <= ?", time.Now()).
			Where("effective_to IS NULL OR effective_to > ?", time.Now())
	}

	if err := query.Order("operation_type, rule_code").Find(&rules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rules)
}

// UpdateOperationRule updates a timing rule
func UpdateOperationRule(c *gin.Context) {
	ruleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rule ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var rule models.InvestmentOperationRule
	if err := database.DB.Where("id = ? AND tenant_id = ?", ruleID, tenantID).First(&rule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rule not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&rule).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rule)
}

// DeleteOperationRule deletes/deactivates a timing rule
func DeleteOperationRule(c *gin.Context) {
	ruleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rule ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	// Soft delete by setting effective_to
	now := time.Now()
	if err := database.DB.Model(&models.InvestmentOperationRule{}).
		Where("id = ? AND tenant_id = ?", ruleID, tenantID).
		Update("effective_to", now).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rule deactivated"})
}

// ==========================================
// PERMISSION ENDPOINTS
// ==========================================

// CreatePermission creates a new ABAC permission
func CreatePermission(c *gin.Context) {
	var permission models.InvestmentPermission
	if err := c.ShouldBindJSON(&permission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	permission.TenantID = tenantID.(uuid.UUID)

	userID, _ := c.Get("userID")
	uid := userID.(uuid.UUID)
	permission.CreatedBy = &uid

	if permission.EffectiveFrom.IsZero() {
		permission.EffectiveFrom = time.Now()
	}

	if err := database.DB.Create(&permission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, permission)
}

// GetPermissions lists permissions for tenant
func GetPermissions(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var permissions []models.InvestmentPermission
	query := database.DB.Where("tenant_id = ?", tenantID)

	if resource := c.Query("resource"); resource != "" {
		query = query.Where("resource = ?", resource)
	}

	if subjectType := c.Query("subject_type"); subjectType != "" {
		query = query.Where("subject_type = ?", subjectType)
	}

	if err := query.Order("resource, action").Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, permissions)
}

// UpdatePermission updates a permission
func UpdatePermission(c *gin.Context) {
	permID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var permission models.InvestmentPermission
	if err := database.DB.Where("id = ? AND tenant_id = ?", permID, tenantID).First(&permission).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&permission).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, permission)
}

// ==========================================
// USER LIMITS ENDPOINTS
// ==========================================

// CreateUserLimit creates or updates user-specific limits
func CreateUserLimit(c *gin.Context) {
	var limit models.InvestmentUserLimit
	if err := c.ShouldBindJSON(&limit); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	limit.TenantID = tenantID.(uuid.UUID)

	if limit.EffectiveFrom.IsZero() {
		limit.EffectiveFrom = time.Now()
	}

	// Upsert logic
	var existing models.InvestmentUserLimit
	err := database.DB.Where("tenant_id = ? AND user_id = ?", limit.TenantID, limit.UserID).
		Where("effective_to IS NULL").First(&existing).Error

	if err == nil {
		// Deactivate existing
		now := time.Now()
		database.DB.Model(&existing).Update("effective_to", now)
	}

	if err := database.DB.Create(&limit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, limit)
}

// GetUserLimit gets limits for a specific user
func GetUserLimit(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var limit models.InvestmentUserLimit
	if err := database.DB.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Where("effective_from <= ?", time.Now()).
		Where("effective_to IS NULL OR effective_to > ?", time.Now()).
		First(&limit).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No limits found for user"})
		return
	}

	c.JSON(http.StatusOK, limit)
}

// GetAllUserLimits lists all user limits
func GetAllUserLimits(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var limits []models.InvestmentUserLimit
	query := database.DB.Where("tenant_id = ?", tenantID)

	if c.Query("active_only") == "true" {
		query = query.Where("effective_from <= ?", time.Now()).
			Where("effective_to IS NULL OR effective_to > ?", time.Now())
	}

	if err := query.Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, limits)
}

// ==========================================
// APPROVAL THRESHOLDS ENDPOINTS
// ==========================================

// CreateApprovalThreshold creates a new approval threshold
func CreateApprovalThreshold(c *gin.Context) {
	var threshold models.ApprovalLevelThreshold
	if err := c.ShouldBindJSON(&threshold); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	threshold.TenantID = tenantID.(uuid.UUID)

	if threshold.EffectiveFrom.IsZero() {
		threshold.EffectiveFrom = time.Now()
	}

	if err := database.DB.Create(&threshold).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, threshold)
}

// GetApprovalThresholds lists approval thresholds
func GetApprovalThresholds(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var thresholds []models.ApprovalLevelThreshold
	query := database.DB.Where("tenant_id = ?", tenantID)

	if opType := c.Query("operation_type"); opType != "" {
		query = query.Where("operation_type = ?", opType)
	}

	if err := query.Order("operation_type, level").Find(&thresholds).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, thresholds)
}

// ==========================================
// PRE-CHECK PERMISSION ENDPOINT
// ==========================================

// CheckInvestmentPermission pre-checks if an operation is allowed
func CheckInvestmentPermission(c *gin.Context) {
	var req services.AuthzRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	userID, _ := c.Get("userID")

	req.TenantID = tenantID.(uuid.UUID)
	req.UserID = userID.(uuid.UUID)
	req.RequestTime = time.Now()
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.Request.UserAgent()

	authzService := services.NewInvestmentAuthzService(nil) // Casbin enforcer would be injected
	result, err := authzService.CheckPermission(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ==========================================
// RATE CHANGE APPROVAL ENDPOINTS
// ==========================================

// RequestRateChange creates a rate change approval request
func RequestRateChange(c *gin.Context) {
	var req struct {
		RateID        uuid.UUID `json:"rate_id" binding:"required"`
		NewValue      float64   `json:"new_value" binding:"required"`
		EffectiveFrom time.Time `json:"effective_from" binding:"required"`
		ChangeReason  string    `json:"change_reason" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	userID, _ := c.Get("userID")

	// Get current rate value
	var currentVersion models.InvestmentRateVersion
	database.DB.Where("rate_id = ? AND effective_to IS NULL", req.RateID).First(&currentVersion)

	var oldValue *float64
	if currentVersion.ID != uuid.Nil {
		oldValue = &currentVersion.Value
	}

	authzService := services.NewInvestmentAuthzService(nil)
	approval, err := authzService.CreateRateChangeApproval(
		tenantID.(uuid.UUID),
		req.RateID,
		userID.(uuid.UUID),
		oldValue,
		req.NewValue,
		req.EffectiveFrom,
		req.ChangeReason,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, approval)
}

// GetPendingApprovals lists pending rate change approvals
func GetPendingApprovals(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var approvals []models.RateChangeApproval
	if err := database.DB.Where("tenant_id = ? AND status = 'PENDING'", tenantID).
		Where("expires_at > ?", time.Now()).
		Order("requested_at DESC").
		Find(&approvals).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, approvals)
}

// ApproveRateChangeRequest approves a rate change
func ApproveRateChangeRequest(c *gin.Context) {
	approvalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid approval ID"})
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	c.ShouldBindJSON(&req)

	userID, _ := c.Get("userID")
	// Note: In production, get approver role from user's roles
	approverRole := "investment_manager"

	authzService := services.NewInvestmentAuthzService(nil)
	approval, err := authzService.ApproveRateChange(approvalID, userID.(uuid.UUID), approverRole, req.Notes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, approval)
}

// RejectRateChangeRequest rejects a rate change
func RejectRateChangeRequest(c *gin.Context) {
	approvalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid approval ID"})
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")

	authzService := services.NewInvestmentAuthzService(nil)
	approval, err := authzService.RejectRateChange(approvalID, userID.(uuid.UUID), req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, approval)
}

// ==========================================
// AUDIT LOG ENDPOINT
// ==========================================

// GetAccessLogs retrieves access audit logs
func GetAccessLogs(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var logs []models.InvestmentAccessLog
	query := database.DB.Where("tenant_id = ?", tenantID)

	// Filters
	if userID := c.Query("user_id"); userID != "" {
		if uid, err := uuid.Parse(userID); err == nil {
			query = query.Where("user_id = ?", uid)
		}
	}

	if resource := c.Query("resource"); resource != "" {
		query = query.Where("resource = ?", resource)
	}

	if c.Query("denied_only") == "true" {
		query = query.Where("allowed = false")
	}

	// Date range
	if from := c.Query("from"); from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			query = query.Where("request_timestamp >= ?", t)
		}
	}

	if to := c.Query("to"); to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			query = query.Where("request_timestamp < ?", t.Add(24*time.Hour))
		}
	}

	// Pagination
	limit := 100
	offset := 0
	query = query.Order("request_timestamp DESC").Limit(limit).Offset(offset)

	if err := query.Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, logs)
}

// ==========================================
// SEED DEFAULT CONFIGURATIONS
// ==========================================

// SeedAuthzConfigs populates default authorization configurations
func SeedAuthzConfigs(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")
	tid := tenantID.(uuid.UUID)

	// 1. Seed default timing rules
	timingRules := []models.InvestmentOperationRule{
		{
			TenantID: tid, RuleCode: "RATE_CHANGE_HOURS", OperationType: "RATE_CHANGE",
			Description: "Rate changes only allowed 11am-3pm on weekdays",
			AllowedDays: "MON-FRI", StartTime: "11:00:00", EndTime: "15:00:00",
			Timezone: "Africa/Lagos", ExcludeHolidays: true, CalendarCode: "NGN",
			EffectiveFrom: time.Now(),
		},
		{
			TenantID: tid, RuleCode: "INVESTMENT_HOURS", OperationType: "NEW_INVESTMENT",
			Description: "New investments only during business hours",
			AllowedDays: "MON-FRI", StartTime: "09:00:00", EndTime: "16:00:00",
			Timezone: "Africa/Lagos", ExcludeHolidays: true, CalendarCode: "NGN",
			EffectiveFrom: time.Now(),
		},
		{
			TenantID: tid, RuleCode: "TERMINATION_HOURS", OperationType: "TERMINATION",
			Description: "Early terminations only during business hours",
			AllowedDays: "MON-FRI", StartTime: "09:00:00", EndTime: "15:00:00",
			Timezone: "Africa/Lagos", ExcludeHolidays: true, CalendarCode: "NGN",
			EffectiveFrom: time.Now(),
		},
	}
	for _, r := range timingRules {
		database.DB.Where("tenant_id = ? AND rule_code = ?", r.TenantID, r.RuleCode).FirstOrCreate(&r)
	}

	// 2. Seed approval thresholds
	thresholds := []models.ApprovalLevelThreshold{
		// Rate changes
		{TenantID: tid, OperationType: "RATE_CHANGE", Level: 1, MinAmount: 0, ApproverRole: "investment_officer", MinApprovers: 1, EffectiveFrom: time.Now()},
		{TenantID: tid, OperationType: "RATE_CHANGE", Level: 2, MinAmount: 100000000, ApproverRole: "senior_investment_officer", MinApprovers: 1, EffectiveFrom: time.Now()},
		{TenantID: tid, OperationType: "RATE_CHANGE", Level: 3, MinAmount: 500000000, ApproverRole: "chief_investment_officer", MinApprovers: 1, EffectiveFrom: time.Now()},
		// New investments
		{TenantID: tid, OperationType: "NEW_INVESTMENT", Level: 1, MinAmount: 0, ApproverRole: "investment_officer", MinApprovers: 1, EffectiveFrom: time.Now()},
		{TenantID: tid, OperationType: "NEW_INVESTMENT", Level: 2, MinAmount: 50000000, ApproverRole: "senior_investment_officer", MinApprovers: 1, EffectiveFrom: time.Now()},
		{TenantID: tid, OperationType: "NEW_INVESTMENT", Level: 3, MinAmount: 200000000, ApproverRole: "investment_manager", MinApprovers: 2, EffectiveFrom: time.Now()},
	}
	for _, t := range thresholds {
		database.DB.Where("tenant_id = ? AND operation_type = ? AND level = ?", t.TenantID, t.OperationType, t.Level).FirstOrCreate(&t)
	}

	// 3. Seed default permissions
	permissions := []models.InvestmentPermission{
		// Investment Officer permissions
		{TenantID: tid, SubjectType: "ROLE", SubjectID: "investment_officer", Resource: "investment:create", Action: "create",
			MaxAmountPerTransaction: floatPtr(50000000), ApprovalRequiredAbove: floatPtr(25000000), ApprovalRole: "senior_investment_officer",
			AllowedHoursStart: stringPtr("09:00:00"), AllowedHoursEnd: stringPtr("16:00:00"), AllowedDays: "MON-FRI",
			Description: "Investment officer can create investments up to 50M", EffectiveFrom: time.Now()},
		// Senior Investment Officer permissions
		{TenantID: tid, SubjectType: "ROLE", SubjectID: "senior_investment_officer", Resource: "investment:create", Action: "create",
			MaxAmountPerTransaction: floatPtr(200000000), ApprovalRequiredAbove: floatPtr(100000000), ApprovalRole: "investment_manager",
			Description: "Senior officer can create investments up to 200M", EffectiveFrom: time.Now()},
		// Rate change permissions
		{TenantID: tid, SubjectType: "ROLE", SubjectID: "senior_investment_officer", Resource: "investment:rate", Action: "update",
			AllowedHoursStart: stringPtr("11:00:00"), AllowedHoursEnd: stringPtr("15:00:00"), AllowedDays: "MON-FRI",
			Description: "Senior officers can change rates 11am-3pm", EffectiveFrom: time.Now()},
	}
	for _, p := range permissions {
		database.DB.Where("tenant_id = ? AND subject_id = ? AND resource = ? AND action = ?",
			p.TenantID, p.SubjectID, p.Resource, p.Action).FirstOrCreate(&p)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Authorization configurations seeded",
		"seeded": map[string]int{
			"timing_rules":        len(timingRules),
			"approval_thresholds": len(thresholds),
			"permissions":         len(permissions),
		},
	})
}

// Helper functions
func floatPtr(f float64) *float64 { return &f }
func stringPtr(s string) *string  { return &s }

// ==========================================
// ASSET RESTRICTION ENDPOINTS
// ==========================================

// CreateAssetRestriction creates a new asset-level restriction
func CreateAssetRestriction(c *gin.Context) {
	var restriction models.AssetLevelRestriction
	if err := c.ShouldBindJSON(&restriction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	restriction.TenantID = tenantID.(uuid.UUID)

	userID, _ := c.Get("userID")
	uid := userID.(uuid.UUID)
	restriction.CreatedBy = &uid

	if restriction.EffectiveFrom.IsZero() {
		restriction.EffectiveFrom = time.Now()
	}

	if err := database.DB.Create(&restriction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, restriction)
}

// GetAssetRestrictions lists asset restrictions
func GetAssetRestrictions(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var restrictions []models.AssetLevelRestriction
	query := database.DB.Where("tenant_id = ?", tenantID)

	if issuerName := c.Query("issuer_name"); issuerName != "" {
		query = query.Where("issuer_name ILIKE ?", "%"+issuerName+"%")
	}

	if assetType := c.Query("asset_type"); assetType != "" {
		query = query.Where("asset_type = ?", assetType)
	}

	if sectorCode := c.Query("sector_code"); sectorCode != "" {
		query = query.Where("sector_code = ?", sectorCode)
	}

	if scopeType := c.Query("scope_type"); scopeType != "" {
		query = query.Where("scope_type = ?", scopeType)
	}

	if c.Query("active_only") == "true" {
		query = query.Where("effective_from <= ?", time.Now()).
			Where("effective_to IS NULL OR effective_to > ?", time.Now())
	}

	if err := query.Order("issuer_name, asset_type").Find(&restrictions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, restrictions)
}

// UpdateAssetRestriction updates an asset restriction
func UpdateAssetRestriction(c *gin.Context) {
	restrictionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restriction ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var restriction models.AssetLevelRestriction
	if err := database.DB.Where("id = ? AND tenant_id = ?", restrictionID, tenantID).First(&restriction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Restriction not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&restriction).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, restriction)
}

// DeleteAssetRestriction deactivates an asset restriction
func DeleteAssetRestriction(c *gin.Context) {
	restrictionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restriction ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")
	now := time.Now()

	if err := database.DB.Model(&models.AssetLevelRestriction{}).
		Where("id = ? AND tenant_id = ?", restrictionID, tenantID).
		Update("effective_to", now).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Restriction deactivated"})
}

// ==========================================
// CONCENTRATION LIMIT ENDPOINTS
// ==========================================

// CreateConcentrationLimit creates a new concentration limit
func CreateConcentrationLimit(c *gin.Context) {
	var limit models.ConcentrationLimit
	if err := c.ShouldBindJSON(&limit); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	limit.TenantID = tenantID.(uuid.UUID)

	if limit.EffectiveFrom.IsZero() {
		limit.EffectiveFrom = time.Now()
	}

	if err := database.DB.Create(&limit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, limit)
}

// GetConcentrationLimits lists concentration limits
func GetConcentrationLimits(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var limits []models.ConcentrationLimit
	query := database.DB.Where("tenant_id = ?", tenantID)

	if limitType := c.Query("limit_type"); limitType != "" {
		query = query.Where("limit_type = ?", limitType)
	}

	if scopeType := c.Query("scope_type"); scopeType != "" {
		query = query.Where("scope_type = ?", scopeType)
	}

	if err := query.Order("limit_type, max_percentage").Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, limits)
}

// UpdateConcentrationLimit updates a concentration limit
func UpdateConcentrationLimit(c *gin.Context) {
	limitID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var limit models.ConcentrationLimit
	if err := database.DB.Where("id = ? AND tenant_id = ?", limitID, tenantID).First(&limit).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Limit not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&limit).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, limit)
}

// ==========================================
// ISSUER REGISTRY ENDPOINTS
// ==========================================

// CreateIssuer creates a new issuer
func CreateIssuer(c *gin.Context) {
	var issuer models.Issuer
	if err := c.ShouldBindJSON(&issuer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, _ := c.Get("tenantID")
	issuer.TenantID = tenantID.(uuid.UUID)

	if err := database.DB.Create(&issuer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, issuer)
}

// GetIssuers lists issuers
func GetIssuers(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")

	var issuers []models.Issuer
	query := database.DB.Where("tenant_id = ?", tenantID)

	if issuerType := c.Query("issuer_type"); issuerType != "" {
		query = query.Where("issuer_type = ?", issuerType)
	}

	if sectorCode := c.Query("sector_code"); sectorCode != "" {
		query = query.Where("sector_code = ?", sectorCode)
	}

	if search := c.Query("search"); search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if c.Query("active_only") != "false" {
		query = query.Where("is_active = true")
	}

	if err := query.Order("name").Find(&issuers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, issuers)
}

// UpdateIssuer updates an issuer
func UpdateIssuer(c *gin.Context) {
	issuerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid issuer ID"})
		return
	}

	tenantID, _ := c.Get("tenantID")

	var issuer models.Issuer
	if err := database.DB.Where("id = ? AND tenant_id = ?", issuerID, tenantID).First(&issuer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Issuer not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&issuer).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, issuer)
}

// SeedIssuers populates common Nigerian issuers
func SeedIssuers(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")
	tid := tenantID.(uuid.UUID)

	issuers := []models.Issuer{
		{TenantID: tid, Code: "FGN", Name: "Federal Government of Nigeria", IssuerType: "SOVEREIGN", SectorCode: "GOVERNMENT", CreditRating: "B-", RatingAgency: "Fitch"},
		{TenantID: tid, Code: "CBN", Name: "Central Bank of Nigeria", IssuerType: "SOVEREIGN", SectorCode: "GOVERNMENT", CreditRating: "B-", RatingAgency: "Fitch"},
		{TenantID: tid, Code: "ACCESS", Name: "Access Bank Plc", IssuerType: "BANK", SectorCode: "FINANCIAL", CreditRating: "BBB", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "ZENITH", Name: "Zenith Bank Plc", IssuerType: "BANK", SectorCode: "FINANCIAL", CreditRating: "AAA", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "GTCO", Name: "Guaranty Trust Holding Company", IssuerType: "BANK", SectorCode: "FINANCIAL", CreditRating: "AAA", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "UBA", Name: "United Bank for Africa", IssuerType: "BANK", SectorCode: "FINANCIAL", CreditRating: "AA+", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "FBNH", Name: "First Bank of Nigeria Holdings", IssuerType: "BANK", SectorCode: "FINANCIAL", CreditRating: "AA", RatingAgency: "GCR"},
		{TenantID: tid, Code: "DANGOTE", Name: "Dangote Industries Limited", IssuerType: "CORPORATE", SectorCode: "CONGLOMERATE", CreditRating: "AAA", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "DANGCEM", Name: "Dangote Cement Plc", IssuerType: "CORPORATE", SectorCode: "INDUSTRIAL", CreditRating: "AAA", RatingAgency: "GCR"},
		{TenantID: tid, Code: "MTNN", Name: "MTN Nigeria Communications Plc", IssuerType: "CORPORATE", SectorCode: "TELECOM", CreditRating: "AAA", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "AIRTEL", Name: "Airtel Nigeria", IssuerType: "CORPORATE", SectorCode: "TELECOM", CreditRating: "AA+", RatingAgency: "GCR"},
		{TenantID: tid, Code: "SEPLAT", Name: "Seplat Energy Plc", IssuerType: "CORPORATE", SectorCode: "OIL_GAS", CreditRating: "AA", RatingAgency: "Agusto"},
		{TenantID: tid, Code: "NESTLE", Name: "Nestle Nigeria Plc", IssuerType: "CORPORATE", SectorCode: "CONSUMER", CreditRating: "AAA", RatingAgency: "GCR"},
		{TenantID: tid, Code: "LAFARGE", Name: "Lafarge Africa Plc", IssuerType: "CORPORATE", SectorCode: "INDUSTRIAL", CreditRating: "AA", RatingAgency: "GCR"},
	}

	for _, issuer := range issuers {
		database.DB.Where("tenant_id = ? AND code = ?", tid, issuer.Code).FirstOrCreate(&issuer)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Issuers seeded",
		"count":   len(issuers),
	})
}

// SeedConcentrationLimits seeds common concentration limits
func SeedConcentrationLimits(c *gin.Context) {
	tenantID, _ := c.Get("tenantID")
	tid := tenantID.(uuid.UUID)

	limits := []models.ConcentrationLimit{
		// Single issuer limit
		{TenantID: tid, ScopeType: "ORGANIZATION", LimitType: "SINGLE_ISSUER", MaxPercentage: 10.0, WarningThresholdPercent: floatPtr(8.0),
			RegulatoryRef: "SEC/2024/RULE-15", Description: "Max 10% exposure to any single issuer", EffectiveFrom: time.Now()},
		// Sector limits
		{TenantID: tid, ScopeType: "ORGANIZATION", LimitType: "SECTOR", TargetCode: "FINANCIAL", MaxPercentage: 40.0, WarningThresholdPercent: floatPtr(35.0),
			Description: "Max 40% exposure to financial sector", EffectiveFrom: time.Now()},
		{TenantID: tid, ScopeType: "ORGANIZATION", LimitType: "SECTOR", TargetCode: "OIL_GAS", MaxPercentage: 25.0, WarningThresholdPercent: floatPtr(20.0),
			Description: "Max 25% exposure to oil & gas sector", EffectiveFrom: time.Now()},
		// Asset class limits
		{TenantID: tid, ScopeType: "ORGANIZATION", LimitType: "ASSET_CLASS", TargetCode: "EQUITY", MaxPercentage: 35.0, MinPercentage: floatPtr(10.0),
			Description: "Equity allocation 10-35%", EffectiveFrom: time.Now()},
		{TenantID: tid, ScopeType: "ORGANIZATION", LimitType: "ASSET_CLASS", TargetCode: "BOND", MaxPercentage: 60.0, MinPercentage: floatPtr(30.0),
			Description: "Fixed income allocation 30-60%", EffectiveFrom: time.Now()},
	}

	for _, limit := range limits {
		database.DB.Where("tenant_id = ? AND limit_type = ? AND COALESCE(target_code, '') = ?",
			tid, limit.LimitType, limit.TargetCode).FirstOrCreate(&limit)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Concentration limits seeded",
		"count":   len(limits),
	})
}
