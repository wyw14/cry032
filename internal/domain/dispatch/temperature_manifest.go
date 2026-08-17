package dispatch

import (
	"fmt"
	"math"
	"sort"
)

// LoadUnit is the dispatcher's auditable representation of one demand inside
// a vehicle.  Keeping the zone and stop sequence together prevents a later
// manual split from silently moving frozen cargo into a chilled compartment.
type LoadUnit struct {
	DemandID     string  `json:"demand_id"`
	Zone         Zone    `json:"zone"`
	Weight       float64 `json:"weight"`
	Volume       float64 `json:"volume"`
	StopSequence int     `json:"stop_sequence"`
}

type CompartmentManifest struct {
	Limits      map[Zone]float64 `json:"limits"`
	Used        map[Zone]float64 `json:"used"`
	TotalWeight float64          `json:"total_weight"`
	TotalVolume float64          `json:"total_volume"`
	Units       []LoadUnit       `json:"units"`
}

func NewCompartmentManifest(vehicle Vehicle) CompartmentManifest {
	limits := make(map[Zone]float64, len(vehicle.Compartments))
	for zone, capacity := range vehicle.Compartments {
		limits[zone] = capacity
	}
	return CompartmentManifest{Limits: limits, Used: make(map[Zone]float64)}
}

func (m *CompartmentManifest) Admit(demand Demand, maxWeight, maxVolume float64) error {
	if m == nil || demand.ID == "" || demand.Weight <= 0 || demand.Volume <= 0 {
		return fmt.Errorf("invalid load unit %s", demand.ID)
	}
	if maxWeight > 0 && m.TotalWeight+demand.Weight > maxWeight {
		return fmt.Errorf("weight limit exceeded by %s", demand.ID)
	}
	if maxVolume > 0 && m.TotalVolume+demand.Volume > maxVolume {
		return fmt.Errorf("volume limit exceeded by %s", demand.ID)
	}
	limit, knownZone := m.Limits[demand.Zone]
	if !knownZone || limit <= 0 || m.Used[demand.Zone]+demand.Weight > limit {
		return fmt.Errorf("temperature compartment %s cannot accept %s", demand.Zone, demand.ID)
	}
	for _, unit := range m.Units {
		if unit.DemandID == demand.ID {
			return fmt.Errorf("demand %s already loaded", demand.ID)
		}
	}
	m.Used[demand.Zone] += demand.Weight
	m.TotalWeight += demand.Weight
	m.TotalVolume += demand.Volume
	m.Units = append(m.Units, LoadUnit{DemandID: demand.ID, Zone: demand.Zone, Weight: demand.Weight, Volume: demand.Volume, StopSequence: len(m.Units) + 1})
	return nil
}

func (m CompartmentManifest) Remaining(zone Zone) float64 {
	remaining := m.Limits[zone] - m.Used[zone]
	if remaining < 0 || math.Abs(remaining) < 0.000001 {
		return 0
	}
	return remaining
}

func (m CompartmentManifest) OrderedUnits() []LoadUnit {
	units := append([]LoadUnit(nil), m.Units...)
	sort.SliceStable(units, func(i, j int) bool { return units[i].StopSequence < units[j].StopSequence })
	return units
}

func ValidateTemperatureMix(units []LoadUnit) error {
	seen := make(map[string]Zone, len(units))
	for _, unit := range units {
		if unit.DemandID == "" {
			return fmt.Errorf("load unit id is required")
		}
		if prior, exists := seen[unit.DemandID]; exists && prior != unit.Zone {
			return fmt.Errorf("demand %s changes temperature zone", unit.DemandID)
		}
		seen[unit.DemandID] = unit.Zone
	}
	return nil
}
