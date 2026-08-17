package tests

import (
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/service/solver"
)

func TestCompartmentManifestRejectsDuplicateAndKeepsZones(t *testing.T) {
	vehicle := d.Vehicle{Compartments: map[d.Zone]float64{d.Frozen: 100, d.Chilled: 80}}
	manifest := d.NewCompartmentManifest(vehicle)
	demand := d.Demand{ID: "f-1", Zone: d.Frozen, Weight: 40, Volume: 2}
	if err := manifest.Admit(demand, 100, 10); err != nil {
		t.Fatal(err)
	}
	if err := manifest.Admit(demand, 100, 10); err == nil {
		t.Fatal("duplicate load admitted")
	}
	if manifest.Remaining(d.Frozen) != 60 {
		t.Fatalf("remaining frozen capacity=%v", manifest.Remaining(d.Frozen))
	}
}

func TestRestrictionCalendarExplainsOverlappingLocalWindow(t *testing.T) {
	start := time.Date(2026, 3, 1, 7, 55, 0, 0, time.FixedZone("CST", 8*3600))
	calendar := d.NewRestrictionCalendar([]d.RoadRule{{RoadID: "r-9", From: start.Add(5 * time.Minute), To: start.Add(2 * time.Hour), Reason: "school gate"}})
	decision := calendar.Check(d.Leg{RoadID: "r-9", StartsAt: start, EndsAt: start.Add(20 * time.Minute)})
	if !decision.Blocked || decision.Explanation() != "school gate" {
		t.Fatalf("unexpected decision %#v", decision)
	}
}

func TestLedgerUsesLatestEventAndSnapshotDigest(t *testing.T) {
	plan := d.Plan{ID: "p-9", Version: 4, Trips: []d.Trip{{ID: "trip-9", DemandIDs: []string{"d-1"}}}}
	base := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	entries := app.ReconcileLedger(plan, []d.ExecutionEvent{
		{DemandID: "d-1", Kind: "exception", Reason: "temperature", At: base},
		{DemandID: "d-1", Kind: "arrived", At: base.Add(time.Minute)},
	})
	if len(entries) != 1 || entries[0].ObservedState != "arrived" || entries[0].ExceptionNote != "" {
		t.Fatalf("ledger %#v", entries)
	}
	if app.SnapshotFingerprint(d.Snapshot{PlanID: plan.ID, Version: plan.Version, Trips: plan.Trips}) == "" {
		t.Fatal("empty snapshot fingerprint")
	}
}

func TestScorecardPrefersAcceptedCandidateBeforePenalty(t *testing.T) {
	items := solver.RankScorecards([]solver.CandidateScore{
		solver.ScoreCandidate("late", 1, 0, []string{"restriction"}),
		solver.ScoreCandidate("clear", 2, 0, nil),
	})
	if len(items) != 2 || items[0].CandidateID != "clear" {
		t.Fatalf("scorecards %#v", items)
	}
}
