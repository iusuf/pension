package controllers

import (
	"bytes"
	"io"
	"net/http"
	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/temporal"
	"pensionapp/backend/workflows"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

type ContributionController struct {
	temporalClient client.Client
}

func NewContributionController(t client.Client) *ContributionController {
	return &ContributionController{temporalClient: t}
}

// UploadSchedule handles CSV upload
// POST /api/contributions/upload
func (c *ContributionController) UploadSchedule(ctx *gin.Context) {
	tenantID, _ := uuid.Parse(ctx.GetString("tenant_id"))
	userID, _ := uuid.Parse(ctx.GetString("user_id"))

	file, _, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	// Read content
	buf := new(bytes.Buffer)
	io.Copy(buf, file)
	csvContent := buf.String()

	db := database.GetDB()

	// Create Batch Record
	batch := models.PensionContributionBatch{
		TenantID:    tenantID,
		UploadedBy:  userID,
		Status:      "PENDING",
		Description: ctx.PostForm("description"),
		EmployerID:  tenantID, // Assuming Employer uploads for themselves in this context, or passed in
	}

	// If Admin uploading for employer, get valid EmployerID.
	// For now, defaulting to tenantID if tenant is Employer.
	if empID := ctx.PostForm("employer_id"); empID != "" {
		batch.EmployerID = uuid.MustParse(empID)
	}

	if err := db.Create(&batch).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create batch"})
		return
	}

	// Trigger Workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        "contribution_batch_" + batch.ID.String(),
		TaskQueue: temporal.TaskQueue,
	}

	workflowInput := workflows.ContributionWorkflowInput{
		BatchID:   batch.ID,
		TenantID:  tenantID,
		CSVString: csvContent,
	}

	we, err := c.temporalClient.ExecuteWorkflow(ctx, workflowOptions, workflows.ContributionWorkflow, workflowInput)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start processing"})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{
		"message":     "Batch submitted for processing",
		"batch_id":    batch.ID,
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
	})
}

// GetBatchStatus checks batch status
// GET /api/contributions/batches/:id
func (c *ContributionController) GetBatchStatus(ctx *gin.Context) {
	id := ctx.Param("id")
	var batch models.PensionContributionBatch
	if err := database.GetDB().First(&batch, "id = ?", id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Batch not found"})
		return
	}

	ctx.JSON(http.StatusOK, batch)
}
