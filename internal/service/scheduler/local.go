package scheduler

import (
	"context"
	"sort"
	"sync"
	"time"
)

type Task struct {
	ID, Kind, ResourceID string
	DueAt                time.Time
}

type Local struct {
	mu    sync.Mutex
	tasks map[string]Task
}

func NewLocal() *Local { return &Local{tasks: map[string]Task{}} }

func (l *Local) Schedule(ctx context.Context, task Task) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	l.tasks[task.ID] = task
	l.mu.Unlock()
	return nil
}

func (l *Local) Due(ctx context.Context, now time.Time) ([]Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	items := make([]Task, 0)
	for id, task := range l.tasks {
		if !task.DueAt.After(now) {
			items = append(items, task)
			delete(l.tasks, id)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].DueAt.Before(items[j].DueAt) })
	return items, nil
}
