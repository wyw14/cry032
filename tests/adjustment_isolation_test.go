package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

var errCommitRejected007 = errors.New("commit rejected")

type rejectingPlanStore007 struct{ app.Store }

func (rejectingPlanStore007) CommitPlan(context.Context, int64, d.Plan, *d.Snapshot, *d.ChangeOrder) error {
	return errCommitRejected007
}

func checkFailedSplitDoesNotMutateStoredPlan007(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	plan := d.Plan{ID: "plan-007", DepotID: "depot-north", Version: 1, State: "confirmed",
		Trips:        []d.Trip{{ID: "trip-007", DemandIDs: []string{"demand-a", "demand-b"}, Legs: []d.Leg{{RoadID: "road-a"}}}},
		LockedStores: map[string]bool{"store-river": true}, UpdatedAt: time.Now().UTC()}
	if err := store.PutPlan(ctx, plan); err != nil {
		t.Fatal(err)
	}
	service := app.NewService(rejectingPlanStore007{Store: store}, app.RealClock{}, zap.NewNop())
	_, err := service.AdjustPlan(ctx, d.Actor{ID: "dispatcher-1", Role: d.RoleDispatcher},
		app.RequestMeta{RequestID: "adjust-007"}, plan.ID,
		app.Adjustment{Action: "split_trip", DemandID: "demand-a", BaseVersion: 1, Reason: "分拆温区"})
	if !errors.Is(err, errCommitRejected007) {
		t.Fatalf("expected rejected commit, got %v", err)
	}
	stored, err := store.GetPlan(ctx, plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Trips) != 1 || len(stored.Trips[0].DemandIDs) != 2 ||
		stored.Trips[0].DemandIDs[0] != "demand-a" || stored.Trips[0].DemandIDs[1] != "demand-b" {
		t.Fatalf("failed adjustment polluted stored plan: %#v", stored.Trips)
	}
}
