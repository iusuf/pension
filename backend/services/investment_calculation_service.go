package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
	"pensionapp/backend/database"
	"pensionapp/backend/models"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

// InvestmentCalculationService handles all investment calculations
type InvestmentCalculationService struct {
	db          *gorm.DB
	kafkaWriter *kafka.Writer
}

// NewInvestmentCalculationService creates a new service instance
func NewInvestmentCalculationService(kafkaWriter *kafka.Writer) *InvestmentCalculationService {
	return &InvestmentCalculationService{
		db:          database.DB,
		kafkaWriter: kafkaWriter,
	}
}

// AccrualResult contains calculated interest for a period
type AccrualResult struct {
	TotalAccrual float64         `json:"total_accrual"`
	Details      []AccrualDetail `json:"details"`
}

// AccrualDetail breaks down accrual by rate version
type AccrualDetail struct {
	RateVersionID uuid.UUID `json:"rate_version_id"`
	RateApplied   float64   `json:"rate_applied"`
	Days          int       `json:"days"`
	Accrual       float64   `json:"accrual"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
}

// EarlyTerminationResult contains termination calculation
type EarlyTerminationResult struct {
	Principal       float64    `json:"principal"`
	AccruedInterest float64    `json:"accrued_interest"`
	PenaltyConfigID *uuid.UUID `json:"penalty_config_id"`
	PenaltyPercent  float64    `json:"penalty_percent"`
	PenaltyAmount   float64    `json:"penalty_amount"`
	NetProceeds     float64    `json:"net_proceeds"`
	DaysHeld        int        `json:"days_held"`
	DaysRemaining   int        `json:"days_remaining"`
}

// ==========================================
// RATE MANAGEMENT
// ==========================================

// GetEffectiveRate returns the rate that was active at a specific point in time
func (s *InvestmentCalculationService) GetEffectiveRate(rateID uuid.UUID, asOf time.Time) (*models.InvestmentRateVersion, error) {
	var version models.InvestmentRateVersion
	err := s.db.Where("rate_id = ?", rateID).
		Where("effective_from <= ?", asOf).
		Where("effective_to IS NULL OR effective_to > ?", asOf).
		Order("effective_from DESC").
		First(&version).Error

	if err != nil {
		return nil, fmt.Errorf("no rate version found for rate %s at %s", rateID, asOf)
	}
	return &version, nil
}

// GetRateVersionsForPeriod returns all rate versions active during a period
func (s *InvestmentCalculationService) GetRateVersionsForPeriod(rateID uuid.UUID, fromDate, toDate time.Time) ([]models.InvestmentRateVersion, error) {
	var versions []models.InvestmentRateVersion

	// Versions that overlap with [fromDate, toDate]
	err := s.db.Where("rate_id = ?", rateID).
		Where("effective_from < ?", toDate).
		Where("effective_to IS NULL OR effective_to > ?", fromDate).
		Order("effective_from ASC").
		Find(&versions).Error

	return versions, err
}

// CreateRateVersion creates a new rate version and publishes Kafka event
func (s *InvestmentCalculationService) CreateRateVersion(
	rateID uuid.UUID,
	value float64,
	effectiveFrom time.Time,
	approvalRef string,
	changeReason string,
) (*models.InvestmentRateVersion, error) {

	// 1. Close the current active version
	var currentVersion models.InvestmentRateVersion
	err := s.db.Where("rate_id = ? AND effective_to IS NULL", rateID).First(&currentVersion).Error

	var oldVersionID *uuid.UUID
	if err == nil {
		// Close the old version
		currentVersion.EffectiveTo = &effectiveFrom
		s.db.Save(&currentVersion)
		oldVersionID = &currentVersion.ID
	}

	// 2. Create new version
	newVersion := models.InvestmentRateVersion{
		RateID:          rateID,
		Value:           value,
		EffectiveFrom:   effectiveFrom,
		ApprovalRef:     approvalRef,
		ChangeReason:    changeReason,
		PreviousVersion: oldVersionID,
	}

	if err := s.db.Create(&newVersion).Error; err != nil {
		return nil, err
	}

	// 3. Calculate impact
	impact := s.calculateRateChangeImpact(rateID)

	// 4. Log rate change event
	event := models.InvestmentRateChangeEvent{
		RateID:             rateID,
		OldVersionID:       oldVersionID,
		NewVersionID:       newVersion.ID,
		ChangeType:         "MANUAL",
		EffectiveTimestamp: effectiveFrom,
		ImpactSummary:      impact,
	}
	s.db.Create(&event)

	// 5. Publish Kafka event
	if s.kafkaWriter != nil {
		s.publishRateChangeEvent(rateID, oldVersionID, newVersion.ID, impact)
	}

	return &newVersion, nil
}

// ==========================================
// ACCRUAL CALCULATIONS
// ==========================================

// CalculateAccrual computes interest for a period, handling mid-period rate changes
func (s *InvestmentCalculationService) CalculateAccrual(
	investment *models.Investment,
	fromDate, toDate time.Time,
) (*AccrualResult, error) {

	result := &AccrualResult{
		Details: []AccrualDetail{},
	}

	// 1. Get all rate versions that were active during this period
	versions, err := s.GetRateVersionsForPeriod(investment.RateID, fromDate, toDate)
	if err != nil {
		return nil, err
	}

	if len(versions) == 0 {
		return nil, errors.New("no rate versions found for period")
	}

	// 2. Get rate details for day count convention
	var rate models.InvestmentRate
	if err := s.db.Preload("DayCountConvention").First(&rate, investment.RateID).Error; err != nil {
		return nil, err
	}

	// 3. Prorate calculation for each sub-period
	for _, v := range versions {
		periodStart := fromDate
		if v.EffectiveFrom.After(fromDate) {
			periodStart = v.EffectiveFrom
		}

		periodEnd := toDate
		if v.EffectiveTo != nil && v.EffectiveTo.Before(toDate) {
			periodEnd = *v.EffectiveTo
		}

		days := periodEnd.Sub(periodStart).Hours() / 24
		dayCountFraction := s.getDayCountFraction(rate.DayCountConvention.Code, days)

		periodAccrual := investment.CurrentPrincipal * v.Value * dayCountFraction
		result.TotalAccrual += periodAccrual

		result.Details = append(result.Details, AccrualDetail{
			RateVersionID: v.ID,
			RateApplied:   v.Value,
			Days:          int(math.Ceil(days)),
			Accrual:       periodAccrual,
			PeriodStart:   periodStart,
			PeriodEnd:     periodEnd,
		})
	}

	return result, nil
}

// getDayCountFraction calculates the year fraction based on convention (from DB)
func (s *InvestmentCalculationService) getDayCountFraction(conventionCode string, days float64) float64 {
	var convention models.DayCountConvention
	if err := s.db.Where("code = ?", conventionCode).First(&convention).Error; err != nil {
		// Fallback if not found
		return days / 365.0
	}

	return days / float64(convention.Denominator)
}

// ==========================================
// EARLY TERMINATION
// ==========================================

// CalculateEarlyTermination computes proceeds with penalty from database config
func (s *InvestmentCalculationService) CalculateEarlyTermination(
	investmentID uuid.UUID,
	terminationDate time.Time,
) (*EarlyTerminationResult, error) {

	// 1. Get investment
	var investment models.Investment
	if err := s.db.Preload("Rate").First(&investment, investmentID).Error; err != nil {
		return nil, errors.New("investment not found")
	}

	// 2. Calculate accrued interest to termination date
	accrual, err := s.CalculateAccrual(&investment, investment.SettlementDate, terminationDate)
	if err != nil {
		return nil, err
	}

	// 3. Calculate days held
	daysHeld := int(terminationDate.Sub(investment.SettlementDate).Hours() / 24)
	daysTotal := int(investment.MaturityDate.Sub(investment.SettlementDate).Hours() / 24)
	daysRemaining := daysTotal - daysHeld

	// 4. Get penalty config from database (ZERO HARDCODING)
	var penaltyConfig models.InvestmentPenaltyConfig
	err = s.db.Where("tenant_id = ?", investment.TenantID).
		Where("min_holding_days <= ? AND max_holding_days >= ?", daysHeld, daysHeld).
		Where("effective_from <= ?", terminationDate).
		Where("effective_to IS NULL OR effective_to > ?", terminationDate).
		Order("effective_from DESC").
		First(&penaltyConfig).Error

	var penaltyPercent, penaltyAmount float64
	var penaltyConfigID *uuid.UUID

	if err == nil {
		penaltyConfigID = &penaltyConfig.ID
		penaltyPercent = penaltyConfig.PenaltyPercent

		switch penaltyConfig.PenaltyType {
		case "PERCENT_PRINCIPAL":
			penaltyAmount = investment.CurrentPrincipal * penaltyPercent
		case "PERCENT_INTEREST":
			penaltyAmount = accrual.TotalAccrual * penaltyPercent
		case "FLAT":
			penaltyAmount = penaltyPercent // In this case, PenaltyPercent is the flat amount
		default:
			penaltyAmount = investment.CurrentPrincipal * penaltyPercent
		}
	}

	netProceeds := investment.CurrentPrincipal + accrual.TotalAccrual - penaltyAmount

	return &EarlyTerminationResult{
		Principal:       investment.CurrentPrincipal,
		AccruedInterest: accrual.TotalAccrual,
		PenaltyConfigID: penaltyConfigID,
		PenaltyPercent:  penaltyPercent * 100, // Convert to percentage
		PenaltyAmount:   penaltyAmount,
		NetProceeds:     netProceeds,
		DaysHeld:        daysHeld,
		DaysRemaining:   daysRemaining,
	}, nil
}

// ExecuteEarlyTermination terminates and records the transaction
func (s *InvestmentCalculationService) ExecuteEarlyTermination(
	investmentID uuid.UUID,
	terminationDate time.Time,
	reason string,
	approvedByID *uuid.UUID,
	notes string,
) (*models.InvestmentTermination, error) {

	// Calculate first
	result, err := s.CalculateEarlyTermination(investmentID, terminationDate)
	if err != nil {
		return nil, err
	}

	// Create termination record
	termination := models.InvestmentTermination{
		InvestmentID:      investmentID,
		TerminationDate:   terminationDate,
		TerminationReason: reason,
		DaysHeld:          result.DaysHeld,
		DaysRemaining:     result.DaysRemaining,
		Principal:         result.Principal,
		AccruedInterest:   result.AccruedInterest,
		PenaltyConfigID:   result.PenaltyConfigID,
		PenaltyPercent:    result.PenaltyPercent / 100,
		PenaltyAmount:     result.PenaltyAmount,
		NetProceeds:       result.NetProceeds,
		ApprovedByID:      approvedByID,
		ApprovalNotes:     notes,
	}

	if err := s.db.Create(&termination).Error; err != nil {
		return nil, err
	}

	// Update investment status
	s.db.Model(&models.Investment{}).Where("id = ?", investmentID).Updates(map[string]interface{}{
		"status":             "TERMINATED",
		"termination_date":   terminationDate,
		"termination_reason": reason,
		"penalty_amount":     result.PenaltyAmount,
		"net_proceeds":       result.NetProceeds,
	})

	// Publish Kafka event
	if s.kafkaWriter != nil {
		s.publishInvestmentEvent("investment.terminated", investmentID, map[string]interface{}{
			"reason":       reason,
			"net_proceeds": result.NetProceeds,
			"penalty":      result.PenaltyAmount,
		})
	}

	return &termination, nil
}

// ==========================================
// REINVESTMENT
// ==========================================

// ProcessReinvestment handles periodic reinvestment
func (s *InvestmentCalculationService) ProcessReinvestment(
	investmentID uuid.UUID,
	reinvestmentDate time.Time,
) (*models.ReinvestmentTransaction, error) {

	var investment models.Investment
	if err := s.db.First(&investment, investmentID).Error; err != nil {
		return nil, err
	}

	// Calculate interest since last reinvestment
	lastDate := investment.LastReinvestmentDate
	if lastDate == nil || lastDate.IsZero() {
		lastDate = &investment.SettlementDate
	}

	accrual, err := s.CalculateAccrual(&investment, *lastDate, reinvestmentDate)
	if err != nil {
		return nil, err
	}

	principalBefore := investment.CurrentPrincipal

	tx := models.ReinvestmentTransaction{
		InvestmentID:     investmentID,
		ReinvestmentDate: reinvestmentDate,
		ReinvestmentType: investment.ReinvestmentType,
		InterestAmount:   accrual.TotalAccrual,
		PrincipalBefore:  principalBefore,
	}

	switch investment.ReinvestmentType {
	case "ACCUMULATE":
		// Add interest to principal for compounding
		investment.CurrentPrincipal += accrual.TotalAccrual
		tx.PrincipalAfter = investment.CurrentPrincipal

	case "DISTRIBUTE":
		// Interest paid out, principal unchanged
		tx.PrincipalAfter = principalBefore
		// Create distribution record (not implemented here)

	case "ROLLOVER":
		// At maturity, create new investment
		if reinvestmentDate.After(investment.MaturityDate) || reinvestmentDate.Equal(investment.MaturityDate) {
			newInvestmentID, _ := s.createRolloverInvestment(&investment, principalBefore+accrual.TotalAccrual)
			tx.NewInvestmentID = newInvestmentID
			tx.PrincipalAfter = 0 // Original investment closed
			investment.Status = "ROLLED_OVER"
		} else {
			tx.PrincipalAfter = principalBefore
		}
	}

	investment.LastReinvestmentDate = &reinvestmentDate
	investment.AccruedInterest = 0 // Reset after reinvestment
	s.db.Save(&investment)

	if err := s.db.Create(&tx).Error; err != nil {
		return nil, err
	}

	// Publish Kafka event
	if s.kafkaWriter != nil {
		s.publishInvestmentEvent("investment.reinvested", investmentID, map[string]interface{}{
			"type":          investment.ReinvestmentType,
			"interest":      accrual.TotalAccrual,
			"new_principal": tx.PrincipalAfter,
		})
	}

	return &tx, nil
}

func (s *InvestmentCalculationService) createRolloverInvestment(original *models.Investment, amount float64) (*uuid.UUID, error) {
	newInvestment := models.Investment{
		TenantID:              original.TenantID,
		FundID:                original.FundID,
		InstrumentID:          original.InstrumentID,
		RateID:                original.RateID,
		TradeDate:             time.Now(),
		SettlementDate:        time.Now().Add(48 * time.Hour),       // T+2
		MaturityDate:          time.Now().Add(365 * 24 * time.Hour), // 1 year default
		FaceValue:             amount,
		PurchasePrice:         amount,
		CurrentPrincipal:      amount,
		ReinvestmentType:      original.ReinvestmentType,
		ReinvestmentFrequency: original.ReinvestmentFrequency,
		AutoRollover:          original.AutoRollover,
		Status:                "PENDING",
	}

	if err := s.db.Create(&newInvestment).Error; err != nil {
		return nil, err
	}

	return &newInvestment.ID, nil
}

// ==========================================
// DAILY ACCRUAL JOB
// ==========================================

// RunDailyAccrualJob processes daily accruals for all active investments
func (s *InvestmentCalculationService) RunDailyAccrualJob(asOfDate time.Time) (int, error) {
	var investments []models.Investment
	s.db.Where("status = 'ACTIVE'").Find(&investments)

	processed := 0
	for _, inv := range investments {
		// Get today's effective rate
		rate, err := s.GetEffectiveRate(inv.RateID, asOfDate)
		if err != nil {
			continue
		}

		// Get day count convention
		var rateObj models.InvestmentRate
		s.db.Preload("DayCountConvention").First(&rateObj, inv.RateID)

		dayFraction := s.getDayCountFraction(rateObj.DayCountConvention.Code, 1.0)
		dailyAccrual := inv.CurrentPrincipal * rate.Value * dayFraction

		// Insert accrual record
		accrual := models.InvestmentAccrual{
			InvestmentID:      inv.ID,
			AccrualDate:       asOfDate,
			RateVersionID:     rate.ID,
			RateApplied:       rate.Value,
			PrincipalBalance:  inv.CurrentPrincipal,
			DailyAccrual:      dailyAccrual,
			CumulativeAccrual: inv.AccruedInterest + dailyAccrual,
			DayCountFraction:  dayFraction,
		}
		s.db.Create(&accrual)

		// Update investment running total
		inv.AccruedInterest += dailyAccrual
		s.db.Save(&inv)

		processed++
	}

	// Publish Kafka event
	if s.kafkaWriter != nil {
		s.publishAccrualEvent(asOfDate, processed)
	}

	return processed, nil
}

// ==========================================
// KAFKA EVENT PUBLISHING
// ==========================================

func (s *InvestmentCalculationService) calculateRateChangeImpact(rateID uuid.UUID) []byte {
	var count int64
	var totalPrincipal float64

	s.db.Model(&models.Investment{}).
		Where("rate_id = ? AND status = 'ACTIVE'", rateID).
		Count(&count)

	s.db.Model(&models.Investment{}).
		Where("rate_id = ? AND status = 'ACTIVE'", rateID).
		Select("COALESCE(SUM(current_principal), 0)").
		Scan(&totalPrincipal)

	impact := map[string]interface{}{
		"affected_investments": count,
		"total_principal":      totalPrincipal,
	}

	data, _ := json.Marshal(impact)
	return data
}

func (s *InvestmentCalculationService) publishRateChangeEvent(rateID uuid.UUID, oldVersionID *uuid.UUID, newVersionID uuid.UUID, impact []byte) {
	if s.kafkaWriter == nil {
		return
	}

	event := map[string]interface{}{
		"event_type":     "rate.changed",
		"rate_id":        rateID,
		"old_version_id": oldVersionID,
		"new_version_id": newVersionID,
		"impact":         string(impact),
		"timestamp":      time.Now().UTC(),
	}

	data, _ := json.Marshal(event)

	s.kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "investment.rates",
			Key:   []byte(rateID.String()),
			Value: data,
		},
	)
}

func (s *InvestmentCalculationService) publishInvestmentEvent(eventType string, investmentID uuid.UUID, details map[string]interface{}) {
	if s.kafkaWriter == nil {
		return
	}

	event := map[string]interface{}{
		"event_type":    eventType,
		"investment_id": investmentID,
		"details":       details,
		"timestamp":     time.Now().UTC(),
	}

	data, _ := json.Marshal(event)

	s.kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "investment.lifecycle",
			Key:   []byte(investmentID.String()),
			Value: data,
		},
	)
}

func (s *InvestmentCalculationService) publishAccrualEvent(date time.Time, count int) {
	if s.kafkaWriter == nil {
		return
	}

	event := map[string]interface{}{
		"event_type":            "accrual.daily",
		"date":                  date.Format("2006-01-02"),
		"investments_processed": count,
		"timestamp":             time.Now().UTC(),
	}

	data, _ := json.Marshal(event)

	s.kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "investment.accruals",
			Key:   []byte(date.Format("2006-01-02")),
			Value: data,
		},
	)
}
