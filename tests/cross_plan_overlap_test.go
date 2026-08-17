package tests

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"github.com/wyw14/cry032/internal/service/solver"
	"go.uber.org/zap"
)

type planListBarrier002 struct {
	*memory.Store
	ready chan struct{}
	calls atomic.Int32
}

func (s *planListBarrier002) ListPlans(ctx context.Context, filter app.PlanFilter) ([]d.Plan, error) {
	plans, err := s.Store.ListPlans(ctx, filter)
	if s.calls.Add(1) == 2 {
		close(s.ready)
	}
	<-s.ready
	return plans, err
}

func TestConcurrentConfirmRejectsOverlappingVehiclePlans002(t *testing.T) {
	store := &planListBarrier002{Store: memory.NewStore(), ready: make(chan struct{})}
	service := app.NewService(store, testClock002{}, zap.NewNop())
	input := solver.Input{Vehicle: d.Vehicle{ID: "truck-overlap", MaxWeight: 500, MaxVolume: 10, Compartments: map[d.Zone]float64{d.Chilled: 500}}, Driver: d.Driver{ID: "driver-overlap"}, Demands: []d.Demand{{ID: "d-overlap", StoreID: "store-river", Zone: d.Chilled, Weight: 20, Volume: 1, WindowStart: time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC), WindowEnd: time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC), UnloadMinutes: 10}}}
	p1, _, err := service.Solve(context.Background(), "plan-overlap-1", "depot-north", input)
	if err != nil {
		t.Fatal(err)
	}
	p2, _, err := service.Solve(context.Background(), "plan-overlap-2", "depot-north", input)
	if err != nil {
		t.Fatal(err)
	}
	actor := d.Actor{ID: "dispatcher-002", Role: d.RoleDispatcher}
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, plan := range []d.Plan{p1, p2} {
		plan := plan
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- service.ConfirmAs(context.Background(), actor, app.RequestMeta{RequestID: plan.ID}, plan.ID, plan.Version)
		}()
	}
	wg.Wait()
	close(errs)
	wins := 0
	conflicts := 0
	for err := range errs {
		if err == nil {
			wins++
			continue
		}
		if errors.Is(err, d.ErrIncompatible) {
			conflicts++
			continue
		}
		t.Fatalf("unexpected confirmation error: %v", err)
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("expected one winner and one vehicle conflict: wins=%d conflicts=%d", wins, conflicts)
	}
	confirmed := 0
	for _, planID := range []string{p1.ID, p2.ID} {
		plan, getErr := store.GetPlan(context.Background(), planID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if plan.State == "confirmed" {
			confirmed++
		}
	}
	if confirmed != 1 {
		t.Fatalf("expected exactly one persisted confirmed plan, got %d", confirmed)
	}
}

type testClock002 struct{}

func (testClock002) Now() time.Time { return time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC) }
