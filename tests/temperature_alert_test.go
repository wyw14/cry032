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

func TestTemperatureDeviationCreatesAlert003r2(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	base := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	for _, demand := range []d.Demand{
		{ID: "demand-chilled-alert-003r2", DepotID: "depot-north", StoreID: "store-lake", Zone: d.Chilled, Weight: 10, Volume: 1, WindowStart: base, WindowEnd: base.Add(2 * time.Hour), UnloadMinutes: 10, Status: "pending"},
		{ID: "demand-frozen-alert-003r2", DepotID: "depot-north", StoreID: "store-river", Zone: d.Frozen, Weight: 10, Volume: 1, WindowStart: base, WindowEnd: base.Add(2 * time.Hour), UnloadMinutes: 10, Status: "pending"},
	} {
		if err := store.PutDemand(ctx, demand); err != nil {
			t.Fatal(err)
		}
	}
	service := app.NewService(store, alertClock003r2{at: base}, zap.NewNop())
	actor := d.Actor{ID: "driver-003r2", Role: d.RoleDriver}
	for _, item := range []struct {
		demandID    string
		temperature float64
	}{
		{demandID: "demand-chilled-alert-003r2", temperature: 12},
		{demandID: "demand-frozen-alert-003r2", temperature: -10},
	} {
		if err := service.RecordEventAs(ctx, actor, app.RequestMeta{RequestID: "dispatch-" + item.demandID, IdempotencyKey: "dispatch-" + item.demandID}, d.ExecutionEvent{TripID: "trip-" + item.demandID, DemandID: item.demandID, Kind: "dispatched", At: base}); err != nil {
			t.Fatal(err)
		}
		if err := service.RecordEventAs(ctx, actor, app.RequestMeta{RequestID: "arrive-" + item.demandID, IdempotencyKey: "arrive-" + item.demandID}, d.ExecutionEvent{TripID: "trip-" + item.demandID, DemandID: item.demandID, Kind: "arrived", At: base.Add(time.Hour), Temperature: item.temperature}); err != nil {
			t.Fatal(err)
		}
	}
	alerts, err := store.ListAlerts(ctx, app.AlertFilter{Status: "open", Sort: "created_desc"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, alert := range alerts {
		if alert.DemandID != "demand-chilled-alert-003r2" && alert.DemandID != "demand-frozen-alert-003r2" {
			continue
		}
		if alert.Code != "temperature_deviation" || alert.Severity != "high" {
			t.Fatalf("unexpected temperature alert: %#v", alert)
		}
		seen[alert.DemandID] = true
	}
	if len(seen) != 2 || !seen["demand-chilled-alert-003r2"] || !seen["demand-frozen-alert-003r2"] {
		t.Fatalf("temperature alerts lost demand scope: %#v", seen)
	}
}

type alertClock003r2 struct{ at time.Time }

func (c alertClock003r2) Now() time.Time { return c.at }
