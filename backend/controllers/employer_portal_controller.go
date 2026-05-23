package controllers

import (
	"encoding/csv"
	"io"
	"net/http"
	"strconv"
	"time"

	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EmployerPortalController handles employer self-service requests
type EmployerPortalController struct{}

// NewEmployerPortalController creates a new controller instance
func NewEmployerPortalController() *EmployerPortalController {
	return &EmployerPortalController{}
}

// UploadContributionScheduleResponse represents the response after uploading
type UploadContributionScheduleResponse struct {
	BatchID      uuid.UUID `json:"batch_id"`
	EmployerID   uuid.UUID `json:"employer_id"`
	TotalRecords int       `json:"total_records"`
	TotalAmount  float64   `json:"total_amount"`
	ValidRecords int       `json:"valid_records"`
	ErrorRecords int       `json:"error_records"`
	Errors       []string  `json:"errors,omitempty"`
	Status       string    `json:"status"`
}

// UploadContributionSchedule handles CSV upload for contribution schedules
// @Summary Upload contribution schedule
// @Tags Employer Portal
// @Accept multipart/form-data
// @Param employer_code formData string true "Employer Code"
// @Param file formData file true "CSV File"
// @Success 200 {object} UploadContributionScheduleResponse
// @Router /api/pension/employer-portal/upload [post]
func (c *EmployerPortalController) UploadContributionSchedule(ctx *gin.Context) {
	employerCode := ctx.PostForm("employer_code")
	if employerCode == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "employer_code is required"})
		return
	}

	db := database.GetDB()

	// Find employer by code
	var employer models.PensionEmployer
	if err := db.Where("employer_code = ?", employerCode).First(&employer).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Employer not found"})
		return
	}

	// Get uploaded file
	file, _, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "CSV file is required"})
		return
	}
	defer file.Close()

	// Parse CSV
	reader := csv.NewReader(file)

	// Skip header row
	_, err = reader.Read()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid CSV format"})
		return
	}

	var totalRecords, validRecords, errorRecords int
	var totalAmount float64
	var errors []string

	// Expected CSV format: pencom_id, employee_amount, employer_amount, voluntary_amount
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			errorRecords++
			errors = append(errors, "Row parse error: "+err.Error())
			continue
		}

		totalRecords++

		if len(record) < 3 {
			errorRecords++
			errors = append(errors, "Row "+strconv.Itoa(totalRecords)+": insufficient columns")
			continue
		}

		pencomID := record[0]
		employeeAmt, err1 := strconv.ParseFloat(record[1], 64)
		employerAmt, err2 := strconv.ParseFloat(record[2], 64)
		voluntaryAmt := 0.0
		if len(record) > 3 {
			voluntaryAmt, _ = strconv.ParseFloat(record[3], 64)
		}

		if err1 != nil || err2 != nil {
			errorRecords++
			errors = append(errors, "Row "+strconv.Itoa(totalRecords)+": invalid amount format")
			continue
		}

		// Validate contributor exists
		var contributor models.PensionContributor
		if err := db.Where("pencom_id = ?", pencomID).First(&contributor).Error; err != nil {
			errorRecords++
			errors = append(errors, "Row "+strconv.Itoa(totalRecords)+": contributor not found ("+pencomID+")")
			continue
		}

		validRecords++
		totalAmount += employeeAmt + employerAmt + voluntaryAmt
	}

	// Create batch record
	batchID := uuid.New()
	// TODO: Store batch in database and trigger workflow

	response := UploadContributionScheduleResponse{
		BatchID:      batchID,
		EmployerID:   employer.ID,
		TotalRecords: totalRecords,
		TotalAmount:  totalAmount,
		ValidRecords: validRecords,
		ErrorRecords: errorRecords,
		Errors:       errors,
		Status:       "PENDING_PROCESSING",
	}

	ctx.JSON(http.StatusOK, response)
}

// RemittanceHistoryRequest represents the request for remittance history
type RemittanceHistoryRequest struct {
	EmployerCode string `json:"employer_code" binding:"required"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
}

// RemittanceRecordDTO represents a single remittance record
type RemittanceRecordDTO struct {
	BatchID       uuid.UUID  `json:"batch_id"`
	SubmittedAt   time.Time  `json:"submitted_at"`
	TotalAmount   float64    `json:"total_amount"`
	RecordCount   int        `json:"record_count"`
	Status        string     `json:"status"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	IsLate        bool       `json:"is_late"`
	PenaltyAmount float64    `json:"penalty_amount,omitempty"`
}

// RemittanceHistoryResponse represents paginated remittance history
type RemittanceHistoryResponse struct {
	Remittances  []RemittanceRecordDTO `json:"remittances"`
	Total        int64                 `json:"total"`
	Page         int                   `json:"page"`
	PageSize     int                   `json:"page_size"`
	OnTimeRate   float64               `json:"on_time_rate"`
	TotalPenalty float64               `json:"total_penalty"`
}

// GetRemittanceHistory returns the remittance history for an employer
// @Summary Get remittance history
// @Tags Employer Portal
// @Param request body RemittanceHistoryRequest true "Request"
// @Success 200 {object} RemittanceHistoryResponse
// @Router /api/pension/employer-portal/remittances [post]
func (c *EmployerPortalController) GetRemittanceHistory(ctx *gin.Context) {
	var req RemittanceHistoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "employer_code is required"})
		return
	}

	// Default pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	db := database.GetDB()

	// Find employer by code
	var employer models.PensionEmployer
	if err := db.Where("employer_code = ?", req.EmployerCode).First(&employer).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Employer not found"})
		return
	}

	// Count total batches for this employer
	var total int64
	db.Model(&models.PensionContributionBatch{}).Where("employer_id = ?", employer.ID).Count(&total)

	// Get paginated batches
	var batches []models.PensionContributionBatch
	offset := (req.Page - 1) * req.PageSize
	if err := db.Where("employer_id = ?", employer.ID).
		Order("submitted_at desc").
		Offset(offset).
		Limit(req.PageSize).
		Find(&batches).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch remittances"})
		return
	}

	// Build response
	remittances := make([]RemittanceRecordDTO, 0, len(batches))
	var onTimeCount int
	var totalPenalty float64

	for _, batch := range batches {
		// Check if submission was late (more than 7 days after salary date)
		isLate := false
		penaltyAmount := 0.0
		// TODO: Calculate based on salary date vs submission date

		if !isLate {
			onTimeCount++
		}

		// Count records in this batch
		var recordCount int64
		db.Model(&models.PensionContributionLog{}).Where("batch_id = ?", batch.ID).Count(&recordCount)

		remittances = append(remittances, RemittanceRecordDTO{
			BatchID:       batch.ID,
			SubmittedAt:   batch.CreatedAt,
			TotalAmount:   batch.TotalAmount,
			RecordCount:   int(recordCount),
			Status:        batch.Status,
			ProcessedAt:   nil, // Not available in current model
			IsLate:        isLate,
			PenaltyAmount: penaltyAmount,
		})

		totalPenalty += penaltyAmount
	}

	onTimeRate := 0.0
	if len(batches) > 0 {
		onTimeRate = float64(onTimeCount) / float64(len(batches)) * 100
	}

	response := RemittanceHistoryResponse{
		Remittances:  remittances,
		Total:        total,
		Page:         req.Page,
		PageSize:     req.PageSize,
		OnTimeRate:   onTimeRate,
		TotalPenalty: totalPenalty,
	}

	ctx.JSON(http.StatusOK, response)
}

// GetEmployeesRequest represents the request for employee list
type GetEmployeesRequest struct {
	EmployerCode string `json:"employer_code" binding:"required"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
	SearchTerm   string `json:"search_term"`
}

// EmployeeDTO represents a single employee record
type EmployeeDTO struct {
	ID               uuid.UUID  `json:"id"`
	PencomID         string     `json:"pencom_id"`
	FullName         string     `json:"full_name"`
	DateOfBirth      time.Time  `json:"date_of_birth"`
	CurrentFundType  string     `json:"current_fund_type"`
	LastContribution *time.Time `json:"last_contribution,omitempty"`
	TotalContributed float64    `json:"total_contributed"`
}

// GetEmployeesResponse represents paginated employee list
type GetEmployeesResponse struct {
	Employees []EmployeeDTO `json:"employees"`
	Total     int64         `json:"total"`
	Page      int           `json:"page"`
	PageSize  int           `json:"page_size"`
}

// GetEmployees returns the list of employees for an employer
// @Summary Get employee list
// @Tags Employer Portal
// @Param request body GetEmployeesRequest true "Request"
// @Success 200 {object} GetEmployeesResponse
// @Router /api/pension/employer-portal/employees [post]
func (c *EmployerPortalController) GetEmployees(ctx *gin.Context) {
	var req GetEmployeesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "employer_code is required"})
		return
	}

	// Default pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	db := database.GetDB()

	// Find employer by code
	var employer models.PensionEmployer
	if err := db.Where("employer_code = ?", req.EmployerCode).First(&employer).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Employer not found"})
		return
	}

	// Build query
	query := db.Model(&models.PensionContributor{}).Where("employer_id = ?", employer.ID)

	// Apply search filter
	if req.SearchTerm != "" {
		searchPattern := "%" + req.SearchTerm + "%"
		query = query.Where("pencom_id ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Count total
	var total int64
	query.Count(&total)

	// Get paginated contributors
	var contributors []models.PensionContributor
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Find(&contributors).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch employees"})
		return
	}

	// Build response
	employees := make([]EmployeeDTO, 0, len(contributors))
	for _, contrib := range contributors {
		// Get fund type
		fundType := ""
		if contrib.CurrentFundTypeID != nil {
			var fundTypeRec models.PensionFundType
			if err := db.Where("id = ?", *contrib.CurrentFundTypeID).First(&fundTypeRec).Error; err == nil {
				fundType = fundTypeRec.Code
			}
		}

		// Get last contribution and total contributed
		var lastContrib models.PensionContributionLog
		var totalContributed float64
		db.Where("contributor_id = ?", contrib.ID).Order("value_date desc").First(&lastContrib)
		db.Model(&models.PensionContributionLog{}).Where("contributor_id = ?", contrib.ID).
			Select("COALESCE(SUM(amount), 0)").Scan(&totalContributed)

		var lastContribDate *time.Time
		if lastContrib.ID != uuid.Nil {
			lastContribDate = &lastContrib.ValueDate
		}

		employees = append(employees, EmployeeDTO{
			ID:               contrib.ID,
			PencomID:         contrib.PencomID,
			FullName:         contrib.FirstName + " " + contrib.LastName,
			DateOfBirth:      contrib.DateOfBirth,
			CurrentFundType:  fundType,
			LastContribution: lastContribDate,
			TotalContributed: totalContributed,
		})
	}

	response := GetEmployeesResponse{
		Employees: employees,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	ctx.JSON(http.StatusOK, response)
}
