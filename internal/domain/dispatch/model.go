package dispatch

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("plan version conflict")
	ErrIncompatible = errors.New("cargo or route constraint failed")
	ErrInvalidEvent = errors.New("invalid execution event")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidState = errors.New("invalid state")
	ErrDuplicate    = errors.New("duplicate request")
)

type Role string

const (
	RoleAdmin      Role = "admin"
	RoleDispatcher Role = "dispatcher"
	RoleDriver     Role = "driver"
	RoleReviewer   Role = "reviewer"
)

type Actor struct {
	ID   string `json:"id"`
	Role Role   `json:"role"`
}

type Zone string

const (
	Frozen  Zone = "frozen"
	Chilled Zone = "chilled"
	Ambient Zone = "ambient"
)

type Depot struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
	Enabled  bool   `json:"enabled"`
}
type Store struct {
	ID      string `json:"id"`
	DepotID string `json:"depot_id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Locked  bool   `json:"locked"`
	Enabled bool   `json:"enabled"`
}
type Vehicle struct {
	ID            string           `json:"id"`
	DepotID       string           `json:"depot_id"`
	MaxWeight     float64          `json:"max_weight"`
	MaxVolume     float64          `json:"max_volume"`
	Compartments  map[Zone]float64 `json:"compartments"`
	AvailableFrom time.Time        `json:"available_from"`
	AvailableTo   time.Time        `json:"available_to"`
	Maintenance   bool             `json:"maintenance"`
	Version       int64            `json:"version"`
}
type Driver struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	MaxWorkMinutes int       `json:"max_work_minutes"`
	AvailableFrom  time.Time `json:"available_from"`
	AvailableTo    time.Time `json:"available_to"`
	Enabled        bool      `json:"enabled"`
	Version        int64     `json:"version"`
}
type Demand struct {
	ID            string    `json:"id"`
	DepotID       string    `json:"depot_id"`
	StoreID       string    `json:"store_id"`
	Zone          Zone      `json:"zone"`
	Weight        float64   `json:"weight"`
	Volume        float64   `json:"volume"`
	WindowStart   time.Time `json:"window_start"`
	WindowEnd     time.Time `json:"window_end"`
	Priority      int       `json:"priority"`
	UnloadMinutes int       `json:"unload_minutes"`
	ServiceDate   string    `json:"service_date"`
	Status        string    `json:"status"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}
type RoadRule struct {
	RoadID string    `json:"road_id"`
	From   time.Time `json:"from"`
	To     time.Time `json:"to"`
	Reason string    `json:"reason"`
}
type Leg struct {
	RoadID   string    `json:"road_id"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Minutes  int       `json:"minutes"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}
type Trip struct {
	ID              string    `json:"id"`
	VehicleID       string    `json:"vehicle_id"`
	DriverID        string    `json:"driver_id"`
	RouteCode       string    `json:"route_code"`
	DemandIDs       []string  `json:"demand_ids"`
	Legs            []Leg     `json:"legs"`
	State           string    `json:"state"`
	SnapshotVersion int64     `json:"snapshot_version"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
}
type Plan struct {
	ID           string          `json:"id"`
	DepotID      string          `json:"depot_id"`
	Version      int64           `json:"version"`
	State        string          `json:"state"`
	Trips        []Trip          `json:"trips"`
	LockedStores map[string]bool `json:"locked_stores"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
type ChangeOrder struct {
	ID          string            `json:"id"`
	PlanID      string            `json:"plan_id"`
	Reason      string            `json:"reason"`
	Action      string            `json:"action"`
	BaseVersion int64             `json:"base_version"`
	CreatedAt   time.Time         `json:"created_at"`
	CreatedBy   string            `json:"created_by"`
	Payload     map[string]string `json:"payload"`
}
type ExecutionEvent struct {
	ID          string    `json:"id"`
	TripID      string    `json:"trip_id"`
	DemandID    string    `json:"demand_id"`
	Kind        string    `json:"kind"`
	Reason      string    `json:"reason"`
	At          time.Time `json:"at"`
	Temperature float64   `json:"temperature"`
	RecordedBy  string    `json:"recorded_by"`
}

func (e ExecutionEvent) HasTemperatureReading() bool {
	return e.Temperature != 0 && !math.IsNaN(e.Temperature) && !math.IsInf(e.Temperature, 0)
}

type Alert struct {
	ID         string     `json:"id"`
	Code       string     `json:"code"`
	TripID     string     `json:"trip_id"`
	DemandID   string     `json:"demand_id"`
	Message    string     `json:"message"`
	Severity   string     `json:"severity"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}
type Snapshot struct {
	PlanID    string    `json:"plan_id"`
	Version   int64     `json:"version"`
	Trips     []Trip    `json:"trips"`
	CreatedAt time.Time `json:"created_at"`
}

type ReviewNote struct {
	ID        string    `json:"id"`
	PlanID    string    `json:"plan_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type AuditEntry struct {
	ID         string    `json:"id"`
	ActorID    string    `json:"actor_id"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	RequestID  string    `json:"request_id"`
	At         time.Time `json:"at"`
}

type ExecutionDiff struct {
	TripID       string `json:"trip_id"`
	DemandID     string `json:"demand_id"`
	PlannedState string `json:"planned_state"`
	ActualState  string `json:"actual_state"`
}

type FulfillmentMetrics struct {
	DepotID     string `json:"depot_id"`
	ServiceDate string `json:"service_date"`
	Total       int    `json:"total"`
	Delivered   int    `json:"delivered"`
	Rejected    int    `json:"rejected"`
	Returned    int    `json:"returned"`
	Late        int    `json:"late"`
}

func Compatible(zone Zone, compartments map[Zone]float64, weight float64) bool {
	return compartments[zone] >= weight
}
func Overlap(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

var nextExecutionStates = map[string][]string{
	"planned":    {"dispatched"},
	"dispatched": {"arrived", "exception"},
	"exception":  {"arrived", "returned"},
	"arrived":    {"delivered", "rejected", "exception"},
	"rejected":   {"returned"},
}

func ValidateEvent(current, next string) error {
	if !slices.Contains(nextExecutionStates[current], next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidEvent, current, next)
	}
	return nil
}

func (d Demand) Validate() error {
	if d.ID == "" || d.DepotID == "" || d.StoreID == "" || d.Weight <= 0 || d.Volume <= 0 || d.UnloadMinutes <= 0 {
		return ErrIncompatible
	}
	if d.WindowStart.IsZero() || !d.WindowStart.Before(d.WindowEnd) {
		return ErrIncompatible
	}
	switch d.Zone {
	case Frozen, Chilled, Ambient:
		return nil
	default:
		return ErrIncompatible
	}
}

func (t Trip) WindowOverlaps(other Trip) bool {
	return !t.StartsAt.IsZero() && !other.StartsAt.IsZero() && Overlap(t.StartsAt, t.EndsAt, other.StartsAt, other.EndsAt)
}
func (p Plan) Copy() Plan {
	p.Trips = slices.Clone(p.Trips)
	p.LockedStores = maps.Clone(p.LockedStores)
	for index := range p.Trips {
		p.Trips[index].DemandIDs = slices.Clone(p.Trips[index].DemandIDs)
		p.Trips[index].Legs = slices.Clone(p.Trips[index].Legs)
	}
	return p
}
func Metrics(events []ExecutionEvent) map[string]int {
	counts, completed := map[string]int{}, map[string]struct{}{}
	for _, event := range events {
		if _, exists := completed[event.DemandID]; exists {
			continue
		}
		switch event.Kind {
		case "delivered", "rejected", "returned":
			counts[event.Kind]++
			completed[event.DemandID] = struct{}{}
		}
	}
	return counts
}
func Explain(reason string) []string {
	parts := strings.Split(reason, ";")
	slices.Sort(parts)
	return parts
}
