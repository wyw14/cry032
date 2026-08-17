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

func (s *Store) ResourceAvailability(ctx context.Context, vehicleID, driverID string, start, end time.Time) ([]string, error) {
	catalog, err := s.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	var vehicle d.Vehicle
	var driver d.Driver
	for _, item := range catalog.Vehicles {
		if item.ID == vehicleID {
			vehicle = item
			break
		}
	}
	for _, item := range catalog.Drivers {
		if item.ID == driverID {
			driver = item
			break
		}
	}
	if vehicle.ID == "" || driver.ID == "" {
		return nil, d.ErrNotFound
	}
	return d.AvailabilityConflicts(vehicle, driver, start, end), nil
}
