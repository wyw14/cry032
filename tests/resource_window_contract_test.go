package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

func TestPlanRejectsTripBeyondResourceAvailability001(t *testing.T) {
	base := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	store := memory.NewStore()
	catalog, err := store.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	catalog.Vehicles[0].AvailableFrom = base
	catalog.Vehicles[0].AvailableTo = base.Add(time.Hour)
	catalog.Drivers[0].AvailableFrom = base
	catalog.Drivers[0].AvailableTo = base.Add(time.Hour)
	if err := store.SaveCatalog(context.Background(), catalog); err != nil {
		t.Fatal(err)
	}
	if err := store.PutDemand(context.Background(), d.Demand{
		ID: "demand-window-001", DepotID: "depot-north", StoreID: "store-river", Zone: d.Chilled,
		Weight: 100, Volume: 1, WindowStart: base.Add(time.Hour), WindowEnd: base.Add(4 * time.Hour),
		UnloadMinutes: 60, ServiceDate: "2026-03-01", Status: "pending",
	}); err != nil {
		t.Fatal(err)
	}
	service := app.NewService(store, fixedClock{at: base}, zap.NewNop())
	plan, conflicts, err := service.GeneratePlan(context.Background(), d.Actor{ID: "dispatcher-001", Role: d.RoleDispatcher}, app.RequestMeta{RequestID: "req-window-001", IdempotencyKey: "idem-window-001"}, "plan-window-001", "depot-north", "truck-01", "driver-li", []string{"demand-window-001"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.State != "review" {
		t.Fatalf("expected review state for unavailable resources, got %q", plan.State)
	}
	if len(conflicts) != 2 {
		t.Fatalf("expected one vehicle and one driver conflict, got %#v", conflicts)
	}
	vehicleConflict, driverConflict := false, false
	for _, conflict := range conflicts {
		vehicleConflict = vehicleConflict || strings.Contains(conflict, "vehicle availability")
		driverConflict = driverConflict || strings.Contains(conflict, "driver availability")
	}
	if !vehicleConflict || !driverConflict {
		t.Fatalf("missing resource-specific availability conflicts: %#v", conflicts)
	}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }
