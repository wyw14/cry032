package dispatch

type VehicleWindowConflict struct {
	VehicleID       string
	CandidateTrip   string
	ConflictingTrip string
}

func VehicleWindowConflicts(candidate Plan, active []Plan) []VehicleWindowConflict {
	conflicts := make([]VehicleWindowConflict, 0)
	for _, candidateTrip := range candidate.Trips {
		if candidateTrip.VehicleID == "" || candidateTrip.StartsAt.IsZero() || candidateTrip.EndsAt.IsZero() {
			continue
		}
		for _, plan := range active {
			for _, activeTrip := range plan.Trips {
				if candidateTrip.VehicleID != activeTrip.VehicleID || !candidateTrip.WindowOverlaps(activeTrip) {
					continue
				}
				conflicts = append(conflicts, VehicleWindowConflict{
					VehicleID:       candidateTrip.VehicleID,
					CandidateTrip:   candidateTrip.ID,
					ConflictingTrip: activeTrip.ID,
				})
			}
		}
	}
	return conflicts
}
