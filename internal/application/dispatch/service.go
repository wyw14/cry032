package dispatch

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/service/solver"
	"go.uber.org/zap"
)

type Clock interface{ Now() time.Time }
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

type Store interface {
	PutPlan(context.Context, d.Plan) error
	GetPlan(context.Context, string) (d.Plan, error)
	ListPlans(context.Context, PlanFilter) ([]d.Plan, error)
	CommitPlan(context.Context, int64, d.Plan, *d.Snapshot, *d.ChangeOrder) error
	PutSnapshot(context.Context, d.Snapshot) error
	GetSnapshot(context.Context, string, int64) (d.Snapshot, error)
	AppendEvent(context.Context, d.ExecutionEvent) error
	Events(context.Context, string) ([]d.ExecutionEvent, error)
	PutChange(context.Context, d.ChangeOrder) error
	Catalog(context.Context) (Catalog, error)
	SaveCatalog(context.Context, Catalog) error
	PutDemand(context.Context, d.Demand) error
	GetDemand(context.Context, string) (d.Demand, error)
	ListDemands(context.Context, DemandFilter) ([]d.Demand, error)
	PutAlert(context.Context, d.Alert) error
	ListAlerts(context.Context, AlertFilter) ([]d.Alert, error)
	ResolveAlert(context.Context, string, string, time.Time) error
	PutReview(context.Context, d.ReviewNote) error
	Reviews(context.Context, string) ([]d.ReviewNote, error)
	Audit(context.Context, d.AuditEntry) error
	Metrics(context.Context, MetricsFilter) (d.FulfillmentMetrics, error)
	Remember(context.Context, string, string) (string, error)
	RememberValue(context.Context, string, string) error
}
type Service struct {
	store  Store
	clock  Clock
	logger *zap.Logger
}

func NewService(st Store, c Clock, l *zap.Logger) *Service {
	return &Service{store: st, clock: c, logger: l}
}

func normalizeMetricsFilter(filter MetricsFilter) MetricsFilter {
	filter.DepotID = strings.TrimSpace(filter.DepotID)
	filter.ServiceDate = strings.TrimSpace(filter.ServiceDate)
	filter.RouteCode = strings.TrimSpace(filter.RouteCode)
	return filter
}

func can(actor d.Actor, roles ...d.Role) bool {
	for _, role := range roles {
		if actor.Role == role || actor.Role == d.RoleAdmin {
			return true
		}
	}
	return false
}

func (s *Service) audit(ctx context.Context, actor d.Actor, meta RequestMeta, action, resource, resourceID string) error {
	return s.store.Audit(ctx, d.AuditEntry{ID: meta.RequestID + ":" + action, ActorID: actor.ID, Action: action, Resource: resource, ResourceID: resourceID, RequestID: meta.RequestID, At: s.clock.Now()})
}
func (s *Service) Solve(ctx context.Context, planID, depot string, in solver.Input) (d.Plan, []string, error) {
	result := solver.Solve(in, s.clock.Now())
	plan := d.Plan{ID: planID, DepotID: depot, Version: 1, State: "draft", Trips: []d.Trip{result.Trip}, LockedStores: map[string]bool{}, UpdatedAt: s.clock.Now()}
	if err := s.store.CommitPlan(ctx, 0, plan, nil, nil); err != nil {
		return plan, result.Conflicts, err
	}
	return plan, result.Conflicts, nil
}
func (s *Service) Confirm(ctx context.Context, id string, base int64) error {
	p, err := s.store.GetPlan(ctx, id)
	if err != nil {
		return err
	}
	if p.Version != base || p.State != "draft" {
		return d.ErrConflict
	}
	p.State = "confirmed"
	p.Version++
	p.UpdatedAt = s.clock.Now()
	snapshot := d.Snapshot{PlanID: id, Version: p.Version, Trips: p.Trips, CreatedAt: s.clock.Now()}
	return s.store.CommitPlan(ctx, base, p, &snapshot, nil)
}
func (s *Service) ApplyChange(ctx context.Context, c d.ChangeOrder) error {
	if c.Reason == "" {
		return errors.New("change reason required")
	}
	p, err := s.store.GetPlan(ctx, c.PlanID)
	if err != nil {
		return err
	}
	if p.State != "confirmed" || p.Version != c.BaseVersion {
		return d.ErrConflict
	}
	c.CreatedAt = s.clock.Now()
	p.Version++
	p.State = "draft"
	return s.store.CommitPlan(ctx, c.BaseVersion, p, nil, &c)
}
func (s *Service) RecordEvent(ctx context.Context, e d.ExecutionEvent) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.At.IsZero() {
		e.At = s.clock.Now()
	}
	events, err := s.store.Events(ctx, e.TripID)
	if err != nil {
		return err
	}
	current := "planned"
	for _, old := range events {
		if old.DemandID == e.DemandID {
			current = old.Kind
		}
	}
	if err = d.ValidateEvent(current, e.Kind); err != nil {
		return err
	}
	return s.store.AppendEvent(ctx, e)
}
func (s *Service) Metrics(ctx context.Context, tripID string) (map[string]int, error) {
	events, err := s.store.Events(ctx, tripID)
	if err != nil {
		return nil, err
	}
	return d.Metrics(events), nil
}
func (s *Service) Snapshot(ctx context.Context, planID string, version int64) (d.Snapshot, error) {
	return s.store.GetSnapshot(ctx, planID, version)
}
