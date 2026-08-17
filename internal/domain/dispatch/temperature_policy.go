package dispatch

import "fmt"

type TemperaturePolicy struct {
	Min float64
	Max float64
}

func PolicyForZone(zone Zone) (TemperaturePolicy, bool) {
	switch zone {
	case Frozen:
		return TemperaturePolicy{Min: -25, Max: -18}, true
	case Chilled:
		return TemperaturePolicy{Min: 0, Max: 8}, true
	case Ambient:
		return TemperaturePolicy{Min: 10, Max: 30}, true
	default:
		return TemperaturePolicy{}, false
	}
}

func TemperatureDeviation(zone Zone, reading float64) (bool, string) {
	policy, ok := PolicyForZone(zone)
	if !ok {
		return false, ""
	}
	if reading < policy.Min || reading > policy.Max {
		return true, fmt.Sprintf("%s cargo temperature %.1f is outside %.1f..%.1f", zone, reading, policy.Min, policy.Max)
	}
	return false, ""
}
