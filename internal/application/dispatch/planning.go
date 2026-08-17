package dispatch

import (
	"context"
	"fmt"
	"strings"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/service/solver"
)

func (s *Service) GeneratePlan(ctx context.Context, actor d.Actor, meta RequestMeta, planID, depotID, vehicleID, driverID string, demandIDs []string) (d.Plan, []string, error) {
	if !can(actor, d.RoleDispatcher) {
		return d.Plan{}, nil, d.ErrForbidden
	}
	if strings.TrimSpace(planID) == "" || strings.TrimSpace(depotID) == "" || len(demandIDs) == 0 {
		return d.Plan{}, nil, d.ErrIncompatible
	}
	if meta.IdempotencyKey == "" {
		return d.Plan{}, nil, fmt.Errorf("%w: idempotency key required", d.ErrIncompatible)
	}
	key := strings.Join([]string{actor.ID, "solve-plan", meta.IdempotencyKey}, ":")
	if existingID, err := s.store.Remember(ctx, key, planID); err != nil {
		return d.Plan{}, nil, err
	} else if existingID != "" {
		plan, getErr := s.store.GetPlan(ctx, existingID)
		return plan, nil, getErr
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return d.Plan{}, nil, err
	}
	vehicle, driver, ok := findVehicleDriver(catalog, depotID, vehicleID, driverID)
	if !ok {
		return d.Plan{}, nil, d.ErrNotFound
	}
	demands := make([]d.Demand, 0, len(demandIDs))
	for _, id := range demandIDs {
		item, getErr := s.store.GetDemand(ctx, id)
		if getErr != nil {
			return d.Plan{}, nil, getErr
		}
		if item.DepotID != depotID {
			return d.Plan{}, nil, d.ErrIncompatible
		}
		demands = append(demands, item)
	}
	result := solver.Solve(solver.Input{Vehicle: vehicle, Driver: driver, Demands: demands, Rules: catalog.RoadRules}, s.clock.Now())
	localConflicts := resourceAvailabilityConflicts(result.Trip, vehicle, driver)
	repositoryConflicts, repositoryErr := s.store.ResourceAvailability(ctx, vehicle.ID, driver.ID, result.Trip.StartsAt, result.Trip.EndsAt)
	if repositoryErr != nil {
		return d.Plan{}, result.Conflicts, repositoryErr
	}
	result.Conflicts = mergeConflicts(result.Conflicts, localConflicts, repositoryConflicts)
	plan := d.Plan{ID: planID, DepotID: depotID, Version: 1, State: "draft", Trips: []d.Trip{result.Trip}, LockedStores: map[string]bool{}, UpdatedAt: s.clock.Now()}
	if len(result.Conflicts) > 0 {
		plan.State = "review"
	}
	if err := s.store.CommitPlan(ctx, 0, plan, nil, nil); err != nil {
		return d.Plan{}, result.Conflicts, err
	}
	if err := s.audit(ctx, actor, meta, "plan.solve", "plan", plan.ID); err != nil {
		return d.Plan{}, result.Conflicts, err
	}
	return plan, result.Conflicts, nil
}

func (s *Service) AdjustPlan(ctx context.Context, actor d.Actor, meta RequestMeta, planID string, adjustment Adjustment) (d.Plan, error) {
	if !can(actor, d.RoleDispatcher) {
		return d.Plan{}, d.ErrForbidden
	}
	plan, err := s.store.GetPlan(ctx, planID)
	if err != nil {
		return d.Plan{}, err
	}
	if adjustment.BaseVersion != plan.Version {
		return d.Plan{}, d.ErrConflict
	}
	if adjustment.Action == "" || strings.TrimSpace(adjustment.Reason) == "" {
		return d.Plan{}, d.ErrIncompatible
	}
	wasConfirmed := plan.State == "confirmed"
	if err := applyAdjustment(&plan, adjustment); err != nil {
		return d.Plan{}, err
	}
	plan.Version++
	plan.State = "draft"
	plan.UpdatedAt = s.clock.Now()
	var change *d.ChangeOrder
	if wasConfirmed {
		// Every edit to a previously confirmed version is retained as a change order.
		change = &d.ChangeOrder{ID: "change-" + meta.RequestID, PlanID: planID, Reason: adjustment.Reason, Action: adjustment.Action, BaseVersion: adjustment.BaseVersion, CreatedBy: actor.ID, Payload: map[string]string{"demand_id": adjustment.DemandID, "vehicle_id": adjustment.VehicleID, "driver_id": adjustment.DriverID}, CreatedAt: s.clock.Now()}
	}
	if err := s.store.CommitPlan(ctx, adjustment.BaseVersion, plan, nil, change); err != nil {
		return d.Plan{}, err
	}
	if err := s.audit(ctx, actor, meta, "plan.adjust", "plan", planID); err != nil {
		return d.Plan{}, err
	}
	return plan, nil
}

func (s *Service) ListPlans(ctx context.Context, actor d.Actor, filter PlanFilter) (PlanPage, error) {
	if actor.ID == "" {
		return PlanPage{}, d.ErrForbidden
	}
	if filter.Sort != "" && filter.Sort != "updated_asc" && filter.Sort != "updated_desc" {
		return PlanPage{}, d.ErrIncompatible
	}
	items, err := s.store.ListPlans(ctx, filter)
	if err != nil {
		return PlanPage{}, err
	}
	page, size := normalizePage(filter.Page, filter.PageSize)
	total := len(items)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return PlanPage{Items: items[start:end], Page: page, PageSize: size, Total: total}, nil
}

func applyAdjustment(plan *d.Plan, adjustment Adjustment) error {
	if plan == nil || len(plan.Trips) == 0 {
		return d.ErrInvalidState
	}
	switch adjustment.Action {
	case "assign_vehicle":
		for index := range plan.Trips {
			if adjustment.TripID == "" || plan.Trips[index].ID == adjustment.TripID {
				plan.Trips[index].VehicleID = adjustment.VehicleID
			}
		}
	case "assign_driver":
		for index := range plan.Trips {
			if adjustment.TripID == "" || plan.Trips[index].ID == adjustment.TripID {
				plan.Trips[index].DriverID = adjustment.DriverID
			}
		}
	case "lock_store":
		if adjustment.StoreID == "" {
			return d.ErrIncompatible
		}
		if plan.LockedStores == nil {
			plan.LockedStores = map[string]bool{}
		}
		plan.LockedStores[adjustment.StoreID] = true
	case "unlock_store":
		delete(plan.LockedStores, adjustment.StoreID)
	case "split_trip":
		if adjustment.DemandID == "" {
			return d.ErrIncompatible
		}
		for index := range plan.Trips {
			trip := &plan.Trips[index]
			for demandIndex, demandID := range trip.DemandIDs {
				if demandID != adjustment.DemandID {
					continue
				}
				trip.DemandIDs = append(trip.DemandIDs[:demandIndex], trip.DemandIDs[demandIndex+1:]...)
				newTrip := *trip
				newTrip.ID = trip.ID + "-split"
				newTrip.DemandIDs = []string{adjustment.DemandID}
				plan.Trips = append(plan.Trips, newTrip)
				return nil
			}
		}
		return d.ErrNotFound
	case "recompute":
		return nil
	default:
		return d.ErrIncompatible
	}
	return nil
}

func findVehicleDriver(catalog Catalog, depotID, vehicleID, driverID string) (d.Vehicle, d.Driver, bool) {
	var vehicle d.Vehicle
	var driver d.Driver
	for _, item := range catalog.Vehicles {
		if item.ID == vehicleID && item.DepotID == depotID && !item.Maintenance {
			vehicle = item
		}
	}
	for _, item := range catalog.Drivers {
		if item.ID == driverID && item.Enabled {
			driver = item
		}
	}
	return vehicle, driver, vehicle.ID != "" && driver.ID != ""
}

func (s *Service) ConfirmAs(ctx context.Context, actor d.Actor, meta RequestMeta, id string, base int64) error {
	if !can(actor, d.RoleDispatcher) {
		return d.ErrForbidden
	}
	plans, err := s.store.ListPlans(ctx, PlanFilter{})
	if err != nil {
		return err
	}
	target, err := s.store.GetPlan(ctx, id)
	if err != nil {
		return err
	}
	relevant := []d.Plan{target}
	for _, plan := range plans {
		if plan.ID != id && (plan.State == "confirmed" || plan.State == "executing") {
			relevant = append(relevant, plan)
		}
	}
	if overlapTrips(relevant) {
		return fmt.Errorf("%w: vehicle has overlapping trips", d.ErrIncompatible)
	}
	if err := s.Confirm(ctx, id, base); err != nil {
		return err
	}
	return s.audit(ctx, actor, meta, "plan.confirm", "plan", id)
}

func overlapTrips(plans []d.Plan) bool {
	seen := map[string][]d.Trip{}
	for _, plan := range plans {
		for _, trip := range plan.Trips {
			if trip.VehicleID == "" {
				continue
			}
			for _, previous := range seen[trip.VehicleID] {
				if trip.WindowOverlaps(previous) {
					return true
				}
			}
			seen[trip.VehicleID] = append(seen[trip.VehicleID], trip)
		}
	}
	return false
}
