package dispatch

import (
	"context"
	"fmt"
	"strings"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func (s *Service) AddReview(ctx context.Context, actor d.Actor, meta RequestMeta, planID, body string) (d.ReviewNote, error) {
	if !can(actor, d.RoleReviewer, d.RoleDispatcher) || strings.TrimSpace(planID) == "" || strings.TrimSpace(body) == "" {
		return d.ReviewNote{}, d.ErrForbidden
	}
	if _, err := s.store.GetPlan(ctx, planID); err != nil {
		return d.ReviewNote{}, err
	}
	note := d.ReviewNote{ID: "review-" + meta.RequestID, PlanID: planID, AuthorID: actor.ID, Body: strings.TrimSpace(body), CreatedAt: s.clock.Now()}
	if err := s.store.PutReview(ctx, note); err != nil {
		return d.ReviewNote{}, err
	}
	if err := s.audit(ctx, actor, meta, "plan.review", "plan", planID); err != nil {
		return d.ReviewNote{}, err
	}
	return note, nil
}

func (s *Service) PlanReviews(ctx context.Context, actor d.Actor, planID string) ([]d.ReviewNote, error) {
	if actor.ID == "" || strings.TrimSpace(planID) == "" {
		return nil, d.ErrForbidden
	}
	return s.store.Reviews(ctx, planID)
}

func (s *Service) ExecutionDiff(ctx context.Context, actor d.Actor, planID string, version int64) ([]d.ExecutionDiff, error) {
	if actor.ID == "" {
		return nil, d.ErrForbidden
	}
	snapshot, err := s.store.GetSnapshot(ctx, planID, version)
	if err != nil {
		return nil, err
	}
	diffs := make([]d.ExecutionDiff, 0)
	for _, trip := range snapshot.Trips {
		for _, demandID := range trip.DemandIDs {
			events, eventErr := s.store.Events(ctx, trip.ID)
			if eventErr != nil {
				return nil, eventErr
			}
			actual := "planned"
			for _, event := range events {
				if event.DemandID == demandID {
					actual = event.Kind
				}
			}
			if actual != "planned" {
				diffs = append(diffs, d.ExecutionDiff{TripID: trip.ID, DemandID: demandID, PlannedState: trip.State, ActualState: actual})
			}
		}
	}
	return diffs, nil
}

func (s *Service) GetFulfillmentMetrics(ctx context.Context, actor d.Actor, filter MetricsFilter) (d.FulfillmentMetrics, error) {
	if !can(actor, d.RoleDispatcher, d.RoleReviewer) {
		return d.FulfillmentMetrics{}, d.ErrForbidden
	}
	filter = normalizeMetricsFilter(filter)
	if filter.ServiceDate != "" && len(filter.ServiceDate) != 10 {
		return d.FulfillmentMetrics{}, fmt.Errorf("%w: invalid service date", d.ErrIncompatible)
	}
	return s.store.Metrics(ctx, filter)
}
