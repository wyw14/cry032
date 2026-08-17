package tests

import (
	"context"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

type metricsClock005 struct{}

func (metricsClock005) Now() time.Time {
	return time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
}

func TestFulfillmentMetricsScope005(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	service := app.NewService(store, metricsClock005{}, zap.NewNop())
	seedMetricsScope005(t, ctx, store)

	actor := d.Actor{ID: "reviewer-005", Role: d.RoleReviewer}
	target, err := service.GetFulfillmentMetrics(ctx, actor, app.MetricsFilter{
		DepotID:     "depot-a",
		ServiceDate: "2026-08-18",
		RouteCode:   "route-a",
	})
	if err != nil {
		t.Fatal(err)
	}
	if target.Total != 1 || target.Delivered != 1 || target.Late != 1 || target.Rejected != 0 || target.Returned != 0 {
		t.Fatalf("scoped metrics leaked another depot/date/route: %#v", target)
	}

	depotDay, err := service.GetFulfillmentMetrics(ctx, actor, app.MetricsFilter{
		DepotID:     "depot-a",
		ServiceDate: "2026-08-18",
	})
	if err != nil {
		t.Fatal(err)
	}
	if depotDay.Total != 2 || depotDay.Delivered != 2 || depotDay.Late != 2 {
		t.Fatalf("depot/day aggregation %#v", depotDay)
	}
}

func seedMetricsScope005(t *testing.T, ctx context.Context, store *memory.Store) {
	t.Helper()
	demands := []d.Demand{
		{ID: "d-target-005", DepotID: "depot-a", StoreID: "store-a", Zone: d.Chilled, Weight: 10, Volume: 1, WindowStart: time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC), WindowEnd: time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC), UnloadMinutes: 10, ServiceDate: "2026-08-18"},
		{ID: "d-other-route-005", DepotID: "depot-a", StoreID: "store-b", Zone: d.Chilled, Weight: 10, Volume: 1, WindowStart: time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC), WindowEnd: time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC), UnloadMinutes: 10, ServiceDate: "2026-08-18"},
		{ID: "d-other-depot-005", DepotID: "depot-b", StoreID: "store-c", Zone: d.Chilled, Weight: 10, Volume: 1, WindowStart: time.Date(2026, 8, 19, 9, 0, 0, 0, time.UTC), WindowEnd: time.Date(2026, 8, 19, 10, 0, 0, 0, time.UTC), UnloadMinutes: 10, ServiceDate: "2026-08-19"},
	}
	for _, demand := range demands {
		if err := store.PutDemand(ctx, demand); err != nil {
			t.Fatal(err)
		}
	}
	plans := []d.Plan{
		{ID: "p-target-005", DepotID: "depot-a", Version: 1, State: "executing", Trips: []d.Trip{{ID: "trip-target-005", RouteCode: "route-a", DemandIDs: []string{"d-target-005"}}}},
		{ID: "p-other-route-005", DepotID: "depot-a", Version: 1, State: "executing", Trips: []d.Trip{{ID: "trip-other-route-005", RouteCode: "route-b", DemandIDs: []string{"d-other-route-005"}}}},
		{ID: "p-other-depot-005", DepotID: "depot-b", Version: 1, State: "executing", Trips: []d.Trip{{ID: "trip-other-depot-005", RouteCode: "route-a", DemandIDs: []string{"d-other-depot-005"}}}},
	}
	for _, plan := range plans {
		if err := store.CommitPlan(ctx, 0, plan, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, event := range []d.ExecutionEvent{
		{ID: "event-target-005", TripID: "trip-target-005", DemandID: "d-target-005", Kind: "delivered"},
		{ID: "event-other-route-005", TripID: "trip-other-route-005", DemandID: "d-other-route-005", Kind: "delivered"},
		{ID: "event-other-depot-005", TripID: "trip-other-depot-005", DemandID: "d-other-depot-005", Kind: "delivered"},
	} {
		if err := store.AppendEvent(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	for _, alert := range []d.Alert{
		{ID: "late-target-005", Code: "late_risk", TripID: "trip-target-005", DemandID: "d-target-005", Severity: "high", Status: "open"},
		{ID: "late-other-route-005", Code: "late_risk", TripID: "trip-other-route-005", DemandID: "d-other-route-005", Severity: "high", Status: "open"},
		{ID: "late-other-depot-005", Code: "late_risk", TripID: "trip-other-depot-005", DemandID: "d-other-depot-005", Severity: "high", Status: "open"},
	} {
		if err := store.PutAlert(ctx, alert); err != nil {
			t.Fatal(err)
		}
	}
}
