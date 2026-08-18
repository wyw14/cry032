package dispatch

import "slices"

// ClonePlan detaches the plan from stored state so callers can apply an
// adjustment without aliasing the saved version. Nested demand and leg
// slices are cloned too, because split_trip mutates DemandIDs in place.
func ClonePlan(source Plan) Plan {
	copyOfPlan := source
	copyOfPlan.Trips = cloneTrips(source.Trips)
	return copyOfPlan
}

func CloneSnapshot(source Snapshot) Snapshot {
	copyOfSnapshot := source
	copyOfSnapshot.Trips = cloneTrips(source.Trips)
	return copyOfSnapshot
}

func CloneChangeOrder(source ChangeOrder) ChangeOrder {
	return source
}

func cloneTrips(source []Trip) []Trip {
	if source == nil {
		return nil
	}
	copyOfTrips := make([]Trip, len(source))
	for index, trip := range source {
		copyOfTrips[index] = trip
		copyOfTrips[index].DemandIDs = slices.Clone(trip.DemandIDs)
		copyOfTrips[index].Legs = slices.Clone(trip.Legs)
	}
	return copyOfTrips
}
