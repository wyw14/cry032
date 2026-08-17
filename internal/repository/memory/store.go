package memory

import (
	"context"
	"time"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

// Keep the adapter contract explicit at compile time. The ledger
// implementation is split into ledger.go and seed.go so state transitions and
// demo fixtures can evolve independently.
var _ app.Store = (*Store)(nil)

func (s *Store) ConfirmPlan(ctx context.Context, planID string, expectedVersion int64, at time.Time) error {
	plan, err := s.GetPlan(ctx, planID)
	if err != nil {
		return err
	}
	if plan.Version != expectedVersion || plan.State != "draft" {
		return d.ErrConflict
	}
	plan.State = "confirmed"
	plan.Version++
	plan.UpdatedAt = at
	snapshot := d.Snapshot{PlanID: plan.ID, Version: plan.Version, Trips: plan.Trips, CreatedAt: at}
	return s.CommitPlan(ctx, expectedVersion, plan, &snapshot, nil)
}
