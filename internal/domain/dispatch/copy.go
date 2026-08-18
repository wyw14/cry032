package dispatch

import (
	"maps"
	"slices"
)

// CloneTrip owns every mutable collection carried by a trip.
func CloneTrip(source Trip) Trip {
	copyOfTrip := source
	copyOfTrip.DemandIDs = slices.Clone(source.DemandIDs)
	copyOfTrip.Legs = slices.Clone(source.Legs)
	return copyOfTrip
}

// ClonePlan is the repository and application mutation boundary. Callers can
// edit the returned plan without changing a stored plan or a prior snapshot.
func ClonePlan(source Plan) Plan {
	copyOfPlan := source
	copyOfPlan.LockedStores = maps.Clone(source.LockedStores)
	copyOfPlan.Trips = make([]Trip, len(source.Trips))
	for index := range source.Trips {
		copyOfPlan.Trips[index] = CloneTrip(source.Trips[index])
	}
	return copyOfPlan
}

func CloneSnapshot(source Snapshot) Snapshot {
	copyOfSnapshot := source
	copyOfSnapshot.Trips = make([]Trip, len(source.Trips))
	for index := range source.Trips {
		copyOfSnapshot.Trips[index] = CloneTrip(source.Trips[index])
	}
	return copyOfSnapshot
}

func CloneChangeOrder(source ChangeOrder) ChangeOrder {
	copyOfOrder := source
	copyOfOrder.Payload = maps.Clone(source.Payload)
	return copyOfOrder
}

func CloneExecutionEvents(source []ExecutionEvent) []ExecutionEvent {
	return slices.Clone(source)
}

func CloneReviewNotes(source []ReviewNote) []ReviewNote {
	return slices.Clone(source)
}

func CloneAlerts(source []Alert) []Alert {
	copyOfAlerts := slices.Clone(source)
	for index := range copyOfAlerts {
		if source[index].ResolvedAt == nil {
			continue
		}
		resolvedAt := *source[index].ResolvedAt
		copyOfAlerts[index].ResolvedAt = &resolvedAt
	}
	return copyOfAlerts
}
