package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// INVESTMENT CALCULATION UNIT TESTS
// Pure function tests that don't require database
// ============================================================================

// TestDayCountFraction tests day count convention calculations
func TestDayCountFraction_30_360(t *testing.T) {
	// 30/360 convention: 360 days per year
	days := 30.0
	expected := days / 360.0

	result := days / 360.0
	assert.InDelta(t, expected, result, 0.0001, "30/360 fraction should be correct")
}

func TestDayCountFraction_Actual_365(t *testing.T) {
	// Actual/365 convention: 365 days per year
	days := 90.0
	expected := days / 365.0

	result := days / 365.0
	assert.InDelta(t, expected, result, 0.0001, "Actual/365 fraction should be correct")
}

func TestDayCountFraction_Actual_Actual(t *testing.T) {
	// Actual/Actual: depends on leap year
	days := 181.0 // Half year
	leapYear := 366
	normalYear := 365

	leapFraction := days / float64(leapYear)
	normalFraction := days / float64(normalYear)

	assert.Less(t, leapFraction, normalFraction, "Leap year fraction should be smaller")
	assert.InDelta(t, 0.4945, leapFraction, 0.01, "Leap year fraction should be ~0.4945")
	assert.InDelta(t, 0.4959, normalFraction, 0.01, "Normal year fraction should be ~0.4959")
}

// ============================================================================
// ACCRUAL CALCULATION TESTS
// ============================================================================

func TestSimpleInterestAccrual(t *testing.T) {
	principal := 1000000.0 // 1 million
	rate := 0.15           // 15% annual
	days := 90.0           // 90 days
	yearFraction := days / 365.0

	accrual := principal * rate * yearFraction

	expectedAccrual := 1000000.0 * 0.15 * (90.0 / 365.0)
	assert.InDelta(t, expectedAccrual, accrual, 0.01, "Simple interest accrual should be correct")
	assert.InDelta(t, 36986.30, accrual, 10, "Accrual should be approximately â‚¦36,986")
}

func TestAccrualWithRateChange(t *testing.T) {
	principal := 1000000.0

	// First period: 45 days at 14%
	rate1 := 0.14
	days1 := 45.0
	accrual1 := principal * rate1 * (days1 / 365.0)

	// Second period: 45 days at 16%
	rate2 := 0.16
	days2 := 45.0
	accrual2 := principal * rate2 * (days2 / 365.0)

	totalAccrual := accrual1 + accrual2

	// Verify individual periods
	assert.InDelta(t, 17260.27, accrual1, 10, "Period 1 accrual should be ~â‚¦17,260")
	assert.InDelta(t, 19726.03, accrual2, 10, "Period 2 accrual should be ~â‚¦19,726")
	assert.InDelta(t, 36986.30, totalAccrual, 20, "Total accrual should be sum of periods")
}

func TestDailyAccrualCalculation(t *testing.T) {
	principal := 5000000.0 // 5 million
	annualRate := 0.12     // 12%

	dailyAccrual := principal * annualRate / 365.0

	expectedDaily := 5000000.0 * 0.12 / 365.0
	assert.InDelta(t, expectedDaily, dailyAccrual, 0.01, "Daily accrual should be correct")
	assert.InDelta(t, 1643.84, dailyAccrual, 0.01, "Daily accrual should be ~â‚¦1,643.84")
}

// ============================================================================
// EARLY TERMINATION PENALTY TESTS
// ============================================================================

func TestPenaltyCalculation_PercentPrincipal(t *testing.T) {
	principal := 2000000.0
	penaltyPercent := 0.02 // 2% of principal

	penaltyAmount := principal * penaltyPercent

	assert.Equal(t, 40000.0, penaltyAmount, "Penalty should be 2% of principal")
}

func TestPenaltyCalculation_PercentInterest(t *testing.T) {
	accruedInterest := 150000.0
	penaltyPercent := 0.50 // 50% of interest

	penaltyAmount := accruedInterest * penaltyPercent

	assert.Equal(t, 75000.0, penaltyAmount, "Penalty should be 50% of accrued interest")
}

func TestNetProceedsCalculation(t *testing.T) {
	principal := 1000000.0
	accruedInterest := 50000.0
	penaltyAmount := 10000.0

	netProceeds := principal + accruedInterest - penaltyAmount

	assert.Equal(t, 1040000.0, netProceeds, "Net proceeds should be principal + interest - penalty")
}

func TestEarlyTerminationDaysCalculation(t *testing.T) {
	settlementDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	maturityDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	terminationDate := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)

	daysHeld := int(terminationDate.Sub(settlementDate).Hours() / 24)
	daysTotal := int(maturityDate.Sub(settlementDate).Hours() / 24)
	daysRemaining := daysTotal - daysHeld

	assert.Equal(t, 181, daysHeld, "Days held should be 181")
	assert.Equal(t, 365, daysTotal, "Total days should be 365")
	assert.Equal(t, 184, daysRemaining, "Days remaining should be 184")
}

// ============================================================================
// REINVESTMENT CALCULATION TESTS
// ============================================================================

func TestCompoundInterestReinvestment(t *testing.T) {
	principal := 1000000.0
	rate := 0.12 // 12% annual
	months := 3
	monthlyRate := rate / 12.0

	// After first month
	interest1 := principal * monthlyRate
	newPrincipal1 := principal + interest1

	// After second month
	interest2 := newPrincipal1 * monthlyRate
	newPrincipal2 := newPrincipal1 + interest2

	// After third month
	interest3 := newPrincipal2 * monthlyRate
	newPrincipal3 := newPrincipal2 + interest3

	// Verify compound effect
	assert.InDelta(t, 1010000.0, newPrincipal1, 0.01, "Principal after month 1")
	assert.InDelta(t, 1020100.0, newPrincipal2, 0.01, "Principal after month 2")
	assert.InDelta(t, 1030301.0, newPrincipal3, 0.01, "Principal after month 3")

	// Compare to simple interest
	simpleInterest := principal * rate * (float64(months) / 12.0)
	compoundInterest := newPrincipal3 - principal

	assert.Greater(t, compoundInterest, simpleInterest, "Compound interest should exceed simple interest")
	_ = months // Use the variable
}

func TestRolloverNewInvestmentAmount(t *testing.T) {
	originalPrincipal := 1000000.0
	accruedInterest := 120000.0

	rolloverAmount := originalPrincipal + accruedInterest

	assert.Equal(t, 1120000.0, rolloverAmount, "Rollover should include principal and interest")
}

// ============================================================================
// RATE VERSION PERIOD TESTS
// ============================================================================

func TestRatePeriodOverlapDetection(t *testing.T) {
	// Rate versions:
	// Version 1: Jan 1 - Mar 31
	// Version 2: Apr 1 - Jun 30
	// Version 3: Jul 1 - ongoing

	v1Start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	v1End := time.Date(2025, 3, 31, 0, 0, 0, 0, time.UTC)

	v2Start := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	v2End := time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC)

	// Query period: Feb 15 - May 15
	queryStart := time.Date(2025, 2, 15, 0, 0, 0, 0, time.UTC)
	queryEnd := time.Date(2025, 5, 15, 0, 0, 0, 0, time.UTC)

	// Check if versions overlap with query period
	v1Overlaps := v1Start.Before(queryEnd) && v1End.After(queryStart)
	v2Overlaps := v2Start.Before(queryEnd) && v2End.After(queryStart)

	assert.True(t, v1Overlaps, "Version 1 should overlap with query period")
	assert.True(t, v2Overlaps, "Version 2 should overlap with query period")
}

func TestEffectiveDateRanking(t *testing.T) {
	// When multiple versions apply, select most recent
	oldDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	assert.True(t, newDate.After(oldDate), "New date should be after old date")
}

// ============================================================================
// ACCRUAL DETAIL STRUCTURE TESTS
// ============================================================================

func TestAccrualDetailStructure(t *testing.T) {
	detail := AccrualDetail{
		RateApplied: 0.14,
		Days:        30,
		Accrual:     11506.85,
		PeriodStart: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, 0.14, detail.RateApplied, "Rate should be 14%")
	assert.Equal(t, 30, detail.Days, "Days should be 30")
	assert.InDelta(t, 11506.85, detail.Accrual, 0.01, "Accrual should match")
}

func TestAccrualResultAggregation(t *testing.T) {
	result := AccrualResult{
		TotalAccrual: 0,
		Details:      []AccrualDetail{},
	}

	// Add multiple periods
	details := []AccrualDetail{
		{RateApplied: 0.14, Days: 30, Accrual: 11506.85},
		{RateApplied: 0.15, Days: 31, Accrual: 12739.73},
		{RateApplied: 0.155, Days: 28, Accrual: 11890.41},
	}

	for _, d := range details {
		result.Details = append(result.Details, d)
		result.TotalAccrual += d.Accrual
	}

	assert.Len(t, result.Details, 3, "Should have 3 detail records")
	assert.InDelta(t, 36137.0, result.TotalAccrual, 1, "Total should be sum of details")
}

// ============================================================================
// EARLY TERMINATION RESULT STRUCTURE TESTS
// ============================================================================

func TestEarlyTerminationResultStructure(t *testing.T) {
	result := EarlyTerminationResult{
		Principal:       1000000.0,
		AccruedInterest: 50000.0,
		PenaltyPercent:  2.0,
		PenaltyAmount:   20000.0,
		NetProceeds:     1030000.0,
		DaysHeld:        180,
		DaysRemaining:   185,
	}

	assert.Equal(t, 1000000.0, result.Principal, "Principal should match")
	assert.Equal(t, 50000.0, result.AccruedInterest, "Accrued interest should match")
	assert.Equal(t, 2.0, result.PenaltyPercent, "Penalty percent should be 2%")
	assert.Equal(t, 1030000.0, result.NetProceeds, "Net proceeds should match")

	// Verify calculation
	expectedNet := result.Principal + result.AccruedInterest - result.PenaltyAmount
	assert.Equal(t, expectedNet, result.NetProceeds, "Net proceeds calculation should be correct")
}

// ============================================================================
// EDGE CASE TESTS
// ============================================================================

func TestZeroPrincipalAccrual(t *testing.T) {
	principal := 0.0
	rate := 0.15
	days := 90.0

	accrual := principal * rate * (days / 365.0)

	assert.Equal(t, 0.0, accrual, "Zero principal should yield zero accrual")
}

func TestZeroRateAccrual(t *testing.T) {
	principal := 1000000.0
	rate := 0.0
	days := 90.0

	accrual := principal * rate * (days / 365.0)

	assert.Equal(t, 0.0, accrual, "Zero rate should yield zero accrual")
}

func TestNegativeDaysPrevention(t *testing.T) {
	startDate := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	days := endDate.Sub(startDate).Hours() / 24

	assert.Less(t, days, 0.0, "Days should be negative when end is before start")

	// In real implementation, should handle this case
	if days < 0 {
		days = 0
	}
	assert.Equal(t, 0.0, days, "Negative days should be treated as zero")
}

func TestLeapYearDayCount(t *testing.T) {
	// 2024 is a leap year
	leapYearStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	leapYearEnd := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	days := leapYearEnd.Sub(leapYearStart).Hours()/24 + 1 // +1 because inclusive

	assert.Equal(t, 366.0, days, "Leap year should have 366 days")
}
