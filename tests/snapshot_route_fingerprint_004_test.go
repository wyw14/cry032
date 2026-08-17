package tests

import (
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func TestSnapshotFingerprintIncludesRouteLegChanges004(t *testing.T) {
	base := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)
	first := d.Snapshot{
		PlanID: "plan-004", Version: 2,
		Trips: []d.Trip{{ID: "trip-004", VehicleID: "truck-01", DriverID: "driver-01", State: "confirmed", DemandIDs: []string{"demand-004"}, Legs: []d.Leg{{RoadID: "road-a", From: "depot", To: "store-a", Minutes: 30, StartsAt: base, EndsAt: base.Add(30 * time.Minute)}}}},
	}
	changed := first
	changed.Trips = append([]d.Trip(nil), first.Trips...)
	changed.Trips[0].Legs = []d.Leg{{RoadID: "road-b", From: "depot", To: "store-a", Minutes: 45, StartsAt: base, EndsAt: base.Add(45 * time.Minute)}}
	if app.SnapshotFingerprint(first) == app.SnapshotFingerprint(changed) {
		t.Fatal("route change produced the same snapshot fingerprint")
	}
}
