package notify

import (
	"context"
	"sync"
	"time"
)

type Message struct {
	Recipient, Kind, Body string
	CreatedAt             time.Time
}

type Local struct {
	mu       sync.RWMutex
	messages []Message
}

func (l *Local) Send(ctx context.Context, message Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	l.messages = append(l.messages, message)
	l.mu.Unlock()
	return nil
}

func (l *Local) Messages() []Message {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]Message(nil), l.messages...)
}
