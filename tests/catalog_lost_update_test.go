package tests

import (
	"context"
	"sync"
	"testing"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	"go.uber.org/zap"
)

type racingCatalogStore012 struct {
	app.Store
	mu      sync.Mutex
	reads   int
	release chan struct{}
	atomic  sync.Mutex
}

func newRacingCatalogStore012(store app.Store) *racingCatalogStore012 {
	return &racingCatalogStore012{Store: store, release: make(chan struct{})}
}

func (s *racingCatalogStore012) Catalog(ctx context.Context) (app.Catalog, error) {
	catalog, err := s.Store.Catalog(ctx)
	s.mu.Lock()
	s.reads++
	if s.reads == 2 {
		close(s.release)
	}
	s.mu.Unlock()
	<-s.release
	return catalog, err
}

func (s *racingCatalogStore012) UpdateCatalogAtomic(ctx context.Context, mutation app.CatalogMutation, audit d.AuditEntry) error {
	s.atomic.Lock()
	defer s.atomic.Unlock()
	catalog, err := s.Store.Catalog(ctx)
	if err != nil {
		return err
	}
	if err := mutation(&catalog); err != nil {
		return err
	}
	if err := s.Store.SaveCatalog(ctx, catalog); err != nil {
		return err
	}
	return s.Store.Audit(ctx, audit)
}

func checkConcurrentCatalogChangesAreBothRetained012(t *testing.T) {
	ctx := context.Background()
	store := newRacingCatalogStore012(memory.NewStore())
	service := app.NewService(store, app.RealClock{}, zap.NewNop())
	actor := d.Actor{ID: "dispatcher-012", Role: d.RoleDispatcher}
	catalog, err := store.Store.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	vehicle := catalog.Vehicles[0]
	vehicle.MaxWeight += 100
	rule := d.RoadRule{RoadID: "road-night-012", From: time.Now().Add(time.Hour), To: time.Now().Add(2 * time.Hour), Reason: "夜间施工"}
	errs := make(chan error, 2)
	go func() { errs <- service.UpdateVehicle(ctx, actor, app.RequestMeta{RequestID: "vehicle-012"}, vehicle) }()
	go func() { errs <- service.UpdateRoadRule(ctx, actor, app.RequestMeta{RequestID: "road-012"}, rule) }()
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("catalog update failed: %v", err)
		}
	}
	final, err := store.Store.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	vehicleUpdated, roadUpdated := false, false
	for _, item := range final.Vehicles {
		vehicleUpdated = vehicleUpdated || item.ID == vehicle.ID && item.MaxWeight == vehicle.MaxWeight
	}
	for _, item := range final.RoadRules {
		roadUpdated = roadUpdated || item.RoadID == rule.RoadID
	}
	if !vehicleUpdated || !roadUpdated {
		t.Fatalf("lost concurrent catalog update: vehicle=%v road=%v", vehicleUpdated, roadUpdated)
	}
}
