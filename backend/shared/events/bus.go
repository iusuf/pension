package events

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event represents a domain event that can be published and subscribed to
type Event interface {
	EventType() string
	EventID() string
	Timestamp() time.Time
	TenantID() string
}

// BaseEvent provides common event properties
type BaseEvent struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Time    time.Time `json:"timestamp"`
	Tenant  string    `json:"tenant_id"`
	Payload any       `json:"payload,omitempty"`
}

func (e BaseEvent) EventType() string    { return e.Type }
func (e BaseEvent) EventID() string      { return e.ID }
func (e BaseEvent) Timestamp() time.Time { return e.Time }
func (e BaseEvent) TenantID() string     { return e.Tenant }

// NewEvent creates a new event with generated ID and timestamp
func NewEvent(eventType string, tenantID string, payload any) BaseEvent {
	return BaseEvent{
		ID:      uuid.New().String(),
		Type:    eventType,
		Time:    time.Now(),
		Tenant:  tenantID,
		Payload: payload,
	}
}

// Handler is a function that handles an event
type Handler func(Event) error

// Bus is an in-process event bus for decoupling modules
type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

var (
	defaultBus *Bus
	once       sync.Once
)

// GetBus returns the singleton event bus
func GetBus() *Bus {
	once.Do(func() {
		defaultBus = &Bus{
			handlers: make(map[string][]Handler),
		}
	})
	return defaultBus
}

// Subscribe registers a handler for a specific event type
func (b *Bus) Subscribe(eventType string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Publish sends an event to all subscribed handlers
// Handlers are called asynchronously
func (b *Bus) Publish(event Event) {
	b.mu.RLock()
	handlers := b.handlers[event.EventType()]
	b.mu.RUnlock()

	for _, h := range handlers {
		go func(handler Handler) {
			if err := handler(event); err != nil {
				// Log error but don't block
				// In production, consider a dead letter queue
				println("Event handler error:", err.Error())
			}
		}(h)
	}
}

// PublishSync sends an event and waits for all handlers to complete
func (b *Bus) PublishSync(event Event) error {
	b.mu.RLock()
	handlers := b.handlers[event.EventType()]
	b.mu.RUnlock()

	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error

	for _, h := range handlers {
		wg.Add(1)
		go func(handler Handler) {
			defer wg.Done()
			if err := handler(event); err != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				errMu.Unlock()
			}
		}(h)
	}

	wg.Wait()
	return firstErr
}
