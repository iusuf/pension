package events

// Event type constants for all domains
// Using constants ensures type safety and discoverability

// Auth domain events
const (
	UserCreated     = "auth.user.created"
	UserUpdated     = "auth.user.updated"
	UserDeleted     = "auth.user.deleted"
	UserLoggedIn    = "auth.user.logged_in"
	UserLoggedOut   = "auth.user.logged_out"
	PasswordChanged = "auth.password.changed"
	PasswordReset   = "auth.password.reset"
)

// Tenant domain events
const (
	TenantCreated   = "tenant.created"
	TenantUpdated   = "tenant.updated"
	TenantSuspended = "tenant.suspended"
	ModuleEnabled   = "tenant.module.enabled"
	ModuleDisabled  = "tenant.module.disabled"
)

// Waste domain events
const (
	CollectionScheduled = "waste.collection.scheduled"
	CollectionStarted   = "waste.collection.started"
	CollectionCompleted = "waste.collection.completed"
	CollectionFailed    = "waste.collection.failed"
	RouteCreated        = "waste.route.created"
	RouteOptimized      = "waste.route.optimized"
	BuildingRegistered  = "waste.building.registered"
	PSPAssigned         = "waste.psp.assigned"
)

// Billing domain events
const (
	InvoiceCreated  = "billing.invoice.created"
	InvoiceSent     = "billing.invoice.sent"
	InvoicePaid     = "billing.invoice.paid"
	InvoiceOverdue  = "billing.invoice.overdue"
	PaymentReceived = "billing.payment.received"
	PaymentFailed   = "billing.payment.failed"
)

// Pension domain events
const (
	MemberEnrolled       = "pension.member.enrolled"
	MemberUpdated        = "pension.member.updated"
	ContributionReceived = "pension.contribution.received"
	TradeExecuted        = "pension.trade.executed"
	ValuationCompleted   = "pension.valuation.completed"
	ComplianceViolation  = "pension.compliance.violation"
	BenefitCalculated    = "pension.benefit.calculated"
)

// CRM domain events
const (
	LeadCreated   = "crm.lead.created"
	LeadConverted = "crm.lead.converted"
	DealCreated   = "crm.deal.created"
	DealWon       = "crm.deal.won"
	DealLost      = "crm.deal.lost"
	QuoteSent     = "crm.quote.sent"
	QuoteAccepted = "crm.quote.accepted"
)

// HR domain events
const (
	EmployeeHired      = "hr.employee.hired"
	EmployeeUpdated    = "hr.employee.updated"
	EmployeeTerminated = "hr.employee.terminated"
	LeaveRequested     = "hr.leave.requested"
	LeaveApproved      = "hr.leave.approved"
	AttendanceMarked   = "hr.attendance.marked"
)

// Notification domain events
const (
	NotificationSent   = "notification.sent"
	NotificationFailed = "notification.failed"
	EmailSent          = "notification.email.sent"
	SMSSent            = "notification.sms.sent"
	PushSent           = "notification.push.sent"
)
