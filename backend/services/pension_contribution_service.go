package services

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"go.temporal.io/sdk/client"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PensionContributionService struct {
	kafkaWriter *kafka.Writer
	db          *gorm.DB
	temporal    client.Client
}

func NewPensionContributionService(db *gorm.DB, temporalClient client.Client) *PensionContributionService {
	// Initialize Kafka Writer
	// In production, broker addresses come from config
	return &PensionContributionService{
		db:       db,
		temporal: temporalClient,
		kafkaWriter: &kafka.Writer{
			Addr:     kafka.TCP("localhost:9092"),
			Topic:    "pension.contributions",
			Balancer: &kafka.LeastBytes{},
			// Wait for leader election?
		},
	}
}

// ContributionPayload moved to models

// ProcessBatchIngestion accepts a batch, saves to DB, and triggers compliance workflow
func (s *PensionContributionService) ProcessBatchIngestion(contributions []models.ContributionPayload, tenantID uuid.UUID, userID uuid.UUID) (uuid.UUID, error) {
	batchID := uuid.New()

	// 1. Prepare items JSON
	// This assumes simple JSONB storage for items. In real scaling, this would be a separate table.
	// For < 1000 items, JSONB is fine.
	itemsJSON, err := json.Marshal(contributions)
	if err != nil {
		return uuid.Nil, err
	}

	// 2. Save Batch to Database
	batch := models.ContributionBatch{
		ID:          batchID,
		TenantID:    tenantID,
		Status:      "pending",
		SubmittedBy: userID,
		SubmittedAt: time.Now(),
		Items:       datatypes.JSON(itemsJSON), // Ensure JSONB driver compatibility or helper
	}

	if err := s.db.Create(&batch).Error; err != nil {
		log.Printf("Failed to save contribution batch: %v", err)
		return uuid.Nil, errors.New("failed to save batch")
	}

	// 3. Trigger Temporal Workflow (Compliance Check)
	if s.temporal != nil {
		workflowOptions := client.StartWorkflowOptions{
			ID:        "compliance-batch-" + batchID.String(),
			TaskQueue: "regulation-queue", // Must match worker
		}

		// Use anonymous struct or map to avoid importing workflows package
		workflowInput := struct {
			BatchID  uuid.UUID
			TenantID uuid.UUID
		}{
			BatchID:  batchID,
			TenantID: tenantID,
		}

		we, err := s.temporal.ExecuteWorkflow(context.Background(), workflowOptions, "ComplianceBatchWorkflow", workflowInput)
		if err != nil {
			log.Printf("Failed to start compliance workflow: %v", err)
			// Return error so controller knows it failed to start processing
			return batchID, errors.New("failed to start compliance workflow")
		}
		log.Printf("Started compliance workflow: ID=%s RunID=%s", we.GetID(), we.GetRunID())
	} else {
		log.Println("Warning: Temporal client not available, skipping workflow trigger")
		return batchID, errors.New("temporal client not available")
	}

	// 4. Kafka Write is now handled by the Workflow Activity (ProcessBatchActivity)
	// We just return the batchID as accepted.

	// 4. Kafka Write (Legacy/Parallel - or maybe moved to Workflow?)
	// For now, let's DISABLE direct Kafka write to ensure we rely on the workflow to approve it first.
	// If workflow approves, it should trigger the 'ProcessBatchActivity' which can write to Kafka.

	/*
		var messages []kafka.Message
		for _, c := range contributions {
			c.BatchID = batchID
			payloadBytes, _ := json.Marshal(c)
			messages = append(messages, kafka.Message{
				Key:   []byte(c.ContributorID.String()),
				Value: payloadBytes,
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.kafkaWriter.WriteMessages(ctx, messages...); err != nil {
			log.Printf("Failed to write batch to kafka: %v", err)
		}
	*/

	return batchID, nil
}

// Close closes the writer
func (s *PensionContributionService) Close() error {
	return s.kafkaWriter.Close()
}
