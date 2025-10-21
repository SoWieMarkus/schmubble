package events

import (
	"fmt"
	"sync"
)

type Event interface {
	Name() string
}

type EventBusInterface interface {
	On(eventName any, handler EventHandler) error
	Publish(event Event)
}

type EventHandler func(event Event)

type EventBus struct {
	mu       sync.RWMutex
	handlers map[string][]EventHandler
}

func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[string][]EventHandler),
	}
}

func (eb *EventBus) On(eventName any, handler EventHandler) error {
	var eventNameStr string
	switch v := eventName.(type) {
	case string:
		eventNameStr = v
	case Event:
		eventNameStr = v.Name()
	default:
		return fmt.Errorf("invalid event name type: %T", eventName)
	}
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[eventNameStr] = append(eb.handlers[eventNameStr], handler)
	return nil
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	if handlers, ok := eb.handlers[event.Name()]; ok {
		for _, handler := range handlers {
			go handler(event)
		}
	}
}
