package memory

import (
	"context"
	"maps"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

// Store keeps a coherent dispatch ledger. All state transitions run through
// mutate, which gives the in-memory adapter the same atomic boundary as the
// PostgreSQL implementation.
type Store struct {
	gate sync.RWMutex
	data ledgerState
}

type ledgerState struct {
	catalog     app.Catalog
	plans       map[string]d.Plan
	demands     map[string]d.Demand
	snapshots   map[string]d.Snapshot
	events      map[string][]d.ExecutionEvent
	changes     []d.ChangeOrder
	alerts      map[string]d.Alert
	reviews     map[string][]d.ReviewNote
	audits      []d.AuditEntry
	idempotency map[string]string
}

func NewStore() *Store {
	return &Store{data: seededLedger()}
}

func (s *Store) inspect(operation func(ledgerState) error) error {
	s.gate.RLock()
	defer s.gate.RUnlock()
	return operation(s.data)
}

func (s *Store) mutate(operation func(*ledgerState) error) error {
	s.gate.Lock()
	defer s.gate.Unlock()
	return operation(&s.data)
}

func (s *Store) PutPlan(_ context.Context, plan d.Plan) error {
	return s.mutate(func(data *ledgerState) error {
		current, exists := data.plans[plan.ID]
		if exists && plan.Version <= current.Version {
			return d.ErrConflict
		}
		data.plans[plan.ID] = clonePlan(plan)
		return nil
	})
}

func (s *Store) GetPlan(_ context.Context, planID string) (d.Plan, error) {
	var result d.Plan
	err := s.inspect(func(data ledgerState) error {
		plan, exists := data.plans[planID]
		if !exists {
			return d.ErrNotFound
		}
		result = clonePlan(plan)
		return nil
	})
	return result, err
}

func (s *Store) ListPlans(_ context.Context, filter app.PlanFilter) ([]d.Plan, error) {
	items := make([]d.Plan, 0)
	err := s.inspect(func(data ledgerState) error {
		for _, plan := range data.plans {
			if filter.DepotID != "" && plan.DepotID != filter.DepotID {
				continue
			}
			if filter.State != "" && plan.State != filter.State {
				continue
			}
			items = append(items, clonePlan(plan))
		}
		return nil
	})
	sort.SliceStable(items, func(left, right int) bool {
		if filter.Sort == "updated_asc" {
			return items[left].UpdatedAt.Before(items[right].UpdatedAt)
		}
		return items[left].UpdatedAt.After(items[right].UpdatedAt)
	})
	return items, err
}

func (s *Store) CommitPlan(_ context.Context, expectedVersion int64, next d.Plan, snapshot *d.Snapshot, change *d.ChangeOrder) error {
	return s.mutate(func(data *ledgerState) error {
		current, exists := data.plans[next.ID]
		creating := expectedVersion == 0
		if creating && exists {
			return d.ErrConflict
		}
		if !creating && (!exists || current.Version != expectedVersion || next.Version != expectedVersion+1) {
			return d.ErrConflict
		}
		if snapshot != nil {
			key := snapshotKey(snapshot.PlanID, snapshot.Version)
			if _, duplicate := data.snapshots[key]; duplicate {
				return d.ErrConflict
			}
		}

		data.plans[next.ID] = clonePlan(next)
		if snapshot != nil {
			data.snapshots[snapshotKey(snapshot.PlanID, snapshot.Version)] = cloneSnapshot(*snapshot)
		}
		if change != nil {
			copyOfChange := *change
			copyOfChange.Payload = maps.Clone(change.Payload)
			data.changes = append(data.changes, copyOfChange)
		}
		return nil
	})
}

func (s *Store) PutSnapshot(_ context.Context, snapshot d.Snapshot) error {
	return s.mutate(func(data *ledgerState) error {
		key := snapshotKey(snapshot.PlanID, snapshot.Version)
		if _, exists := data.snapshots[key]; exists {
			return d.ErrConflict
		}
		data.snapshots[key] = cloneSnapshot(snapshot)
		return nil
	})
}

func (s *Store) GetSnapshot(_ context.Context, planID string, version int64) (d.Snapshot, error) {
	var result d.Snapshot
	err := s.inspect(func(data ledgerState) error {
		value, exists := data.snapshots[snapshotKey(planID, version)]
		if !exists {
			return d.ErrNotFound
		}
		result = cloneSnapshot(value)
		return nil
	})
	return result, err
}

func (s *Store) AppendEvent(_ context.Context, event d.ExecutionEvent) error {
	return s.mutate(func(data *ledgerState) error {
		for _, recorded := range data.events[event.TripID] {
			if recorded.ID == event.ID {
				return d.ErrDuplicate
			}
		}
		data.events[event.TripID] = append(data.events[event.TripID], event)
		return nil
	})
}

func (s *Store) Events(_ context.Context, tripID string) ([]d.ExecutionEvent, error) {
	var result []d.ExecutionEvent
	err := s.inspect(func(data ledgerState) error {
		result = slices.Clone(data.events[tripID])
		return nil
	})
	return result, err
}

func (s *Store) PutChange(_ context.Context, order d.ChangeOrder) error {
	return s.mutate(func(data *ledgerState) error {
		order.Payload = maps.Clone(order.Payload)
		data.changes = append(data.changes, order)
		return nil
	})
}

func (s *Store) Catalog(context.Context) (app.Catalog, error) {
	var result app.Catalog
	err := s.inspect(func(data ledgerState) error {
		result = cloneCatalog(data.catalog)
		return nil
	})
	return result, err
}

func (s *Store) SaveCatalog(_ context.Context, catalog app.Catalog) error {
	return s.mutate(func(data *ledgerState) error {
		data.catalog = cloneCatalog(catalog)
		return nil
	})
}

func (s *Store) PutDemand(_ context.Context, demand d.Demand) error {
	return s.mutate(func(data *ledgerState) error {
		if _, exists := data.demands[demand.ID]; exists {
			return d.ErrConflict
		}
		data.demands[demand.ID] = demand
		return nil
	})
}

func (s *Store) GetDemand(_ context.Context, demandID string) (d.Demand, error) {
	var result d.Demand
	err := s.inspect(func(data ledgerState) error {
		demand, exists := data.demands[demandID]
		if !exists {
			return d.ErrNotFound
		}
		result = demand
		return nil
	})
	return result, err
}

func (s *Store) ListDemands(_ context.Context, filter app.DemandFilter) ([]d.Demand, error) {
	items := make([]d.Demand, 0)
	err := s.inspect(func(data ledgerState) error {
		for _, demand := range data.demands {
			matchesDepot := filter.DepotID == "" || demand.DepotID == filter.DepotID
			matchesDay := filter.ServiceDate == "" || demand.ServiceDate == filter.ServiceDate
			matchesState := filter.Status == "" || demand.Status == filter.Status
			matchesZone := filter.Zone == "" || string(demand.Zone) == filter.Zone
			if matchesDepot && matchesDay && matchesState && matchesZone {
				items = append(items, demand)
			}
		}
		return nil
	})
	sort.SliceStable(items, func(left, right int) bool {
		switch filter.Sort {
		case "window_desc":
			return items[left].WindowStart.After(items[right].WindowStart)
		case "priority_desc":
			return items[left].Priority > items[right].Priority
		default:
			return items[left].WindowStart.Before(items[right].WindowStart)
		}
	})
	return items, err
}

func (s *Store) PutAlert(_ context.Context, alert d.Alert) error {
	return s.mutate(func(data *ledgerState) error {
		data.alerts[alert.ID] = alert
		return nil
	})
}

func (s *Store) ListAlerts(_ context.Context, filter app.AlertFilter) ([]d.Alert, error) {
	items := make([]d.Alert, 0)
	err := s.inspect(func(data ledgerState) error {
		for _, alert := range data.alerts {
			severityMatches := filter.Severity == "" || alert.Severity == filter.Severity
			statusMatches := filter.Status == "" || alert.Status == filter.Status
			if severityMatches && statusMatches {
				items = append(items, alert)
			}
		}
		return nil
	})
	sort.SliceStable(items, func(left, right int) bool { return items[left].CreatedAt.After(items[right].CreatedAt) })
	return items, err
}

func (s *Store) ResolveAlert(_ context.Context, alertID, _ string, resolvedAt time.Time) error {
	return s.mutate(func(data *ledgerState) error {
		alert, exists := data.alerts[alertID]
		if !exists {
			return d.ErrNotFound
		}
		alert.Status = "resolved"
		alert.ResolvedAt = &resolvedAt
		data.alerts[alertID] = alert
		return nil
	})
}

func (s *Store) PutReview(_ context.Context, note d.ReviewNote) error {
	return s.mutate(func(data *ledgerState) error {
		data.reviews[note.PlanID] = append(data.reviews[note.PlanID], note)
		return nil
	})
}

func (s *Store) Reviews(_ context.Context, planID string) ([]d.ReviewNote, error) {
	var result []d.ReviewNote
	err := s.inspect(func(data ledgerState) error {
		result = slices.Clone(data.reviews[planID])
		return nil
	})
	return result, err
}

func (s *Store) Audit(_ context.Context, entry d.AuditEntry) error {
	return s.mutate(func(data *ledgerState) error {
		data.audits = append(data.audits, entry)
		return nil
	})
}

func (s *Store) Metrics(_ context.Context, filter app.MetricsFilter) (d.FulfillmentMetrics, error) {
	result := d.FulfillmentMetrics{DepotID: filter.DepotID, ServiceDate: filter.ServiceDate}
	err := s.inspect(func(data ledgerState) error {
		for _, demand := range data.demands {
			if !metricsDemandMatches(data, demand, filter) {
				continue
			}
			result.Total++
			for _, tripEvents := range data.events {
				for _, event := range tripEvents {
					if !metricsEventMatches(data, event, demand.ID, filter) {
						continue
					}
					switch event.Kind {
					case "delivered":
						result.Delivered++
					case "rejected":
						result.Rejected++
					case "returned":
						result.Returned++
					}
				}
			}
		}
		for _, alert := range data.alerts {
			if metricsAlertMatches(data, alert, filter) {
				result.Late++
			}
		}
		return nil
	})
	return result, err
}

func metricsDemandMatches(data ledgerState, demand d.Demand, filter app.MetricsFilter) bool {
	if filter.DepotID != "" && demand.DepotID != filter.DepotID {
		return false
	}
	if filter.ServiceDate != "" && demand.ServiceDate != filter.ServiceDate {
		return false
	}
	if filter.RouteCode == "" {
		return true
	}
	for _, plan := range data.plans {
		for _, trip := range plan.Trips {
			if trip.RouteCode == filter.RouteCode && slices.Contains(trip.DemandIDs, demand.ID) {
				return true
			}
		}
	}
	return false
}

func metricsEventMatches(data ledgerState, event d.ExecutionEvent, demandID string, filter app.MetricsFilter) bool {
	if event.DemandID != demandID {
		return false
	}
	if filter.RouteCode == "" {
		return true
	}
	return metricsTripMatches(data, event.TripID, demandID, filter.RouteCode)
}

func metricsTripMatches(data ledgerState, tripID, demandID, routeCode string) bool {
	for _, plan := range data.plans {
		for _, trip := range plan.Trips {
			if trip.ID == tripID && trip.RouteCode == routeCode && slices.Contains(trip.DemandIDs, demandID) {
				return true
			}
		}
	}
	return false
}

func metricsAlertMatches(data ledgerState, alert d.Alert, filter app.MetricsFilter) bool {
	if alert.Code != "late_risk" {
		return false
	}
	if alert.DemandID != "" {
		demand, exists := data.demands[alert.DemandID]
		if !exists || !metricsDemandMatches(data, demand, app.MetricsFilter{DepotID: filter.DepotID, ServiceDate: filter.ServiceDate}) {
			return false
		}
		return filter.RouteCode == "" || metricsTripMatches(data, alert.TripID, alert.DemandID, filter.RouteCode)
	}
	for _, plan := range data.plans {
		if filter.DepotID != "" && plan.DepotID != filter.DepotID {
			continue
		}
		for _, trip := range plan.Trips {
			if trip.ID != alert.TripID || (filter.RouteCode != "" && trip.RouteCode != filter.RouteCode) {
				continue
			}
			if filter.ServiceDate == "" {
				return true
			}
			for _, demandID := range trip.DemandIDs {
				if demand, exists := data.demands[demandID]; exists && demand.ServiceDate == filter.ServiceDate {
					return true
				}
			}
		}
	}
	return filter.DepotID == "" && filter.ServiceDate == "" && filter.RouteCode == ""
}

func (s *Store) Remember(_ context.Context, key, value string) (string, error) {
	var previous string
	err := s.mutate(func(data *ledgerState) error {
		previous = data.idempotency[key]
		if previous == "" {
			data.idempotency[key] = value
		}
		return nil
	})
	return previous, err
}

func (s *Store) RememberValue(_ context.Context, key, value string) error {
	return s.mutate(func(data *ledgerState) error {
		data.idempotency[key] = value
		return nil
	})
}

func cloneCatalog(source app.Catalog) app.Catalog {
	copyOfCatalog := source
	copyOfCatalog.Depots = slices.Clone(source.Depots)
	copyOfCatalog.Stores = slices.Clone(source.Stores)
	copyOfCatalog.Vehicles = slices.Clone(source.Vehicles)
	for index := range copyOfCatalog.Vehicles {
		copyOfCatalog.Vehicles[index].Compartments = maps.Clone(source.Vehicles[index].Compartments)
	}
	copyOfCatalog.Drivers = slices.Clone(source.Drivers)
	copyOfCatalog.RoadRules = slices.Clone(source.RoadRules)
	return copyOfCatalog
}

func clonePlan(source d.Plan) d.Plan {
	copyOfPlan := source.Copy()
	copyOfPlan.LockedStores = maps.Clone(source.LockedStores)
	return copyOfPlan
}

func cloneSnapshot(source d.Snapshot) d.Snapshot {
	copyOfSnapshot := source
	copyOfSnapshot.Trips = make([]d.Trip, len(source.Trips))
	for index, trip := range source.Trips {
		copyOfSnapshot.Trips[index] = trip
		copyOfSnapshot.Trips[index].DemandIDs = slices.Clone(trip.DemandIDs)
		copyOfSnapshot.Trips[index].Legs = slices.Clone(trip.Legs)
	}
	return copyOfSnapshot
}

func snapshotKey(planID string, version int64) string {
	return planID + "/v" + strconv.FormatInt(version, 10)
}
