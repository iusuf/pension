package services

import (
	"fmt"
	"sync"

	"gorm.io/gorm"

	"pensionapp/backend/models"
)

// LookupService provides cached access to all lookup tables
// This eliminates hardcoded status codes and lookup values throughout the application
type LookupService struct {
	db    *gorm.DB
	cache sync.Map // Thread-safe cache for lookup values
}

// NewLookupService creates a new lookup service instance
func NewLookupService(db *gorm.DB) *LookupService {
	return &LookupService{db: db}
}

// ClearCache clears all cached lookup values (useful for testing or after data updates)
func (s *LookupService) ClearCache() {
	s.cache = sync.Map{}
}

// ==========================================
// VIDEO MEETING LOOKUPS
// ==========================================

// GetMeetingStatusByCode retrieves a meeting status by code
func (s *LookupService) GetMeetingStatusByCode(code string) (*models.MeetingStatus, error) {
	cacheKey := "meeting_status_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.MeetingStatus), nil
	}

	var status models.MeetingStatus
	err := s.db.Where("code = ?", code).First(&status).Error
	if err != nil {
		return nil, fmt.Errorf("meeting status '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &status)
	return &status, nil
}

// GetParticipantStatusByCode retrieves a participant status by code
func (s *LookupService) GetParticipantStatusByCode(code string) (*models.ParticipantStatus, error) {
	cacheKey := "participant_status_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.ParticipantStatus), nil
	}

	var status models.ParticipantStatus
	err := s.db.Where("code = ?", code).First(&status).Error
	if err != nil {
		return nil, fmt.Errorf("participant status '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &status)
	return &status, nil
}

// GetMeetingTypeByCode retrieves a meeting type by code
func (s *LookupService) GetMeetingTypeByCode(code string) (*models.MeetingType, error) {
	cacheKey := "meeting_type_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.MeetingType), nil
	}

	var meetingType models.MeetingType
	err := s.db.Where("code = ?", code).First(&meetingType).Error
	if err != nil {
		return nil, fmt.Errorf("meeting type '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &meetingType)
	return &meetingType, nil
}

// ==========================================
// EXAMINATION & SUPERVISION LOOKUPS
// ==========================================

// GetExaminationStatusByCode retrieves an examination status by code
func (s *LookupService) GetExaminationStatusByCode(code string) (string, error) {
	// For now, return the code directly as examinations use string status
	// TODO: Create ExaminationStatus lookup table
	validStatuses := map[string]bool{
		"SCHEDULED":   true,
		"IN_PROGRESS": true,
		"COMPLETED":   true,
		"CANCELLED":   true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid examination status: %s", code)
	}
	return code, nil
}

// GetResponseStatusByCode retrieves a response status by code
func (s *LookupService) GetResponseStatusByCode(code string) (string, error) {
	// For now, return the code directly as responses use string status
	// TODO: Create ResponseStatus lookup table
	validStatuses := map[string]bool{
		"PENDING":   true,
		"SUBMITTED": true,
		"ACCEPTED":  true,
		"REJECTED":  true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid response status: %s", code)
	}
	return code, nil
}

// GetInterventionStatusByCode retrieves an intervention status by code
func (s *LookupService) GetInterventionStatusByCode(code string) (string, error) {
	// For now, return the code directly as interventions use string status
	// TODO: Create InterventionStatus lookup table
	validStatuses := map[string]bool{
		"ORDERED":     true,
		"IMPLEMENTED": true,
		"LIFTED":      true,
		"CANCELLED":   true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid intervention status: %s", code)
	}
	return code, nil
}

// GetFindingSeverityByCode retrieves a finding severity by code
func (s *LookupService) GetFindingSeverityByCode(code string) (string, error) {
	// For now, return the code directly as findings use string severity
	// TODO: Create FindingSeverity lookup table
	validSeverities := map[string]bool{
		"CRITICAL": true,
		"HIGH":     true,
		"MEDIUM":   true,
		"LOW":      true,
	}

	if !validSeverities[code] {
		return "", fmt.Errorf("invalid finding severity: %s", code)
	}
	return code, nil
}

// ==========================================
// DISPUTE & ENFORCEMENT LOOKUPS
// ==========================================

// GetDisputeStatusByCode retrieves a dispute status by code
func (s *LookupService) GetDisputeStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":   true,
		"ONGOING":   true,
		"RESOLVED":  true,
		"DISMISSED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid dispute status: %s", code)
	}
	return code, nil
}

// GetViolationStatusByCode retrieves a violation status by code
func (s *LookupService) GetViolationStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"INVESTIGATION": true,
		"CONFIRMED":     true,
		"DISMISSED":     true,
		"APPEALED":      true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid violation status: %s", code)
	}
	return code, nil
}

// ==========================================
// PENSION OPERATION LOOKUPS
// ==========================================

// GetInstructionStatusByCode retrieves an instruction status by code
func (s *LookupService) GetInstructionStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING_AUTH": true,
		"AUTHORIZED":   true,
		"SETTLED":      true,
		"REJECTED":     true,
		"CANCELLED":    true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid instruction status: %s", code)
	}
	return code, nil
}

// GetCorporateActionStatusByCode retrieves a corporate action status by code
func (s *LookupService) GetCorporateActionStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":   true,
		"PROCESSED": true,
		"FAILED":    true,
		"CANCELLED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid corporate action status: %s", code)
	}
	return code, nil
}

// ==========================================
// CRM LOOKUPS
// ==========================================

// GetQuoteStatusByCode retrieves a quote status by code
func (s *LookupService) GetQuoteStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"DRAFT":    true,
		"SENT":     true,
		"ACCEPTED": true,
		"REJECTED": true,
		"EXPIRED":  true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid quote status: %s", code)
	}
	return code, nil
}

// GetTaskStatusByCode retrieves a task status by code
func (s *LookupService) GetTaskStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":     true,
		"IN_PROGRESS": true,
		"COMPLETED":   true,
		"CANCELLED":   true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid task status: %s", code)
	}
	return code, nil
}

// GetEmailStatusByCode retrieves an email status by code
func (s *LookupService) GetEmailStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING": true,
		"SENT":    true,
		"FAILED":  true,
		"BOUNCED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid email status: %s", code)
	}
	return code, nil
}

// GetSegmentActionStatusByCode retrieves a segment action status by code
func (s *LookupService) GetSegmentActionStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":    true,
		"PROCESSING": true,
		"COMPLETED":  true,
		"FAILED":     true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid segment action status: %s", code)
	}
	return code, nil
}

// ==========================================
// ACCOUNTING LOOKUPS
// ==========================================

// GetJournalStatusByCode retrieves a journal entry status by code
func (s *LookupService) GetJournalStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"DRAFT":  true,
		"POSTED": true,
		"VOID":   true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid journal status: %s", code)
	}
	return code, nil
}

// GetPeriodStatusByCode retrieves a period status by code
func (s *LookupService) GetPeriodStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"OPEN":   true,
		"CLOSED": true,
		"LOCKED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid period status: %s", code)
	}
	return code, nil
}

// ==========================================
// TENANT & USER LOOKUPS
// ==========================================

// GetTenantStatusByCode retrieves a tenant status by code
func (s *LookupService) GetTenantStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"TRIAL":     true,
		"ACTIVE":    true,
		"SUSPENDED": true,
		"CANCELLED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid tenant status: %s", code)
	}
	return code, nil
}

// GetUserStatusByCode retrieves a user status by code
func (s *LookupService) GetUserStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"ACTIVE":    true,
		"INACTIVE":  true,
		"SUSPENDED": true,
		"LOCKED":    true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid user status: %s", code)
	}
	return code, nil
}

// ==========================================
// ENTITY TYPE LOOKUPS
// ==========================================

// GetEntityTypeByCode retrieves an entity type by code
func (s *LookupService) GetEntityTypeByCode(code string) (*models.EntityType, error) {
	cacheKey := "entity_type_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.EntityType), nil
	}

	var entityType models.EntityType
	err := s.db.Where("code = ?", code).First(&entityType).Error
	if err != nil {
		return nil, fmt.Errorf("entity type '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &entityType)
	return &entityType, nil
}

// ==========================================
// FEE STRUCTURE LOOKUPS
// ==========================================

// GetFeeBasisByCode retrieves a fee basis by code
func (s *LookupService) GetFeeBasisByCode(code string) (*models.FeeBasis, error) {
	cacheKey := "fee_basis_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.FeeBasis), nil
	}

	var feeBasis models.FeeBasis
	err := s.db.Where("code = ?", code).First(&feeBasis).Error
	if err != nil {
		return nil, fmt.Errorf("fee basis '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &feeBasis)
	return &feeBasis, nil
}

// GetFundTypeByCode retrieves a fund type by code
func (s *LookupService) GetFundTypeByCode(code string) (*models.FundType, error) {
	cacheKey := "fund_type_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.FundType), nil
	}

	var fundType models.FundType
	err := s.db.Where("code = ?", code).First(&fundType).Error
	if err != nil {
		return nil, fmt.Errorf("fund type '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &fundType)
	return &fundType, nil
}

// ==========================================
// REGULATORY LOOKUPS
// ==========================================

// GetReportTypeByCode retrieves a report type by code
func (s *LookupService) GetReportTypeByCode(code string) (*models.ReportType, error) {
	cacheKey := "report_type_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.ReportType), nil
	}

	var reportType models.ReportType
	err := s.db.Where("code = ?", code).First(&reportType).Error
	if err != nil {
		return nil, fmt.Errorf("report type '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &reportType)
	return &reportType, nil
}

// ==========================================
// INVESTMENT LOOKUPS
// ==========================================

// GetInterestTypeByCode retrieves an interest type by code
func (s *LookupService) GetInterestTypeByCode(code string) (string, error) {
	validTypes := map[string]bool{
		"SIMPLE":   true,
		"COMPOUND": true,
	}

	if !validTypes[code] {
		return "", fmt.Errorf("invalid interest type: %s", code)
	}
	return code, nil
}

// GetRateTypeByCode retrieves a rate type by code
func (s *LookupService) GetRateTypeByCode(code string) (string, error) {
	validTypes := map[string]bool{
		"CBN_MPR":  true,
		"FIXED":    true,
		"LIBOR":    true,
		"TREASURY": true,
	}

	if !validTypes[code] {
		return "", fmt.Errorf("invalid rate type: %s", code)
	}
	return code, nil
}

// GetApprovalStatusByCode retrieves an approval status by code
func (s *LookupService) GetApprovalStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":  true,
		"APPROVED": true,
		"REJECTED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid approval status: %s", code)
	}
	return code, nil
}

// ==========================================
// COUNTRY LOOKUPS
// ==========================================

// GetCountryByCode retrieves a country by code
func (s *LookupService) GetCountryByCode(code string) (*models.Country, error) {
	cacheKey := "country_" + code
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*models.Country), nil
	}

	var country models.Country
	err := s.db.Where("code = ?", code).First(&country).Error
	if err != nil {
		return nil, fmt.Errorf("country '%s' not found: %w", code, err)
	}

	s.cache.Store(cacheKey, &country)
	return &country, nil
}

// ==========================================
// REGULATORY PARAMETERS
// ==========================================

// GetResponseDeadlineDays returns the regulatory deadline for responses (Section 95.2)
func (s *LookupService) GetResponseDeadlineDays() int {
	// TODO: Move to RegulatoryParameter table
	return 30
}

// GetDailyPenaltyRate returns the daily penalty rate for late responses (Section 95.3)
func (s *LookupService) GetDailyPenaltyRate() float64 {
	// TODO: Move to RegulatoryParameter table
	return 500000.00 // N500,000 per day
}

// ==========================================
// VALIDATION LOOKUPS
// ==========================================

// GetValidationStatusByCode retrieves a validation status by code
func (s *LookupService) GetValidationStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":           true,
		"VALIDATED":         true,
		"VALIDATION_FAILED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid validation status: %s", code)
	}
	return code, nil
}

// ==========================================
// COMPLAINT LOOKUPS
// ==========================================

// GetComplaintStatusByCode retrieves a complaint status by code
func (s *LookupService) GetComplaintStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"NEW":         true,
		"ASSIGNED":    true,
		"IN_PROGRESS": true,
		"RESOLVED":    true,
		"CLOSED":      true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid complaint status: %s", code)
	}
	return code, nil
}

// ==========================================
// CONTRIBUTION LOOKUPS
// ==========================================

// GetContributionStatusByCode retrieves a contribution status by code
func (s *LookupService) GetContributionStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"PENDING":   true,
		"COMPLETED": true,
		"FAILED":    true,
		"CANCELLED": true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid contribution status: %s", code)
	}
	return code, nil
}

// ==========================================
// INVESTMENT ROLLOVER LOOKUPS
// ==========================================

// GetInvestmentRolloverStatusByCode retrieves an investment rollover status by code
func (s *LookupService) GetInvestmentRolloverStatusByCode(code string) (string, error) {
	validStatuses := map[string]bool{
		"ACTIVE":      true,
		"ROLLED_OVER": true,
		"MATURED":     true,
		"CANCELLED":   true,
	}

	if !validStatuses[code] {
		return "", fmt.Errorf("invalid investment rollover status: %s", code)
	}
	return code, nil
}
