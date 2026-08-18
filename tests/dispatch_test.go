package tests

import (
	"bytes"
	"context"
	"errors"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	localfiles "github.com/wyw14/cry032/internal/service/files"
	"github.com/wyw14/cry032/internal/service/solver"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type cancellingEvidenceReader011 struct {
	reader *bytes.Reader
	cancel context.CancelFunc
	done   bool
}

func (r *cancellingEvidenceReader011) Read(buffer []byte) (int, error) {
	if !r.done {
		r.done = true
		n, err := r.reader.Read(buffer[:min(len(buffer), 4)])
		r.cancel()
		return n, err
	}
	return r.reader.Read(buffer)
}

func TestLocalFileAdapterHonorsCancellationEvidence011(t *testing.T) {
	root := t.TempDir()
	store, err := localfiles.NewLocalStore(root, 1024)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, err = store.Save(ctx, "evidence-011.json", "evidence.json", "application/json",
		&cancellingEvidenceReader011{reader: bytes.NewReader([]byte("cancelled-body")), cancel: cancel})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "evidence-011.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancelled upload was published: %v", err)
	}
}

type clock struct{}

func (clock) Now() time.Time { return time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC) }
func setup() *app.Service    { return app.NewService(memory.NewStore(), clock{}, zap.NewNop()) }
func input() solver.Input {
	now := time.Date(2026, 3, 1, 1, 0, 0, 0, time.UTC)
	return solver.Input{Vehicle: d.Vehicle{ID: "truck-1", Compartments: map[d.Zone]float64{d.Frozen: 100, d.Chilled: 100, d.Ambient: 200}}, Driver: d.Driver{ID: "driver-1"}, Demands: []d.Demand{{ID: "f1", Zone: d.Frozen, Weight: 60, WindowStart: now, WindowEnd: now.Add(time.Hour), Priority: 2}, {ID: "f2", Zone: d.Frozen, Weight: 50, WindowStart: now, WindowEnd: now.Add(time.Hour), Priority: 1}}}
}
func TestSolverSeparatesTemperatureCapacity(t *testing.T) {
	r := solver.Solve(input(), time.Now())
	if len(r.Trip.DemandIDs) != 1 || len(r.Conflicts) != 1 {
		t.Fatalf("expected one compatible demand and one conflict: %#v", r)
	}
}
func TestConfirmedPlanUsesOptimisticVersion(t *testing.T) {
	s := setup()
	p, _, err := s.Solve(context.Background(), "p1", "d1", input())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Confirm(context.Background(), p.ID, p.Version); err != nil {
		t.Fatal(err)
	}
	if err = s.Confirm(context.Background(), p.ID, p.Version); err == nil {
		t.Fatal("stale plan confirmed")
	}
}
func TestTerminalEventsCountOnce(t *testing.T) {
	s := setup()
	for _, kind := range []string{"dispatched", "arrived", "rejected", "returned"} {
		if err := s.RecordEvent(context.Background(), d.ExecutionEvent{TripID: "t1", DemandID: "d1", Kind: kind}); err != nil {
			t.Fatal(err)
		}
	}
	m, err := s.Metrics(context.Background(), "t1")
	if err != nil || m["rejected"] != 1 {
		t.Fatalf("metrics %#v %v", m, err)
	}
}
func TestConcurrentConfirmHasSingleWinner(t *testing.T) {
	s := setup()
	p, _, _ := s.Solve(context.Background(), "p2", "d1", input())
	var wg sync.WaitGroup
	wg.Add(2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { defer wg.Done(); errs <- s.Confirm(context.Background(), p.ID, p.Version) }()
	}
	wg.Wait()
	close(errs)
	wins := 0
	for err := range errs {
		if err == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("wins=%d", wins)
	}
}
func TestRoadRestrictionCrossingWindow(t *testing.T) {
	start := time.Date(2026, 3, 1, 7, 50, 0, 0, time.FixedZone("CST", 8*3600))
	legs := []d.Leg{{RoadID: "r1", StartsAt: start, EndsAt: start.Add(40 * time.Minute)}}
	rules := []d.RoadRule{{RoadID: "r1", From: time.Date(2026, 3, 1, 8, 0, 0, 0, start.Location()), To: time.Date(2026, 3, 1, 10, 0, 0, 0, start.Location()), Reason: "morning restriction"}}
	if got := solver.CheckRoadWindow(legs, rules); len(got) != 1 {
		t.Fatalf("restriction missed: %#v", got)
	}
}
func TestSnapshotIsPinnedToConfirmedVersion(t *testing.T) {
	s := setup()
	p, _, _ := s.Solve(context.Background(), "p3", "d1", input())
	if err := s.Confirm(context.Background(), p.ID, p.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Snapshot(context.Background(), p.ID, p.Version+1); err != nil {
		t.Fatal(err)
	}
}
