package dispatch

import d "github.com/wyw14/cry032/internal/domain/dispatch"

func resourceAvailabilityConflicts(trip d.Trip, vehicle d.Vehicle, driver d.Driver) []string {
	if trip.StartsAt.IsZero() || trip.EndsAt.IsZero() || trip.EndsAt.Before(trip.StartsAt) {
		return []string{"trip end precedes trip start"}
	}
	return d.AvailabilityConflicts(vehicle, driver, trip.StartsAt, trip.EndsAt)
}

func mergeConflicts(groups ...[]string) []string {
	seen := make(map[string]struct{})
	merged := make([]string, 0)
	for _, group := range groups {
		for _, conflict := range group {
			if _, exists := seen[conflict]; exists {
				continue
			}
			seen[conflict] = struct{}{}
			merged = append(merged, conflict)
		}
	}
	return merged
}
