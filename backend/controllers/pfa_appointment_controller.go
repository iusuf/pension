package controllers

import (
	"net/http"
	"pensionapp/backend/middleware"
	"pensionapp/backend/models"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PFAAppointmentController handles PFA/PFC board appointment endpoints
type PFAAppointmentController struct {
	service *services.PFAAppointmentService
}

// NewPFAAppointmentController creates a new controller instance
func NewPFAAppointmentController() *PFAAppointmentController {
	return &PFAAppointmentController{
		service: services.NewPFAAppointmentService(),
	}
}

// ==========================================
// POSITION TYPES
// ==========================================

// GetPositionTypes returns all board position types
// GET /api/pension/appointments/position-types
func (c *PFAAppointmentController) GetPositionTypes(ctx *gin.Context) {
	positions, err := c.service.GetPositionTypes()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, positions)
}

// SeedPositionTypes initializes standard position types
// POST /api/pension/appointments/position-types/seed
func (c *PFAAppointmentController) SeedPositionTypes(ctx *gin.Context) {
	if err := c.service.SeedPositionTypes(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Position types seeded successfully"})
}

// ==========================================
// APPOINTMENTS
// ==========================================

// CreateAppointment creates a new appointment request
// POST /api/pension/appointments
func (c *PFAAppointmentController) CreateAppointment(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	var input struct {
		PositionTypeID  uuid.UUID  `json:"position_type_id" binding:"required"`
		EmployeeID      *uuid.UUID `json:"employee_id"`  // For internal candidates
		CandidateID     *uuid.UUID `json:"candidate_id"` // For external candidates
		VacancyID       *uuid.UUID `json:"vacancy_id"`
		AppointmentType string     `json:"appointment_type"` // SUBSTANTIVE or ACTING
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.EmployeeID == nil && input.CandidateID == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Either employee_id or candidate_id must be provided"})
		return
	}

	appointment := &models.PFABoardAppointment{
		TenantID:        tenantID,
		PositionTypeID:  input.PositionTypeID,
		EmployeeID:      input.EmployeeID,
		CandidateID:     input.CandidateID,
		VacancyID:       input.VacancyID,
		AppointmentType: input.AppointmentType,
		Status:          models.AppointmentStatusDraft,
	}

	if appointment.AppointmentType == "" {
		appointment.AppointmentType = models.AppointmentTypeSubstantive
	}

	if err := c.service.CreateAppointment(appointment); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, appointment)
}

// GetAppointments returns all appointments for the tenant
// GET /api/pension/appointments
func (c *PFAAppointmentController) GetAppointments(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	appointments, err := c.service.GetAppointmentsByTenant(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, appointments)
}

// GetAppointment returns a single appointment by ID
// GET /api/pension/appointments/:id
func (c *PFAAppointmentController) GetAppointment(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	appointment, err := c.service.GetAppointment(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Appointment not found"})
		return
	}

	ctx.JSON(http.StatusOK, appointment)
}

// ValidateAppointment runs compliance checks on an appointment
// POST /api/pension/appointments/:id/validate
func (c *PFAAppointmentController) ValidateAppointment(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	appointment, err := c.service.GetAppointment(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Appointment not found"})
		return
	}

	var qualResult *services.QualificationCheckResult
	if appointment.IsInternal() {
		qualResult, err = c.service.ValidateInternalCandidate(*appointment.EmployeeID, appointment.PositionTypeID)
	} else {
		qualResult, err = c.service.ValidateExternalCandidate(*appointment.CandidateID, appointment.PositionTypeID)
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Check fit and proper if profile exists
	var fitResult *services.FitAndProperResult
	if appointment.FitAndProperProfileID != nil {
		fitResult, err = c.service.CheckFitAndProper(*appointment.FitAndProperProfileID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"qualification_check": qualResult,
		"fit_and_proper":      fitResult,
		"overall_passed":      qualResult.Passed && (fitResult == nil || fitResult.Passed),
	})
}

// SubmitAppointment submits an appointment for PenCom review
// POST /api/pension/appointments/:id/submit
func (c *PFAAppointmentController) SubmitAppointment(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	if err := c.service.SubmitAppointment(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Appointment submitted for review"})
}

// ApproveAppointment approves an appointment
// PUT /api/pension/appointments/:id/approve
func (c *PFAAppointmentController) ApproveAppointment(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	if err := c.service.UpdateAppointmentStatus(id, models.AppointmentStatusApproved, ""); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Appointment approved"})
}

// RejectAppointment rejects an appointment
// PUT /api/pension/appointments/:id/reject
func (c *PFAAppointmentController) RejectAppointment(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	var input struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateAppointmentStatus(id, models.AppointmentStatusRejected, input.Reason); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Appointment rejected"})
}

// ==========================================
// GAP FIX: PRE-DUTY APPROVAL (PENCOM 3.3.4)
// ==========================================

// ApprovePreDuty grants pre-duty approval for external candidates
// PUT /api/pension/appointments/:id/pre-duty-approve
func (c *PFAAppointmentController) ApprovePreDuty(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	approverID, err := middleware.GetUserID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"})
		return
	}

	if err := c.service.ApprovePreDuty(id, approverID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Pre-duty approval granted - candidate may now assume duty"})
}

// GetPendingPreDuty returns appointments awaiting pre-duty approval
// GET /api/pension/appointments/pre-duty-pending
func (c *PFAAppointmentController) GetPendingPreDuty(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	appointments, err := c.service.GetPendingPreDutyApprovals(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, appointments)
}

// ==========================================
// GAP FIX: REJECTION ENFORCEMENT (PENCOM 3.3.3)
// ==========================================

// ConfirmVacation confirms a rejected appointee has vacated the position
// PUT /api/pension/appointments/:id/confirm-vacation
func (c *PFAAppointmentController) ConfirmVacation(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment ID"})
		return
	}

	var input struct {
		Notes string `json:"notes"`
	}
	ctx.ShouldBindJSON(&input)

	if err := c.service.ConfirmVacation(id, input.Notes); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Vacation confirmed - enforcement complete"})
}

// GetOverdueEnforcements returns rejected appointments with overdue vacation
// GET /api/pension/appointments/overdue-enforcements
func (c *PFAAppointmentController) GetOverdueEnforcements(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	appointments, err := c.service.GetOverdueEnforcements(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, appointments)
}

// ==========================================
// EXTERNAL CANDIDATES
// ==========================================

// CreateExternalCandidate creates a new external candidate profile
// POST /api/pension/candidates
func (c *PFAAppointmentController) CreateExternalCandidate(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	var candidate models.PFAExternalCandidate
	if err := ctx.ShouldBindJSON(&candidate); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	candidate.TenantID = tenantID

	if err := c.service.CreateExternalCandidate(&candidate); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, candidate)
}

// GetExternalCandidates returns all external candidates for the tenant
// GET /api/pension/candidates
func (c *PFAAppointmentController) GetExternalCandidates(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	candidates, err := c.service.GetExternalCandidatesByTenant(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, candidates)
}

// ValidateCandidate validates a candidate for a specific position
// POST /api/pension/candidates/:id/validate
func (c *PFAAppointmentController) ValidateCandidate(ctx *gin.Context) {
	candidateID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid candidate ID"})
		return
	}

	var input struct {
		PositionTypeID uuid.UUID `json:"position_type_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.ValidateExternalCandidate(candidateID, input.PositionTypeID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// ==========================================
// VACANCIES
// ==========================================

// CreateVacancy creates a new vacancy notification
// POST /api/pension/vacancies
func (c *PFAAppointmentController) CreateVacancy(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	var vacancy models.PFAVacancyNotification
	if err := ctx.ShouldBindJSON(&vacancy); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vacancy.TenantID = tenantID

	if err := c.service.CreateVacancy(&vacancy); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, vacancy)
}

// GetVacancies returns all vacancies for the tenant
// GET /api/pension/vacancies
func (c *PFAAppointmentController) GetVacancies(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	vacancies, err := c.service.GetVacanciesByTenant(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, vacancies)
}

// GetOpenVacancies returns open vacancies for the tenant
// GET /api/pension/vacancies/open
func (c *PFAAppointmentController) GetOpenVacancies(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	vacancies, err := c.service.GetOpenVacancies(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, vacancies)
}

// CheckVacancyCompliance checks if vacancy notification is compliant
// GET /api/pension/vacancies/:id/compliance
func (c *PFAAppointmentController) CheckVacancyCompliance(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vacancy ID"})
		return
	}

	result, err := c.service.CheckVacancyCompliance(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// ==========================================
// FIT AND PROPER
// ==========================================

// CreateFitAndProperProfile creates a fit and proper profile
// POST /api/pension/fit-and-proper
func (c *PFAAppointmentController) CreateFitAndProperProfile(ctx *gin.Context) {
	tenantID, err := middleware.GetTenantID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant"})
		return
	}

	var profile models.PFAFitAndProperProfile
	if err := ctx.ShouldBindJSON(&profile); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile.TenantID = tenantID

	if err := c.service.CreateFitAndProperProfile(&profile); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, profile)
}

// AddReference adds a reference to a fit and proper profile
// POST /api/pension/fit-and-proper/:id/references
func (c *PFAAppointmentController) AddReference(ctx *gin.Context) {
	profileID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile ID"})
		return
	}

	var reference models.PFAReference
	if err := ctx.ShouldBindJSON(&reference); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reference.ProfileID = profileID

	if err := c.service.AddReference(&reference); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, reference)
}

// UpdateReferenceStatus updates the status of a reference
// PUT /api/pension/references/:id/status
func (c *PFAAppointmentController) UpdateReferenceStatus(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reference ID"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
		Notes  string `json:"notes"`
	}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateReferenceStatus(id, input.Status, input.Notes); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Reference status updated"})
}

// CheckFitAndProper runs fit and proper checks on a profile
// GET /api/pension/fit-and-proper/:id/check
func (c *PFAAppointmentController) CheckFitAndProper(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile ID"})
		return
	}

	result, err := c.service.CheckFitAndProper(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// ==========================================
// GAP FIX: TRANSITION PLAN (PENCOM 3.2.2)
// ==========================================

// CreateTransitionPlan generates a transition plan for a planned vacancy
// POST /api/pension/vacancies/:id/transition-plan
func (c *PFAAppointmentController) CreateTransitionPlan(ctx *gin.Context) {
	vacancyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vacancy ID"})
		return
	}

	plan, err := c.service.GenerateTransitionPlan(vacancyID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, plan)
}

// GetTransitionPlan returns the transition plan for a vacancy
// GET /api/pension/vacancies/:id/transition-plan
func (c *PFAAppointmentController) GetTransitionPlan(ctx *gin.Context) {
	vacancyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vacancy ID"})
		return
	}

	plan, err := c.service.GetTransitionPlan(vacancyID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Transition plan not found"})
		return
	}

	ctx.JSON(http.StatusOK, plan)
}

// UpdateTransitionPlan updates a transition plan implementation status
// PUT /api/pension/transition-plans/:id
func (c *PFAAppointmentController) UpdateTransitionPlan(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan ID"})
		return
	}

	var input map[string]interface{}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateTransitionPlan(id, input); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Transition plan updated"})
}
