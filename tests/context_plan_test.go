package tests

import (
	"context"
	"errors"
	"testing"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	"github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

func checkCancelledPlanGenerationDoesNotPersist006(t *testing.T) {
	store := memory.NewStore()
	service := app.NewService(store, app.RealClock{}, zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err := service.GeneratePlan(ctx, dispatch.Actor{ID: "dispatcher-1", Role: dispatch.RoleDispatcher},
		app.RequestMeta{RequestID: "cancel-006", IdempotencyKey: "cancel-006"},
		"plan-cancel-006", "depot-north", "truck-01", "driver-li", []string{"demand-frozen"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := store.GetPlan(context.Background(), "plan-cancel-006"); !errors.Is(err, dispatch.ErrNotFound) {
		t.Fatalf("cancelled request persisted a plan: %v", err)
	}
}
