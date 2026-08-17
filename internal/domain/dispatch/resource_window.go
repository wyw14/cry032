package dispatch

import "time"

// ResourceWindow describes the period in which a vehicle or driver may be
// assigned to a trip.
type ResourceWindow struct {
	From time.Time
	To   time.Time
}

func (w ResourceWindow) ContainsInterval(start, end time.Time) bool {
	if !w.From.IsZero() && start.Before(w.From) {
		return false
	}
	if !w.To.IsZero() && end.After(w.To) {
		return false
	}
	return !end.Before(start)
}

func AvailabilityConflicts(vehicle Vehicle, driver Driver, start, end time.Time) []string {
	conflicts := make([]string, 0, 2)
	if !(ResourceWindow{From: vehicle.AvailableFrom, To: vehicle.AvailableTo}).ContainsInterval(start, end) {
		conflicts = append(conflicts, "vehicle availability window does not cover the whole trip")
	}
	if !(ResourceWindow{From: driver.AvailableFrom, To: driver.AvailableTo}).ContainsInterval(start, end) {
		conflicts = append(conflicts, "driver availability window does not cover the whole trip")
	}
	return conflicts
}
