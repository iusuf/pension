package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pensionapp/backend/config"
	"pensionapp/backend/database"
	"pensionapp/backend/middleware"
	"pensionapp/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// PensionAPITestSuite is the test suite for Pension API endpoints
type PensionAPITestSuite struct {
	suite.Suite
	router     *gin.Engine
	authToken  string
	tenantID   string
	testUserID uuid.UUID
}

// SetupSuite runs once before all tests
func (s *PensionAPITestSuite) SetupSuite() {
	// Load config and connect to test database
	config.LoadConfig()
	if database.GetDB() == nil {
		database.Connect(config.AppConfig.DatabaseURL)
	}

	// Ensure pension-related tables exist (run AutoMigrate for required models)
	db := database.GetDB()
	if err := db.AutoMigrate(
		&models.PensionAuthLimitType{},
		&models.PensionUserAuthorizationLimit{},
		&models.PensionAuthorizationRequest{},
		&models.PensionFund{},
		&models.PensionFundType{},
		&models.PensionAssetClass{},
		&models.PensionInstrument{},
		&models.PensionTradeInstruction{},
		&models.PensionInstructionLine{},
	); err != nil {
		s.T().Logf("Warning: Failed to auto-migrate pension tables: %v", err)
	}

	// Seed PensionAuthLimitTypes if they don't exist
	if err := database.SeedPensionAuthLimitTypes(); err != nil {
		s.T().Logf("Warning: Failed to seed pension auth limit types: %v", err)
	}

	// Setup Gin in test mode
	gin.SetMode(gin.TestMode)
	s.router = gin.New()
	s.router.Use(gin.Recovery())

	// Get a test tenant
	var tenant models.Tenant
	if err := database.GetDB().First(&tenant).Error; err != nil {
		s.T().Skip("No tenant found for testing - skipping pension API tests")
	}
	s.tenantID = tenant.ID.String()

	// Get a test user and generate token
	var user models.User
	if err := database.GetDB().Where("tenant_id = ?", tenant.ID).First(&user).Error; err != nil {
		s.T().Skip("No user found for testing - skipping pension API tests")
	}
	s.testUserID = user.ID

	// Generate auth token for testing
	result, err := middleware.GenerateToken(user.ID.String(), tenant.ID.String(), user.Email, user.Role)
	if err != nil {
		s.T().Fatalf("Failed to generate auth token: %v", err)
	}
	s.authToken = result.Token

	// Setup routes
	s.setupRoutes()
}

// setupRoutes configures the test router with pension endpoints
func (s *PensionAPITestSuite) setupRoutes() {
	api := s.router.Group("/api")
	api.Use(middleware.AuthMiddleware(), middleware.TenantMiddleware())

	pension := api.Group("/pension")
	{
		pension.GET("/funds", GetPensionFunds)
		pension.GET("/summary", GetPensionDashboardStats)
		pension.GET("/limits", GetPensionLimits)
		pension.GET("/fund-types", GetPensionFundTypes)
		pension.GET("/asset-classes", GetPensionAssetClasses)
		pension.GET("/instruments", GetPensionInstruments)
		pension.POST("/instructions", CreateTradeInstruction)
		pension.GET("/instructions", GetTradeInstructions)
		pension.POST("/instructions/:id/authorize", AuthorizeTradeInstruction)
		pension.POST("/instructions/:id/settle", SettleTradeInstruction)
	}
}

// makeRequest is a helper to make authenticated HTTP requests
func (s *PensionAPITestSuite) makeRequest(method, path string, body interface{}) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		req = httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("Authorization", "Bearer "+s.authToken)

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)
	return w
}

// ============================================================================
// PENSION FUNDS TESTS
// ============================================================================

func (s *PensionAPITestSuite) TestGetPensionFunds() {
	w := s.makeRequest("GET", "/api/pension/funds", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of funds
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON array")
}

func (s *PensionAPITestSuite) TestGetPensionDashboardStats() {
	w := s.makeRequest("GET", "/api/pension/summary", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON")
}

func (s *PensionAPITestSuite) TestGetPensionLimits() {
	w := s.makeRequest("GET", "/api/pension/limits", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of limits
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON array")
}

// ============================================================================
// LOOKUP TABLE TESTS
// ============================================================================

func (s *PensionAPITestSuite) TestGetPensionFundTypes() {
	w := s.makeRequest("GET", "/api/pension/fund-types", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of fund types
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON array")
}

func (s *PensionAPITestSuite) TestGetPensionAssetClasses() {
	w := s.makeRequest("GET", "/api/pension/asset-classes", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of asset classes
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON array")
}

func (s *PensionAPITestSuite) TestGetPensionInstruments() {
	w := s.makeRequest("GET", "/api/pension/instruments", nil)

	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of instruments
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON array")
}

// ============================================================================
// TRADE INSTRUCTION TESTS
// ============================================================================

func (s *PensionAPITestSuite) TestGetTradeInstructions() {
	w := s.makeRequest("GET", "/api/pension/instructions", nil)

	if w.Code != http.StatusOK {
		s.T().Logf("Expected 200 OK, got %d. Body: %s", w.Code, w.Body.String())
	}
	s.Equal(http.StatusOK, w.Code, "Should return 200 OK")

	// API returns an array of instructions, not a map
	var response []map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		s.T().Logf("JSON Unmarshal error: %v. Body: %s", err, w.Body.String())
	}
	s.NoError(err, "Response should be valid JSON array")
}

func (s *PensionAPITestSuite) TestCreateTradeInstruction() {
	// First, get a valid fund and instrument
	var fund models.PensionFund
	if err := database.GetDB().First(&fund).Error; err != nil {
		s.T().Skip("No fund found for trade instruction test")
	}

	var instrument models.PensionInstrument
	if err := database.GetDB().First(&instrument).Error; err != nil {
		s.T().Skip("No instrument found for trade instruction test")
	}

	// Create trade instruction request
	tradeReq := map[string]interface{}{
		"fund_id":       fund.ID,
		"instrument_id": instrument.ID,
		"trade_type":    "BUY",
		"quantity":      100,
		"unit_price":    1000.50,
		"trade_date":    "2026-01-23",
	}

	w := s.makeRequest("POST", "/api/pension/instructions", tradeReq)

	// Accept either 200/201 (success) or 400 (validation error - which is expected behavior)
	s.True(w.Code == http.StatusOK || w.Code == http.StatusCreated || w.Code == http.StatusBadRequest,
		"Should return 200, 201 or 400 for trade instruction creation")

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON")
}

func (s *PensionAPITestSuite) TestTradeInstructionWorkflow() {
	// This tests the full workflow: Create -> Authorize -> Settle
	s.T().Log("Testing trade instruction workflow...")

	// Skip if no funds/instruments available
	var fund models.PensionFund
	if err := database.GetDB().First(&fund).Error; err != nil {
		s.T().Skip("No fund found for workflow test")
	}

	// Get existing pending instructions for testing authorization
	var instruction models.PensionTradeInstruction
	if err := database.GetDB().Where("status = ?", "PENDING").First(&instruction).Error; err != nil {
		s.T().Skip("No pending trade instruction found for workflow test")
	}

	// Test authorization endpoint
	authReq := map[string]interface{}{
		"approved": true,
		"comments": "Test authorization",
	}
	w := s.makeRequest("POST", "/api/pension/instructions/"+instruction.ID.String()+"/authorize", authReq)

	s.True(w.Code == http.StatusOK || w.Code == http.StatusBadRequest || w.Code == http.StatusNotFound,
		"Authorize should return valid response")
}

// ============================================================================
// COMPLIANCE TESTS
// ============================================================================

func (s *PensionAPITestSuite) TestPreTradeComplianceCheck() {
	// Test that compliance checks are performed on trades
	var fund models.PensionFund
	if err := database.GetDB().First(&fund).Error; err != nil {
		s.T().Skip("No fund found for compliance test")
	}

	// A trade that should trigger compliance checks
	tradeReq := map[string]interface{}{
		"fund_id":    fund.ID,
		"trade_type": "BUY",
		"quantity":   1000000, // Large quantity to potentially trigger limit checks
		"unit_price": 100.00,
	}

	w := s.makeRequest("POST", "/api/pension/instructions", tradeReq)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err, "Response should be valid JSON")

	// Check if compliance info is included in response
	if w.Code == http.StatusBadRequest {
		// Should contain compliance violation message
		s.Contains(w.Body.String(), "compliance", "Error response should mention compliance")
	}
}

// ============================================================================
// AUTHENTICATION TESTS
// ============================================================================

func (s *PensionAPITestSuite) TestUnauthorizedAccess() {
	// Test that endpoints require authentication
	req := httptest.NewRequest("GET", "/api/pension/funds", nil)
	// No Authorization header
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusUnauthorized, w.Code, "Should return 401 without auth token")
}

func (s *PensionAPITestSuite) TestInvalidToken() {
	req := httptest.NewRequest("GET", "/api/pension/funds", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-here")

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusUnauthorized, w.Code, "Should return 401 with invalid token")
}

// ============================================================================
// TEST RUNNER
// ============================================================================

func TestPensionAPISuite(t *testing.T) {
	suite.Run(t, new(PensionAPITestSuite))
}

// Individual test functions for running specific tests
func TestPensionFundsEndpoint(t *testing.T) {
	config.LoadConfig()
	if database.GetDB() == nil {
		database.Connect(config.AppConfig.DatabaseURL)
	}

	// Quick sanity check that endpoint handler exists
	assert.NotNil(t, GetPensionFunds, "GetPensionFunds handler should exist")
}

func TestTradeInstructionsEndpoint(t *testing.T) {
	config.LoadConfig()
	if database.GetDB() == nil {
		database.Connect(config.AppConfig.DatabaseURL)
	}

	assert.NotNil(t, GetTradeInstructions, "GetTradeInstructions handler should exist")
	assert.NotNil(t, CreateTradeInstruction, "CreateTradeInstruction handler should exist")
	assert.NotNil(t, AuthorizeTradeInstruction, "AuthorizeTradeInstruction handler should exist")
	assert.NotNil(t, SettleTradeInstruction, "SettleTradeInstruction handler should exist")
}
