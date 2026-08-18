package callbacks

import (
	"context"
	"sort"
	"strings"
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

func (l *Local) EventsByTopic(ctx context.Context, topic string) ([]Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	topic = strings.TrimSpace(topic)
	l.mu.RLock()
	items := make([]Event, 0, len(l.events))
	for _, event := range l.events {
		if topic != "" && event.Topic != topic {
			continue
		}
		items = append(items, cloneEvent(event))
	}
	l.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(left, right int) bool {
		if items[left].CreatedAt.Equal(items[right].CreatedAt) {
			if items[left].Topic == items[right].Topic {
				return items[left].ResourceID < items[right].ResourceID
			}
			return items[left].Topic < items[right].Topic
		}
		return items[left].CreatedAt.Before(items[right].CreatedAt)
	})
	return items, nil
}

func cloneEvent(input Event) Event {
	copyOfEvent := input
	copyOfEvent.Payload = clone(input.Payload)
	return copyOfEvent
}

func cloneEvents(input []Event) []Event {
	if input == nil {
		return nil
	}
	output := make([]Event, len(input))
	for index := range input {
		output[index] = cloneEvent(input[index])
	}
	return output
}

func clone(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	output := make(map[string]string, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}
