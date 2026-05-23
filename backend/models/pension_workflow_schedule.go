package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PensionWorkflowSchedule stores scheduled workflow configurations in the database
// These can be managed at runtime without code changes
type PensionWorkflowSchedule struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;index" json:"tenant_id"`
	ScheduleID   string         `gorm:"size:100;uniqueIndex;not null" json:"schedule_id"`
	WorkflowType string         `gorm:"size:100;not null" json:"workflow_type"`
	Description  string         `gorm:"size:500" json:"description"`
	CronExpr     string         `gorm:"size:100;not null" json:"cron_expr"`
	TaskQueue    string         `gorm:"size:100;default:'pension-task-queue'" json:"task_queue"`
	IsEnabled    bool           `gorm:"default:true" json:"is_enabled"`
	Status       string         `gorm:"size:50;default:'NOT_CREATED'" json:"status"` // NOT_CREATED, ACTIVE, PAUSED
	LastRunAt    *time.Time     `json:"last_run_at,omitempty"`
	NextRunAt    *time.Time     `json:"next_run_at,omitempty"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	UpdatedBy    uuid.UUID      `gorm:"type:uuid" json:"updated_by"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// DefaultWorkflowSchedules returns the default pension schedules for seeding
func DefaultWorkflowSchedules() []PensionWorkflowSchedule {
	return []PensionWorkflowSchedule{
		{
			ScheduleID:   "daily-valuation",
			WorkflowType: "DailyValuationWorkflow",
			Description:  "Daily NAV calculation for all funds (5 PM WAT)",
			CronExpr:     "0 16 * * 1-5", // 5 PM WAT = 4 PM UTC, Mon-Fri
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "compliance-batch",
			WorkflowType: "ComplianceBatchWorkflow",
			Description:  "Daily compliance check batch (6 AM WAT)",
			CronExpr:     "0 5 * * 1-5",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "kri-monitoring",
			WorkflowType: "KRIMonitoringWorkflow",
			Description:  "Key Risk Indicator monitoring (8 AM WAT)",
			CronExpr:     "0 7 * * 1-5",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "scheduled-accrual",
			WorkflowType: "ScheduledAccrualWorkflow",
			Description:  "Daily interest accrual for bonds/FDs",
			CronExpr:     "0 23 * * *",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "committee-supervision",
			WorkflowType: "CommitteeSupervisionWorkflow",
			Description:  "Weekly committee compliance check (Monday 9 AM)",
			CronExpr:     "0 8 * * 1",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "regulatory-reporting-rmds",
			WorkflowType: "RegulatoryReportingWorkflow",
			Description:  "Monthly RMDS report generation (1st of month)",
			CronExpr:     "0 6 1 * *",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "control-testing",
			WorkflowType: "ControlTestingWorkflow",
			Description:  "Quarterly control testing (1st of Q)",
			CronExpr:     "0 8 1 1,4,7,10 *",
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
		{
			ScheduleID:   "retry-failed-accruals",
			WorkflowType: "RetryFailedAccrualsWorkflow",
			Description:  "Hourly retry of failed investment accruals",
			CronExpr:     "0 * * * *", // Hourly
			TaskQueue:    "pension-task-queue",
			IsEnabled:    true,
			Status:       "NOT_CREATED",
		},
	}
}
