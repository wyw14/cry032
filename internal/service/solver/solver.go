package solver

import (
	"context"
	"fmt"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"sort"
	"time"
)

type Input struct {
	Vehicle d.Vehicle
	Driver  d.Driver
	Demands []d.Demand
	Roads   map[string][]d.Leg
	Rules   []d.RoadRule
}
type Result struct {
	Trip      d.Trip
	Conflicts []string
	Reasons   []string
	Err       error
}

func Solve(in Input, now time.Time) Result {
	return SolveContext(context.Background(), in, now)
}

func SolveContext(ctx context.Context, in Input, now time.Time) Result {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Result{Err: err}
	}
	demands := append([]d.Demand(nil), in.Demands...)
	sort.SliceStable(demands, func(i, j int) bool { return demands[i].Priority > demands[j].Priority })
	trip := d.Trip{ID: "candidate-" + in.Vehicle.ID, VehicleID: in.Vehicle.ID, DriverID: in.Driver.ID, State: "planned"}
	usedWeight := map[d.Zone]float64{}
	usedVolume := float64(0)
	usedWeightTotal := float64(0)
	maxWeight := in.Vehicle.MaxWeight
	if maxWeight <= 0 {
		maxWeight = 1e18
	}
	maxVolume := in.Vehicle.MaxVolume
	if maxVolume <= 0 {
		maxVolume = 1e18
	}
	reasons := []string{}
	conflicts := []string{}
	if in.Vehicle.Maintenance {
		return Result{Trip: trip, Conflicts: []string{"vehicle " + in.Vehicle.ID + " is under maintenance"}}
	}
	if !in.Vehicle.AvailableFrom.IsZero() && now.Before(in.Vehicle.AvailableFrom) || !in.Vehicle.AvailableTo.IsZero() && now.After(in.Vehicle.AvailableTo) {
		conflicts = append(conflicts, "vehicle availability window does not include planning time")
	}
	if !in.Driver.AvailableFrom.IsZero() && now.Before(in.Driver.AvailableFrom) || !in.Driver.AvailableTo.IsZero() && now.After(in.Driver.AvailableTo) {
		conflicts = append(conflicts, "driver availability window does not include planning time")
	}
	tripStarts := now
	if len(demands) > 0 && !demands[0].WindowStart.IsZero() {
		tripStarts = demands[0].WindowStart.Add(-30 * time.Minute)
		for _, item := range demands[1:] {
			candidate := item.WindowStart.Add(-30 * time.Minute)
			if candidate.Before(tripStarts) {
				tripStarts = candidate
			}
		}
	}
	tripEnds := tripStarts
	workMinutes := 0
	for _, item := range demands {
		if err := ctx.Err(); err != nil {
			return Result{Trip: trip, Conflicts: conflicts, Reasons: reasons, Err: err}
		}
		if item.ID == "" || item.Weight <= 0 || item.WindowStart.IsZero() || !item.WindowStart.Before(item.WindowEnd) {
			conflicts = append(conflicts, fmt.Sprintf("demand %s is invalid", item.ID))
			continue
		}
		if !d.Compatible(item.Zone, in.Vehicle.Compartments, item.Weight+usedWeight[item.Zone]) {
			conflicts = append(conflicts, fmt.Sprintf("demand %s exceeds %s compartment", item.ID, item.Zone))
			continue
		}
		if usedWeightTotal+item.Weight > maxWeight {
			conflicts = append(conflicts, fmt.Sprintf("demand %s exceeds vehicle max weight", item.ID))
			continue
		}
		if usedVolume+item.Volume > maxVolume {
			conflicts = append(conflicts, fmt.Sprintf("demand %s exceeds vehicle volume", item.ID))
			continue
		}
		arrival := tripEnds.Add(30 * time.Minute)
		if arrival.Before(item.WindowStart) {
			arrival = item.WindowStart
		}
		completion := arrival.Add(time.Duration(item.UnloadMinutes) * time.Minute)
		if completion.After(item.WindowEnd) {
			conflicts = append(conflicts, fmt.Sprintf("demand %s misses delivery window", item.ID))
			continue
		}
		roadID := "road-local"
		if item.StoreID != "" {
			roadID = "road-" + item.StoreID
		}
		leg := d.Leg{RoadID: roadID, From: "depot", To: item.StoreID, Minutes: 30, StartsAt: tripEnds, EndsAt: arrival}
		blocked := false
		for _, rule := range in.Rules {
			if rule.RoadID == roadID && d.Overlap(leg.StartsAt, leg.EndsAt, rule.From, rule.To) {
				conflicts = append(conflicts, fmt.Sprintf("demand %s crosses restriction %s", item.ID, rule.Reason))
				blocked = true
			}
		}
		if blocked {
			continue
		}
		trip.DemandIDs = append(trip.DemandIDs, item.ID)
		trip.Legs = append(trip.Legs, leg)
		usedWeight[item.Zone] += item.Weight
		usedWeightTotal += item.Weight
		usedVolume += item.Volume
		workMinutes += leg.Minutes + item.UnloadMinutes
		tripEnds = completion
		reasons = append(reasons, fmt.Sprintf("demand %s fits %s compartment, %.1f/%.1f weight and %.1f/%.1f volume", item.ID, item.Zone, usedWeightTotal, maxWeight, usedVolume, maxVolume))
	}
	if in.Driver.MaxWorkMinutes > 0 && workMinutes > in.Driver.MaxWorkMinutes {
		conflicts = append(conflicts, fmt.Sprintf("driver work time %d exceeds %d minutes", workMinutes, in.Driver.MaxWorkMinutes))
	}
	trip.StartsAt = tripStarts
	trip.EndsAt = tripEnds
	if len(trip.DemandIDs) > 0 {
		trip.SnapshotVersion = 1
	}
	if err := ctx.Err(); err != nil {
		return Result{Trip: trip, Conflicts: conflicts, Reasons: reasons, Err: err}
	}
	return Result{Trip: trip, Conflicts: conflicts, Reasons: reasons}
}
func CheckRoadWindow(legs []d.Leg, rules []d.RoadRule) []string {
	out := []string{}
	for _, leg := range legs {
		for _, rule := range rules {
			if leg.RoadID == rule.RoadID && d.Overlap(leg.StartsAt, leg.EndsAt, rule.From, rule.To) {
				out = append(out, leg.RoadID+":"+rule.Reason)
			}
		}
	}
	sort.Strings(out)
	return out
}
