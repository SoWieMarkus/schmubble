package events

import (
	"testing"
	"time"
)

func TestEventBus_NewEventBus(t *testing.T) {
	eb := NewEventBus()
	if eb == nil {
		t.Fatal("Expected NewEventBus to return a non-nil EventBus")
	}
	if eb.handlers == nil {
		t.Fatal("Expected handlers map to be initialized")
	}
}

type mockEvent struct{}

func (mockEvent) Name() string {
	return "mock.event"
}

func TestEventBus_On(t *testing.T) {
	eb := NewEventBus()

	if err := eb.On("test.event", func(event Event) {}); err != nil {
		t.Fatalf("Expected On to succeed, got error: %v", err)
	}
	if err := eb.On(mockEvent{}, func(event Event) {}); err != nil {
		t.Fatalf("Expected On to fail for invalid event name type, got no error")
	}
	if err := eb.On(123, func(event Event) {}); err == nil {
		t.Fatalf("Expected On to fail for invalid event name type, got no error")
	}

	if len(eb.handlers["test.event"]) != 1 {
		t.Fatal("Expected one handler to be registered for 'test.event'")
	}
	if len(eb.handlers["mock.event"]) != 1 {
		t.Fatal("Expected one handler to be registered for 'mock.event'")
	}
}

func TestEventBus_Publish(t *testing.T) {
	eb := NewEventBus()
	called := make(chan bool, 1)

	if err := eb.On(mockEvent{}, func(event Event) {
		if event.Name() != "mock.event" {
			t.Fatalf("Expected event name to be 'mock.event', got '%s'", event.Name())
		}
		called <- true
	}); err != nil {
		t.Fatalf("Expected On to succeed, got error: %v", err)
	}

	eb.Publish(&mockEvent{})
	select {
	case <-called:
		// Test passes if the handler is called
	case <-time.After(1 * time.Second): // Timeout to prevent hanging tests
		t.Fatal("Expected event handler to be called on Publish, but it was not")
	}
}
