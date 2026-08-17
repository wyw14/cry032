package dispatch

import (
	"sort"
	"strings"
	"time"
)

type RestrictionDecision struct {
	RoadID       string    `json:"road_id"`
	Blocked      bool      `json:"blocked"`
	RuleReasons  []string  `json:"rule_reasons"`
	CheckedUntil time.Time `json:"checked_until"`
}

type RestrictionCalendar struct {
	rules map[string][]RoadRule
}

func NewRestrictionCalendar(rules []RoadRule) RestrictionCalendar {
	calendar := RestrictionCalendar{rules: make(map[string][]RoadRule)}
	for _, rule := range rules {
		if rule.RoadID == "" || rule.From.IsZero() || !rule.From.Before(rule.To) {
			continue
		}
		calendar.rules[rule.RoadID] = append(calendar.rules[rule.RoadID], rule)
	}
	for road := range calendar.rules {
		sort.SliceStable(calendar.rules[road], func(i, j int) bool { return calendar.rules[road][i].From.Before(calendar.rules[road][j].From) })
	}
	return calendar
}

func (c RestrictionCalendar) Check(leg Leg) RestrictionDecision {
	result := RestrictionDecision{RoadID: leg.RoadID, CheckedUntil: leg.EndsAt}
	for _, rule := range c.rules[leg.RoadID] {
		if Overlap(leg.StartsAt, leg.EndsAt, rule.From, rule.To) {
			result.Blocked = true
			reason := strings.TrimSpace(rule.Reason)
			if reason == "" {
				reason = "道路限行"
			}
			result.RuleReasons = append(result.RuleReasons, reason)
		}
	}
	return result
}

func (c RestrictionCalendar) CheckTrip(trip Trip) []RestrictionDecision {
	decisions := make([]RestrictionDecision, 0, len(trip.Legs))
	for _, leg := range trip.Legs {
		decisions = append(decisions, c.Check(leg))
	}
	return decisions
}

func (d RestrictionDecision) Explanation() string {
	if !d.Blocked {
		return "road window clear"
	}
	return strings.Join(d.RuleReasons, "；")
}
