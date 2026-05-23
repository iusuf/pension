package controllers

import (
	"net/http"
	"strconv"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PensionMemberController struct {
	Service *services.PensionMemberService
}

func NewPensionMemberController(service *services.PensionMemberService) *PensionMemberController {
	return &PensionMemberController{Service: service}
}

// RegisterRequest Request DTO
type RegisterRequest struct {
	Details    models.PensionContributor `json:"details"`
	NextOfKins []models.PensionNextOfKin `json:"next_of_kins"`
}

// RegisterContributor POST /pension/members/register
func (ctrl *PensionMemberController) RegisterContributor(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set TenantID context if missing (usually from Auth middleware)
	// req.Details.TenantID = ...

	created, err := ctrl.Service.RegisterContributor(req.Details, req.NextOfKins)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// GetMemberProfile GET /pension/members/:id
func (ctrl *PensionMemberController) GetMemberProfile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	profile, err := ctrl.Service.GetProfile(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Member not found"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// CreateEmployer POST /pension/employers
func (ctrl *PensionMemberController) CreateEmployer(c *gin.Context) {
	var emp models.PensionEmployer
	if err := c.ShouldBindJSON(&emp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := ctrl.Service.CreateEmployer(emp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// GetContributors GET /pension/contributors
func (ctrl *PensionMemberController) GetContributors(c *gin.Context) {
	// Get tenant ID from context (set by auth middleware)
	tenantIDStr := c.GetString("tenant_id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
		return
	}

	// Parse query params
	search := c.Query("search")
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	result, err := ctrl.Service.GetContributors(tenantID, search, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetContributorBalance GET /pension/contributors/:id/balance
func (ctrl *PensionMemberController) GetContributorBalance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contributor ID"})
		return
	}

	result, err := ctrl.Service.GetContributorBalance(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contributor not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetContributorContributions GET /pension/contributors/:id/contributions
func (ctrl *PensionMemberController) GetContributorContributions(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contributor ID"})
		return
	}

	// Parse pagination
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	result, err := ctrl.Service.GetContributorContributions(id, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
