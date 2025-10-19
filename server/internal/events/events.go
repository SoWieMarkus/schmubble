package events

import "sync"

type Event interface {
	Name() string
}

type EventBusInterface interface {
	On(eventName string, handler EventHandler)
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

func (eb *EventBus) On(eventName string, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[eventName] = append(eb.handlers[eventName], handler)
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
