package controllers

import (
	"net/http"
	"pensionapp/backend/database"
	"pensionapp/backend/services"

	"github.com/gin-gonic/gin"
)

// GetPensionSchedules returns all pension workflow schedules
func GetPensionSchedules(c *gin.Context) {
	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	schedules, err := svc.ListSchedules(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"schedules": schedules})
}

// SeedPensionSchedules seeds default schedules to database
func SeedPensionSchedules(c *gin.Context) {
	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	if err := svc.SeedDefaultSchedules(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Default schedules seeded to database"})
}

// InitializePensionSchedules creates all pension schedules in Temporal
func InitializePensionSchedules(c *gin.Context) {
	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	err = svc.InitializePensionSchedules(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedules initialized in Temporal successfully"})
}

// TriggerPensionSchedule triggers a schedule immediately
func TriggerPensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	err = svc.TriggerSchedule(c.Request.Context(), scheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedule triggered successfully"})
}

// PausePensionSchedule pauses a schedule
func PausePensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	err = svc.PauseSchedule(c.Request.Context(), scheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedule paused"})
}

// ResumePensionSchedule resumes a schedule
func ResumePensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	err = svc.ResumeSchedule(c.Request.Context(), scheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedule resumed"})
}

// UpdatePensionSchedule updates a schedule's cron expression or enabled status
func UpdatePensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	var req struct {
		CronExpr  string `json:"cron_expr"`
		IsEnabled *bool  `json:"is_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	updates := make(map[string]interface{})
	if req.CronExpr != "" {
		updates["cron_expr"] = req.CronExpr
	}
	if req.IsEnabled != nil {
		updates["is_enabled"] = *req.IsEnabled
	}

	if err := svc.UpdateSchedule(scheduleID, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedule updated"})
}

// GetPensionSchedule returns a single schedule by ID
func GetPensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	schedule, err := svc.GetSchedule(scheduleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Schedule not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"schedule": schedule})
}

// CreatePensionSchedule creates a new workflow schedule
func CreatePensionSchedule(c *gin.Context) {
	var req struct {
		ScheduleID   string `json:"schedule_id" binding:"required"`
		WorkflowType string `json:"workflow_type" binding:"required"`
		Description  string `json:"description"`
		CronExpr     string `json:"cron_expr" binding:"required"`
		TaskQueue    string `json:"task_queue"`
		IsEnabled    bool   `json:"is_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	// Default task queue
	taskQueue := req.TaskQueue
	if taskQueue == "" {
		taskQueue = "pension-task-queue"
	}

	schedule, err := svc.CreateSchedule(req.ScheduleID, req.WorkflowType, req.Description, req.CronExpr, taskQueue, req.IsEnabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Schedule created", "schedule": schedule})
}

// DeletePensionSchedule removes a schedule
func DeletePensionSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	err = svc.DeleteSchedule(c.Request.Context(), scheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Schedule deleted"})
}

// GetAccrualErrors returns recent accrual errors
func GetAccrualErrors(c *gin.Context) {
	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Temporal"})
		return
	}
	defer svc.Close()

	errors, err := svc.GetAccrualErrors(100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"errors": errors})
}

// RetryAccrualError triggers a manual retry for a specific error
func RetryAccrualError(c *gin.Context) {
	errorID := c.Param("id")

	svc, err := services.NewScheduleService(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to service"})
		return
	}
	defer svc.Close()

	if err := svc.RetryAccrualError(errorID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Retry initiated"})
}
