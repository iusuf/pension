package workflows

import (
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"time"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gorm.io/gorm"
)

type ContributionWorkflowInput struct {
	BatchID   uuid.UUID
	TenantID  uuid.UUID
	CSVString string
}

type parseResult struct {
	Lines       []models.PensionContributionLog
	TotalAmount float64
}

type ContributionActivities struct {
	db *gorm.DB
}

func NewContributionActivities(db *gorm.DB) *ContributionActivities {
	return &ContributionActivities{db: db}
}

func (a *ContributionActivities) ParseAndValidateContributionActivity(ctx context.Context, input ContributionWorkflowInput) (parseResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Parsing contribution batch", "batchID", input.BatchID)

	reader := csv.NewReader(strings.NewReader(input.CSVString))
	csvLines, err := reader.ReadAll()
	if err != nil {
		return parseResult{}, err
	}

	var contributions []models.PensionContributionLog
	var totalAmount float64

	for i, line := range csvLines {
		if i == 0 {
			continue
		}
		if len(line) < 2 {
			continue
		}
		rsaPin := strings.TrimSpace(line[0])
		amountStr := strings.TrimSpace(line[1])
		if rsaPin == "" || amountStr == "" {
			continue
		}
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			continue
		}
		var contributor models.PensionContributor
		if err := a.db.Where("pencom_id = ? AND tenant_id = ?", rsaPin, input.TenantID).First(&contributor).Error; err != nil {
			continue
		}
		fundID := uuid.Nil
		if contributor.CurrentFundTypeID != nil {
			var fund models.PensionFund
			a.db.Where("fund_type_id = ?", contributor.CurrentFundTypeID).First(&fund)
			fundID = fund.ID
		}
		if fundID == uuid.Nil {
			var fund models.PensionFund
			a.db.Where("scheme_id = ?", contributor.SchemeID).First(&fund)
			fundID = fund.ID
		}
		contributions = append(contributions, models.PensionContributionLog{
			ID:            uuid.New(),
			BatchID:       input.BatchID,
			ContributorID: contributor.ID,
			FundID:        fundID,
			Amount:        amount,
			Status:        "VALIDATED",
			ProcessedAt:   time.Now(),
		})
		totalAmount += amount
	}
	return parseResult{Lines: contributions, TotalAmount: totalAmount}, nil
}

func (a *ContributionActivities) PersistContributionLinesActivity(ctx context.Context, batchID uuid.UUID, lines []models.PensionContributionLog, totalAmount float64) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.PensionContributionBatch{}).
			Where("id = ?", batchID).
			Updates(map[string]interface{}{"status": "PROCESSING", "total_amount": totalAmount}).Error; err != nil {
			return err
		}
		if len(lines) > 0 {
			if err := tx.Create(&lines).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *ContributionActivities) UnitizeContributionsActivity(ctx context.Context, batchID uuid.UUID) error {
	var lines []models.PensionContributionLog
	if err := a.db.Where("batch_id = ?", batchID).Find(&lines).Error; err != nil {
		return err
	}
	for _, line := range lines {
		var fund models.PensionFund
		if err := a.db.First(&fund, line.FundID).Error; err != nil {
			continue
		}
		price := fund.UnitPrice
		if price <= 0 {
			price = 1.0
		}
		unitsCreated := line.Amount / price
		line.UnitPrice = price
		line.UnitsCreated = unitsCreated
		line.Status = "COMPLETED"
		line.ValueDate = time.Now()
		a.db.Save(&line)

		var rsa models.PensionRSAAccount
		if err := a.db.FirstOrCreate(&rsa, models.PensionRSAAccount{
			ContributorID: line.ContributorID,
			FundID:        line.FundID,
		}).Error; err == nil {
			rsa.TotalUnits += unitsCreated
			rsa.CurrentValue = rsa.TotalUnits * price
			rsa.UnitPrice = price
			rsa.UpdatedAt = time.Now()
			a.db.Save(&rsa)
		}
	}
	return a.db.Model(&models.PensionContributionBatch{}).
		Where("id = ?", batchID).Update("status", "COMPLETED").Error
}

func ContributionWorkflow(ctx workflow.Context, input ContributionWorkflowInput) error {
	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 5,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	}
	ctx = workflow.WithActivityOptions(ctx, options)

	var activities *ContributionActivities
	var parsed parseResult

	if err := workflow.ExecuteActivity(ctx, activities.ParseAndValidateContributionActivity, input).Get(ctx, &parsed); err != nil {
		return err
	}
	if err := workflow.ExecuteActivity(ctx, activities.PersistContributionLinesActivity, input.BatchID, parsed.Lines, parsed.TotalAmount).Get(ctx, nil); err != nil {
		return err
	}
	if err := workflow.ExecuteActivity(ctx, activities.UnitizeContributionsActivity, input.BatchID).Get(ctx, nil); err != nil {
		return err
	}
	return nil
}
