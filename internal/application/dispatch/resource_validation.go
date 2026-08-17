package dispatch

import d "github.com/wyw14/cry032/internal/domain/dispatch"

func resourceAvailabilityConflicts(trip d.Trip, vehicle d.Vehicle, driver d.Driver) []string {
	return d.AvailabilityConflicts(vehicle, driver, trip.StartsAt, trip.EndsAt)
}
