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

var errAlertBatch010 = errors.New("alert storage unavailable")

type failingAlertStore010 struct {
	app.Store
	writes int
}

func (s *failingAlertStore010) PutAlert(ctx context.Context, alert d.Alert) error {
	s.writes++
	if s.writes == 2 {
		return errAlertBatch010
	}
	return s.Store.PutAlert(ctx, alert)
}

func (s *failingAlertStore010) CommitAlertBatch(context.Context, []d.Alert, d.AuditEntry) error {
	return errAlertBatch010
}

func checkAlertRecalculationFailureLeavesNoPartialBatch010(t *testing.T) {
	ctx := context.Background()
	base := memory.NewStore()
	now := time.Now().UTC()
	plan := d.Plan{ID: "plan-010", DepotID: "depot-north", Version: 1, State: "draft", UpdatedAt: now,
		Trips: []d.Trip{
			{ID: "trip-010-a", VehicleID: "truck-maint", DriverID: "driver-li", StartsAt: now, EndsAt: now.Add(time.Hour)},
			{ID: "trip-010-b", VehicleID: "truck-missing", DriverID: "driver-li", StartsAt: now, EndsAt: now.Add(time.Hour)},
		}}
	if err := base.PutPlan(ctx, plan); err != nil {
		t.Fatal(err)
	}
	store := &failingAlertStore010{Store: base}
	service := app.NewService(store, app.RealClock{}, zap.NewNop())
	_, err := service.RecalculateAlerts(ctx, d.Actor{ID: "reviewer-010", Role: d.RoleReviewer}, app.RequestMeta{RequestID: "alerts-010"}, plan.ID)
	if !errors.Is(err, errAlertBatch010) {
		t.Fatalf("expected batch failure, got %v", err)
	}
	page, err := service.ListAlerts(ctx, d.Actor{ID: "reviewer-010", Role: d.RoleReviewer}, app.AlertFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, alert := range page.Items {
		if alert.TripID == "trip-010-a" || alert.TripID == "trip-010-b" {
			t.Fatalf("failed recalculation leaked partial alert: %#v", alert)
		}
	}
}
