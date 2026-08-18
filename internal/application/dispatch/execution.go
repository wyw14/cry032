package dispatch

import (
	"context"
	"fmt"
	"strings"
	"time"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type executionCommitter interface {
	CommitExecution(context.Context, d.ExecutionEvent, *d.Alert, d.AuditEntry, string, string) error
}

func (s *Service) RecordEventAs(ctx context.Context, actor d.Actor, meta RequestMeta, event d.ExecutionEvent) error {
	if !can(actor, d.RoleDriver, d.RoleDispatcher) {
		return d.ErrForbidden
	}
	if event.TripID == "" || event.DemandID == "" || event.Kind == "" {
		return d.ErrIncompatible
	}
	if event.ID == "" {
		event.ID = meta.RequestID + ":" + event.TripID + ":" + event.DemandID + ":" + event.Kind
	}
	event.RecordedBy = actor.ID
	if event.At.IsZero() {
		event.At = s.clock.Now()
	}
	events, err := s.store.Events(ctx, event.TripID)
	if err != nil {
		return err
	}
	current := "planned"
	for _, recorded := range events {
		if recorded.DemandID == event.DemandID {
			current = recorded.Kind
		}
	}
	if err := d.ValidateEvent(current, event.Kind); err != nil {
		return err
	}
	var alert *d.Alert
	if event.Kind == "exception" {
		value := d.Alert{ID: "alert-" + event.ID, Code: "execution_exception", TripID: event.TripID, DemandID: event.DemandID, Message: event.Reason, Severity: "high", Status: "open", CreatedAt: event.At}
		alert = &value
	}
	audit := d.AuditEntry{ID: meta.RequestID + ":execution." + event.Kind, ActorID: actor.ID, Action: "execution." + event.Kind, Resource: "trip", ResourceID: event.TripID, RequestID: meta.RequestID, At: s.clock.Now()}
	idempotencyKey := ""
	if meta.IdempotencyKey != "" {
		idempotencyKey = strings.Join([]string{actor.ID, "execution-event", meta.IdempotencyKey}, ":")
	}
	if committer, ok := s.store.(executionCommitter); ok {
		return committer.CommitExecution(ctx, event, alert, audit, idempotencyKey, event.ID)
	}
	if err := s.store.AppendEvent(ctx, event); err != nil {
		return err
	}
	if alert != nil {
		if err := s.store.PutAlert(ctx, *alert); err != nil {
			return err
		}
	}
	if err := s.store.Audit(ctx, audit); err != nil {
		return err
	}
	if idempotencyKey != "" {
		return s.store.RememberValue(ctx, idempotencyKey, event.ID)
	}
	return nil
}

func (s *Service) ListExecutionEvents(ctx context.Context, actor d.Actor, tripID string) ([]d.ExecutionEvent, error) {
	if actor.ID == "" || strings.TrimSpace(tripID) == "" {
		return nil, d.ErrForbidden
	}
	return s.store.Events(ctx, tripID)
}

func (s *Service) ListAlerts(ctx context.Context, actor d.Actor, filter AlertFilter) (AlertPage, error) {
	if actor.ID == "" {
		return AlertPage{}, d.ErrForbidden
	}
	if filter.Sort != "" && filter.Sort != "created_desc" {
		return AlertPage{}, fmt.Errorf("%w: unsupported alert sort", d.ErrIncompatible)
	}
	items, err := s.store.ListAlerts(ctx, filter)
	if err != nil {
		return AlertPage{}, err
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
	return AlertPage{Items: items[start:end], Page: page, PageSize: size, Total: total}, nil
}

func (s *Service) ResolveAlertAs(ctx context.Context, actor d.Actor, meta RequestMeta, alertID, reason string) error {
	if !can(actor, d.RoleDispatcher, d.RoleReviewer) || strings.TrimSpace(reason) == "" {
		return d.ErrForbidden
	}
	if err := s.store.ResolveAlert(ctx, alertID, reason, s.clock.Now()); err != nil {
		return err
	}
	return s.audit(ctx, actor, meta, "alert.resolve", "alert", alertID)
}

func (s *Service) RecalculateAlerts(ctx context.Context, actor d.Actor, meta RequestMeta, planID string) ([]d.Alert, error) {
	if !can(actor, d.RoleDispatcher, d.RoleReviewer) {
		return nil, d.ErrForbidden
	}
	plan, err := s.store.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	alerts := make([]d.Alert, 0)
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	for _, trip := range plan.Trips {
		vehicle, driver, found := findVehicleDriver(catalog, plan.DepotID, trip.VehicleID, trip.DriverID)
		if !found || vehicle.Maintenance {
			alerts = append(alerts, d.Alert{ID: "alert-overload-" + trip.ID, Code: "vehicle_unavailable", TripID: trip.ID, Message: "车辆不可用或处于维护状态", Severity: "high", Status: "open", CreatedAt: s.clock.Now()})
		}
		if driver.MaxWorkMinutes > 0 && trip.EndsAt.Sub(trip.StartsAt) > time.Duration(driver.MaxWorkMinutes)*time.Minute {
			alerts = append(alerts, d.Alert{ID: "alert-driver-" + trip.ID, Code: "driver_hours", TripID: trip.ID, Message: "司机工时超过上限", Severity: "high", Status: "open", CreatedAt: s.clock.Now()})
		}
	}
	for _, alert := range alerts {
		if err := s.store.PutAlert(ctx, alert); err != nil {
			return nil, err
		}
	}
	if err := s.audit(ctx, actor, meta, "alerts.recalculate", "plan", planID); err != nil {
		return nil, err
	}
	return alerts, nil
}
