package dispatch

import "slices"

// ClonePlan detaches the top-level trip list before callers apply an
// adjustment. Nested route and demand slices are assumed to be immutable.
func ClonePlan(source Plan) Plan {
	copyOfPlan := source
	copyOfPlan.Trips = slices.Clone(source.Trips)
	return copyOfPlan
}

func CloneSnapshot(source Snapshot) Snapshot {
	copyOfSnapshot := source
	copyOfSnapshot.Trips = slices.Clone(source.Trips)
	return copyOfSnapshot
}

func CloneChangeOrder(source ChangeOrder) ChangeOrder {
	return source
}
