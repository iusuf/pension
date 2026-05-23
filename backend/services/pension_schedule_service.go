package services

import (
	"context"
	"fmt"
	"log"
	"pensionapp/backend/config"
	"pensionapp/backend/models"

	"go.temporal.io/sdk/client"
	"gorm.io/gorm"
)

// ScheduleService manages Temporal schedules
type ScheduleService struct {
	client client.Client
	db     *gorm.DB
}

// NewScheduleService creates a new schedule service
func NewScheduleService(db *gorm.DB) (*ScheduleService, error) {
	c, err := client.Dial(client.Options{
		HostPort:  config.AppConfig.TemporalHostPort,
		Namespace: config.AppConfig.TemporalNamespace,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Temporal: %w", err)
	}
	return &ScheduleService{client: c, db: db}, nil
}

// Close closes the Temporal client connection
func (s *ScheduleService) Close() {
	if s.client != nil {
		s.client.Close()
	}
}

// SeedDefaultSchedules seeds the database with default workflow schedules if empty
func (s *ScheduleService) SeedDefaultSchedules() error {
	var count int64
	s.db.Model(&models.PensionWorkflowSchedule{}).Count(&count)

	if count == 0 {
		log.Println("Seeding default workflow schedules...")
		defaults := models.DefaultWorkflowSchedules()
		for _, sched := range defaults {
			if err := s.db.Create(&sched).Error; err != nil {
				log.Printf("Failed to seed schedule %s: %v", sched.ScheduleID, err)
			}
		}
		log.Printf("Seeded %d default schedules", len(defaults))
	}
	return nil
}

// GetSchedulesFromDB returns all schedules from the database
func (s *ScheduleService) GetSchedulesFromDB() ([]models.PensionWorkflowSchedule, error) {
	var schedules []models.PensionWorkflowSchedule
	if err := s.db.Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

// GetSchedule returns a single schedule by ID
func (s *ScheduleService) GetSchedule(scheduleID string) (*models.PensionWorkflowSchedule, error) {
	var schedule models.PensionWorkflowSchedule
	if err := s.db.Where("schedule_id = ?", scheduleID).First(&schedule).Error; err != nil {
		return nil, err
	}
	return &schedule, nil
}

// CreateSchedule creates a new workflow schedule in DB and optionally in Temporal
func (s *ScheduleService) CreateSchedule(scheduleID, workflowType, description, cronExpr, taskQueue string, isEnabled bool) (*models.PensionWorkflowSchedule, error) {
	schedule := models.PensionWorkflowSchedule{
		ScheduleID:   scheduleID,
		WorkflowType: workflowType,
		Description:  description,
		CronExpr:     cronExpr,
		TaskQueue:    taskQueue,
		IsEnabled:    isEnabled,
		Status:       "NOT_CREATED",
	}

	if err := s.db.Create(&schedule).Error; err != nil {
		return nil, fmt.Errorf("failed to create schedule in DB: %w", err)
	}

	// If enabled, also create in Temporal
	if isEnabled {
		ctx := context.Background()
		_, err := s.client.ScheduleClient().Create(ctx, client.ScheduleOptions{
			ID: scheduleID,
			Spec: client.ScheduleSpec{
				CronExpressions: []string{cronExpr},
			},
			Action: &client.ScheduleWorkflowAction{
				ID:        scheduleID,
				Workflow:  workflowType,
				TaskQueue: taskQueue,
			},
		})
		if err != nil {
			log.Printf("Warning: Failed to create schedule in Temporal: %v", err)
			s.db.Model(&schedule).Update("status", "ERROR")
		} else {
			s.db.Model(&schedule).Update("status", "ACTIVE")
		}
	}

	return &schedule, nil
}

// InitializePensionSchedules creates all pension schedules in Temporal from DB
func (s *ScheduleService) InitializePensionSchedules(ctx context.Context) error {
	schedules, err := s.GetSchedulesFromDB()
	if err != nil {
		return fmt.Errorf("failed to get schedules from DB: %w", err)
	}

	for _, sched := range schedules {
		if !sched.IsEnabled {
			continue
		}

		log.Printf("Creating schedule: %s - %s", sched.ScheduleID, sched.Description)

		_, err := s.client.ScheduleClient().Create(ctx, client.ScheduleOptions{
			ID: sched.ScheduleID,
			Spec: client.ScheduleSpec{
				CronExpressions: []string{sched.CronExpr},
			},
			Action: &client.ScheduleWorkflowAction{
				ID:        sched.ScheduleID,
				Workflow:  sched.WorkflowType,
				TaskQueue: sched.TaskQueue,
			},
		})

		if err != nil {
			log.Printf("Failed to create schedule %s: %v (may already exist)", sched.ScheduleID, err)
			// Update status in DB
			s.db.Model(&sched).Update("status", "ERROR")
			continue
		}

		// Update status in DB
		s.db.Model(&sched).Update("status", "ACTIVE")
		log.Printf("Created schedule: %s", sched.ScheduleID)
	}

	return nil
}

// ListSchedules returns all pension schedules with status from Temporal
func (s *ScheduleService) ListSchedules(ctx context.Context) ([]map[string]interface{}, error) {
	schedules, err := s.GetSchedulesFromDB()
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, sched := range schedules {
		handle := s.client.ScheduleClient().GetHandle(ctx, sched.ScheduleID)
		desc, err := handle.Describe(ctx)

		info := map[string]interface{}{
			"id":          sched.ID,
			"schedule_id": sched.ScheduleID,
			"description": sched.Description,
			"cron":        sched.CronExpr,
			"workflow":    sched.WorkflowType,
			"task_queue":  sched.TaskQueue,
			"enabled":     sched.IsEnabled,
			"last_run_at": sched.LastRunAt,
		}

		if err == nil && desc != nil {
			info["status"] = "ACTIVE"
			if desc.Schedule.State.Paused {
				info["status"] = "PAUSED"
			}
			// Update DB status
			s.db.Model(&sched).Update("status", info["status"])
		} else {
			info["status"] = "NOT_CREATED"
		}

		result = append(result, info)
	}

	return result, nil
}

// UpdateSchedule updates a schedule in the database and syncs to Temporal
func (s *ScheduleService) UpdateSchedule(scheduleID string, updates map[string]interface{}) error {
	// Update DB first
	if err := s.db.Model(&models.PensionWorkflowSchedule{}).
		Where("schedule_id = ?", scheduleID).
		Updates(updates).Error; err != nil {
		return err
	}

	// If cron changed, update Temporal schedule
	if cronExpr, ok := updates["cron_expr"].(string); ok && cronExpr != "" {
		ctx := context.Background()
		handle := s.client.ScheduleClient().GetHandle(ctx, scheduleID)

		// Update the schedule spec
		err := handle.Update(ctx, client.ScheduleUpdateOptions{
			DoUpdate: func(schedule client.ScheduleUpdateInput) (*client.ScheduleUpdate, error) {
				schedule.Description.Schedule.Spec.CronExpressions = []string{cronExpr}
				return &client.ScheduleUpdate{
					Schedule: &schedule.Description.Schedule,
				}, nil
			},
		})
		if err != nil {
			log.Printf("Warning: Failed to update Temporal schedule %s: %v", scheduleID, err)
			// Continue anyway - DB is updated
		}
	}

	return nil
}

// PauseSchedule pauses a schedule
func (s *ScheduleService) PauseSchedule(ctx context.Context, scheduleID string) error {
	handle := s.client.ScheduleClient().GetHandle(ctx, scheduleID)
	if err := handle.Pause(ctx, client.SchedulePauseOptions{Note: "Paused by user"}); err != nil {
		return err
	}
	return s.UpdateSchedule(scheduleID, map[string]interface{}{"status": "PAUSED"})
}

// ResumeSchedule resumes a schedule
func (s *ScheduleService) ResumeSchedule(ctx context.Context, scheduleID string) error {
	handle := s.client.ScheduleClient().GetHandle(ctx, scheduleID)
	if err := handle.Unpause(ctx, client.ScheduleUnpauseOptions{Note: "Resumed by user"}); err != nil {
		return err
	}
	return s.UpdateSchedule(scheduleID, map[string]interface{}{"status": "ACTIVE"})
}

// TriggerSchedule triggers a schedule immediately
func (s *ScheduleService) TriggerSchedule(ctx context.Context, scheduleID string) error {
	handle := s.client.ScheduleClient().GetHandle(ctx, scheduleID)
	return handle.Trigger(ctx, client.ScheduleTriggerOptions{})
}

// DeleteSchedule deletes a schedule
func (s *ScheduleService) DeleteSchedule(ctx context.Context, scheduleID string) error {
	handle := s.client.ScheduleClient().GetHandle(ctx, scheduleID)
	// Try to delete from Temporal if it exists
	if err := handle.Delete(ctx); err != nil {
		log.Printf("Warning: Schedule %s not found in Temporal when deleting", scheduleID)
	}

	// Delete from DB
	return s.db.Where("schedule_id = ?", scheduleID).Delete(&models.PensionWorkflowSchedule{}).Error
}

// GetAccrualErrors returns recent accrual errors
func (s *ScheduleService) GetAccrualErrors(limit int) ([]models.InvestmentAccrualError, error) {
	var errors []models.InvestmentAccrualError
	if err := s.db.Preload("Investment").Order("accrual_date desc, created_at desc").Limit(limit).Find(&errors).Error; err != nil {
		return nil, err
	}
	return errors, nil
}

// RetryAccrualError resets an error record to PENDING state for retry
func (s *ScheduleService) RetryAccrualError(errorID string) error {
	return s.db.Model(&models.InvestmentAccrualError{}).
		Where("id = ?", errorID).
		Updates(map[string]interface{}{
			"status":      models.AccrualErrorPending,
			"retry_count": 0,
			"error_type":  models.AccrualErrorRetrying, // Mark as manual retry
		}).Error
}
