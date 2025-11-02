package testlib

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/events"
)

type MockEventBus struct {
	subscribedEvents map[string][]events.EventHandler
	publishedEvents  []events.Event
}

func NewMockEventBus() *MockEventBus {
	return &MockEventBus{
		subscribedEvents: make(map[string][]events.EventHandler),
		publishedEvents:  make([]events.Event, 0),
	}
}

func (m *MockEventBus) On(event any, handler events.EventHandler) error {
	var eventName string
	switch v := event.(type) {
	case string:
		eventName = v
	case events.Event:
		eventName = v.Name()
	default:
		return fmt.Errorf("invalid event name type: %T", event)
	}
	m.subscribedEvents[eventName] = append(m.subscribedEvents[eventName], handler)
	return nil
}

func (m *MockEventBus) Publish(event events.Event) {
	m.publishedEvents = append(m.publishedEvents, event)
	// Optionally trigger handlers for testing
	if handlers, ok := m.subscribedEvents[event.Name()]; ok {
		for _, handler := range handlers {
			handler(event)
		}
	}
}

func (m *MockEventBus) GetPublishedEvents() []events.Event {
	return m.publishedEvents
}

func (m *MockEventBus) GetSubscribedEvents() map[string][]events.EventHandler {
	return m.subscribedEvents
}
