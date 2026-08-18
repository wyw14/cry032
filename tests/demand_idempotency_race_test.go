package tests

import (
	"context"
	"sync"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

type racingDemandStore009 struct {
	app.Store
	mu     sync.Mutex
	first  chan struct{}
	second chan struct{}
	once   sync.Once
}

func newRacingDemandStore009(store app.Store) *racingDemandStore009 {
	return &racingDemandStore009{Store: store, first: make(chan struct{}), second: make(chan struct{})}
}

func (s *racingDemandStore009) Remember(ctx context.Context, key, value string) (string, error) {
	s.mu.Lock()
	isFirst := false
	s.once.Do(func() { isFirst = true; close(s.first) })
	s.mu.Unlock()
	previous, err := s.Store.Remember(ctx, key, value)
	if isFirst {
		<-s.second
	} else {
		select {
		case <-s.first:
		default:
		}
		close(s.second)
	}
	return previous, err
}

func (s *racingDemandStore009) CreateDemandAtomic(ctx context.Context, key string, demand d.Demand, audit d.AuditEntry) (d.Demand, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if previous, err := s.Store.Remember(ctx, key, demand.ID); err != nil {
		return d.Demand{}, err
	} else if previous != "" {
		return s.Store.GetDemand(ctx, previous)
	}
	if err := s.Store.PutDemand(ctx, demand); err != nil {
		return d.Demand{}, err
	}
	if err := s.Store.Audit(ctx, audit); err != nil {
		return d.Demand{}, err
	}
	return demand, nil
}

func checkConcurrentDemandIdempotencyDoesNotExposeMissingRecord009(t *testing.T) {
	store := newRacingDemandStore009(memory.NewStore())
	service := app.NewService(store, app.RealClock{}, zap.NewNop())
	actor := d.Actor{ID: "dispatcher-009", Role: d.RoleDispatcher}
	meta := app.RequestMeta{RequestID: "request-009", IdempotencyKey: "same-demand-009"}
	makeDemand := func(id string) d.Demand {
		return d.Demand{ID: id, DepotID: "depot-north", StoreID: "store-river", Zone: d.Chilled,
			Weight: 20, Volume: 1, WindowStart: time.Now().Add(time.Hour), WindowEnd: time.Now().Add(2 * time.Hour),
			UnloadMinutes: 10, ServiceDate: "2026-08-17"}
	}
	errs := make(chan error, 2)
	go func() {
		_, err := service.CreateDemand(context.Background(), actor, meta, makeDemand("demand-009-a"))
		errs <- err
	}()
	go func() {
		_, err := service.CreateDemand(context.Background(), actor, meta, makeDemand("demand-009-b"))
		errs <- err
	}()
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent idempotent request observed partial state: %v", err)
		}
	}
}
