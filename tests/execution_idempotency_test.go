package tests

import (
	"context"
	"errors"
	"testing"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

func checkRejectedExecutionDoesNotPoisonRetry008(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	service := app.NewService(store, app.RealClock{}, zap.NewNop())
	actor := d.Actor{ID: "driver-1", Role: d.RoleDriver}
	meta := app.RequestMeta{RequestID: "event-008", IdempotencyKey: "terminal-retry-008"}
	err := service.RecordEventAs(ctx, actor, meta, d.ExecutionEvent{TripID: "trip-008", DemandID: "demand-frozen", Kind: "delivered"})
	if !errors.Is(err, d.ErrInvalidEvent) {
		t.Fatalf("expected invalid transition, got %v", err)
	}
	if err := service.RecordEventAs(ctx, actor, meta, d.ExecutionEvent{TripID: "trip-008", DemandID: "demand-frozen", Kind: "dispatched"}); err != nil {
		t.Fatalf("valid retry failed: %v", err)
	}
	events, err := store.Events(ctx, "trip-008")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != "dispatched" {
		t.Fatalf("idempotency reservation swallowed valid retry: %#v", events)
	}
}
