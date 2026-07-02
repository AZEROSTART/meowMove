package event

import "sync"

// Type identifies an event kind.
type Type string

const (
	ActivityRecorded Type = "activity.recorded"
)

// Event is the envelope passed to handlers.
type Event struct {
	Type    Type
	Payload any
}

// Handler processes an event.
type Handler func(Event)

// Bus is a synchronous in-process event bus.
// Replace with NATS/Kafka later by swapping this implementation behind the same interface.
type Bus struct {
	mu       sync.RWMutex
	handlers map[Type][]Handler
}

func NewBus() *Bus {
	return &Bus{handlers: make(map[Type][]Handler)}
}

func (b *Bus) Subscribe(t Type, h Handler) {
	b.mu.Lock()
	b.handlers[t] = append(b.handlers[t], h)
	b.mu.Unlock()
}

// Publish calls all handlers synchronously. Handlers must not panic.
func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	hs := b.handlers[e.Type]
	b.mu.RUnlock()
	for _, h := range hs {
		h(e)
	}
}
