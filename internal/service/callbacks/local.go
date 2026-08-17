package callbacks

import (
	"context"
	"sync"
	"time"
)

type Event struct {
	Topic, ResourceID string
	Payload           map[string]string
	CreatedAt         time.Time
}

type Local struct {
	mu     sync.RWMutex
	events []Event
}

func (l *Local) Publish(ctx context.Context, event Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	event.Payload = clone(event.Payload)
	l.mu.Lock()
	l.events = append(l.events, event)
	l.mu.Unlock()
	return nil
}

func (l *Local) Events() []Event {
	l.mu.RLock()
	defer l.mu.RUnlock()
	items := append([]Event(nil), l.events...)
	for index := range items {
		items[index].Payload = clone(items[index].Payload)
	}
	return items
}

func clone(input map[string]string) map[string]string {
	output := make(map[string]string, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}
