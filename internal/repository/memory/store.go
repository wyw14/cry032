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

func (s *Store) ConfirmPlan(_ context.Context, planID string, expectedVersion int64, at time.Time) error {
	return s.mutate(func(data *ledgerState) error {
		current, exists := data.plans[planID]
		if !exists {
			return d.ErrNotFound
		}
		if current.Version != expectedVersion || current.State != "draft" {
			return d.ErrConflict
		}

		active := make([]d.Plan, 0, len(data.plans))
		for id, plan := range data.plans {
			if id != planID && (plan.State == "confirmed" || plan.State == "executing") {
				active = append(active, clonePlan(plan))
			}
		}
		if len(d.VehicleWindowConflicts(current, active)) > 0 {
			return d.ErrIncompatible
		}

		next := clonePlan(current)
		next.State = "confirmed"
		next.Version++
		next.UpdatedAt = at
		snapshot := d.Snapshot{PlanID: next.ID, Version: next.Version, Trips: next.Trips, CreatedAt: at}
		key := snapshotKey(snapshot.PlanID, snapshot.Version)
		if _, duplicate := data.snapshots[key]; duplicate {
			return d.ErrConflict
		}
		data.plans[next.ID] = clonePlan(next)
		data.snapshots[key] = cloneSnapshot(snapshot)
		return nil
	})
}
