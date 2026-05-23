package models

import (
	"time"

	"github.com/google/uuid"
)

// ContributionPayload defines the message sent to Kafka/Temporal
type ContributionPayload struct {
	BatchID       uuid.UUID `json:"batch_id"`
	ContributorID uuid.UUID `json:"contributor_id"`
	FundID        uuid.UUID `json:"fund_id"`
	Amount        float64   `json:"amount"`
	ValueDate     time.Time `json:"value_date"`
}
