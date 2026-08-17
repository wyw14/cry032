package memory

import (
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func seededLedger() ledgerState {
	serviceDay := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	catalog := app.Catalog{
		Depots: []d.Depot{{ID: "depot-north", Name: "北区冷链中心", Timezone: "Asia/Shanghai", Enabled: true}},
		Stores: []d.Store{
			{ID: "store-river", DepotID: "depot-north", Name: "滨河门店", Address: "滨河路 18 号", Enabled: true},
			{ID: "store-lake", DepotID: "depot-north", Name: "湖畔门店", Address: "湖畔路 6 号", Enabled: true},
		},
		Vehicles: []d.Vehicle{
			{ID: "truck-01", DepotID: "depot-north", MaxWeight: 1800, MaxVolume: 16, Compartments: map[d.Zone]float64{d.Frozen: 600, d.Chilled: 700, d.Ambient: 500}, AvailableFrom: serviceDay, AvailableTo: serviceDay.Add(12 * time.Hour), Version: 1},
			{ID: "truck-maint", DepotID: "depot-north", MaxWeight: 1200, MaxVolume: 10, Compartments: map[d.Zone]float64{d.Chilled: 1200}, AvailableFrom: serviceDay, AvailableTo: serviceDay.Add(12 * time.Hour), Maintenance: true, Version: 1},
		},
		Drivers:   []d.Driver{{ID: "driver-li", Name: "李师傅", MaxWorkMinutes: 480, AvailableFrom: serviceDay, AvailableTo: serviceDay.Add(10 * time.Hour), Enabled: true, Version: 1}},
		RoadRules: []d.RoadRule{{RoadID: "road-market", From: serviceDay.Add(30 * time.Minute), To: serviceDay.Add(90 * time.Minute), Reason: "早市限行"}},
	}

	demands := map[string]d.Demand{}
	for _, item := range []d.Demand{
		{ID: "demand-frozen", DepotID: "depot-north", StoreID: "store-river", Zone: d.Frozen, Weight: 260, Volume: 3.2, WindowStart: serviceDay.Add(2 * time.Hour), WindowEnd: serviceDay.Add(4 * time.Hour), Priority: 3, UnloadMinutes: 25, ServiceDate: "2026-08-17", Status: "pending", CreatedBy: "dispatcher-demo", CreatedAt: serviceDay},
		{ID: "demand-chilled", DepotID: "depot-north", StoreID: "store-lake", Zone: d.Chilled, Weight: 320, Volume: 4.1, WindowStart: serviceDay.Add(3 * time.Hour), WindowEnd: serviceDay.Add(5 * time.Hour), Priority: 2, UnloadMinutes: 20, ServiceDate: "2026-08-17", Status: "pending", CreatedBy: "dispatcher-demo", CreatedAt: serviceDay},
	} {
		demands[item.ID] = item
	}

	alert := d.Alert{ID: "alert-temp", Code: "temperature_deviation", TripID: "trip-executing", DemandID: "demand-chilled", Message: "冷藏舱温度高于阈值", Severity: "high", Status: "open", CreatedAt: serviceDay.Add(-20 * time.Minute)}
	return ledgerState{
		catalog: catalog, plans: map[string]d.Plan{}, demands: demands,
		snapshots: map[string]d.Snapshot{}, events: map[string][]d.ExecutionEvent{},
		alerts: map[string]d.Alert{alert.ID: alert}, reviews: map[string][]d.ReviewNote{},
		idempotency: map[string]string{},
	}
}
