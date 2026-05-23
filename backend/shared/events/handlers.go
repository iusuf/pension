package events

import (
	"log"
)

// RegisterNotificationHandlers sets up event handlers for sending notifications
// This demonstrates how to subscribe to events from other modules
func RegisterNotificationHandlers() {
	bus := GetBus()

	// Send welcome email when user signs up
	bus.Subscribe(UserCreated, func(e Event) error {
		payload, ok := e.(BaseEvent).Payload.(map[string]any)
		if !ok {
			return nil
		}
		email, _ := payload["email"].(string)
		name, _ := payload["name"].(string)

		log.Printf("[Notification] Sending welcome email to %s (%s)", name, email)
		// In production: notificationService.SendEmail(email, "Welcome!", welcomeTemplate)
		return nil
	})

	// Log user login for security monitoring
	bus.Subscribe(UserLoggedIn, func(e Event) error {
		payload, ok := e.(BaseEvent).Payload.(map[string]any)
		if !ok {
			return nil
		}
		email, _ := payload["email"].(string)
		method, _ := payload["method"].(string)

		log.Printf("[Notification] User logged in: %s via %s", email, method)
		// In production: could trigger security alerts, audit logs, etc.
		return nil
	})

	// Notify relevant parties when waste collection is completed
	bus.Subscribe(CollectionCompleted, func(e Event) error {
		payload, ok := e.(BaseEvent).Payload.(map[string]any)
		if !ok {
			return nil
		}
		buildingID, _ := payload["building_id"].(string)

		log.Printf("[Notification] Collection completed for building %s", buildingID)
		// In production: notify building manager, update dashboard, etc.
		return nil
	})

	// Alert compliance team on violations
	bus.Subscribe(ComplianceViolation, func(e Event) error {
		payload, ok := e.(BaseEvent).Payload.(map[string]any)
		if !ok {
			return nil
		}
		ruleCode, _ := payload["rule_code"].(string)
		severity, _ := payload["severity"].(string)

		log.Printf("[Notification] COMPLIANCE VIOLATION: %s (Severity: %s)", ruleCode, severity)
		// In production: send urgent email to compliance team, create alert, etc.
		return nil
	})

	log.Println("[Events] Notification handlers registered")
}
