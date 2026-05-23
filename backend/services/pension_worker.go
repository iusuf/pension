package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

type PensionWorker struct {
	kafkaReader *kafka.Reader
	redisClient *redis.Client
	opService   *PensionOperationService
}

func NewPensionWorker() *PensionWorker {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:9092"},
		GroupID:  "pension-contribution-group",
		Topic:    "pension.contributions",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &PensionWorker{
		kafkaReader: reader,
		redisClient: rdb,
		opService:   NewPensionOperationService(),
	}
}

func (w *PensionWorker) Start(ctx context.Context) {
	log.Println("Pension Worker Started: Listening for contributions...")
	for {
		m, err := w.kafkaReader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Worker Read Error: %v", err)
			break
		}

		w.processMessage(ctx, m)
	}
}

func (w *PensionWorker) processMessage(ctx context.Context, m kafka.Message) {
	var payload models.ContributionPayload
	if err := json.Unmarshal(m.Value, &payload); err != nil {
		log.Printf("Invalid Message format: %v", err)
		return
	}

	// 1. Get Unit Price (Cache-First)
	unitPrice, err := w.getUnitPrice(ctx, payload.FundID)
	if err != nil {
		log.Printf("Failed to get unit price for Fund %s: %v", payload.FundID, err)
		// Ideally: Push to DLQ (Dead Letter Queue)
		return
	}

	// 2. Calculate Units
	units := payload.Amount / unitPrice

	// 3. DB Transaction
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		// Update RSA
		// We do a raw SQL increment for concurrency safety or optimistic locking
		// Assuming user has an RSA account for this Fund
		var rsa models.PensionRSAAccount
		if err := tx.Where("contributor_id = ? AND fund_id = ?", payload.ContributorID, payload.FundID).First(&rsa).Error; err != nil {
			// Ensure RSA exists (System Policy: Auto-create RSA if missing?)
			rsa = models.PensionRSAAccount{
				ContributorID: payload.ContributorID,
				FundID:        payload.FundID,
				TotalUnits:    0,
				UnitPrice:     0, // Will update
			}
			if err := tx.Create(&rsa).Error; err != nil {
				return err
			}
		}

		rsa.TotalUnits += units
		rsa.CurrentValue = rsa.TotalUnits * unitPrice // Approximate
		rsa.UpdatedAt = time.Now()

		if err := tx.Save(&rsa).Error; err != nil {
			return err
		}

		// Log Contribution
		logEntry := models.PensionContributionLog{
			BatchID:       payload.BatchID,
			ContributorID: payload.ContributorID,
			FundID:        payload.FundID,
			Amount:        payload.Amount,
			UnitPrice:     unitPrice,
			UnitsCreated:  units,
			ValueDate:     payload.ValueDate,
			ProcessedAt:   time.Now(),
			Status:        "COMPLETED",
		}
		if err := tx.Create(&logEntry).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Printf("Failed to process transaction: %v", err)
	} else {
		// log.Printf("Processed Contribution for %s: +%.2f Units", payload.ContributorID, units)
	}
}

func (w *PensionWorker) getUnitPrice(ctx context.Context, fundID uuid.UUID) (float64, error) {
	key := fmt.Sprintf("fund:price:%s", fundID.String())

	// Check Redis
	priceStr, err := w.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		// Cache Miss: Fetch from DB
		var fund models.PensionFund
		if err := database.DB.First(&fund, fundID).Error; err != nil {
			return 0, err
		}

		// Cache for 1 hour
		w.redisClient.Set(ctx, key, fund.UnitPrice, time.Hour)
		return fund.UnitPrice, nil
	} else if err != nil {
		return 0, err
	}

	// Parse
	return strconv.ParseFloat(priceStr, 64)
}
