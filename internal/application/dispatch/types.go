package dispatch

import (
	"time"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type RequestMeta struct {
	RequestID      string
	IdempotencyKey string
}

type CatalogMutation func(*Catalog) error

type Catalog struct {
	Depots    []d.Depot    `json:"depots"`
	Stores    []d.Store    `json:"stores"`
	Vehicles  []d.Vehicle  `json:"vehicles"`
	Drivers   []d.Driver   `json:"drivers"`
	RoadRules []d.RoadRule `json:"road_rules"`
}

type DemandFilter struct {
	DepotID, ServiceDate, Status, Zone, Sort string
	Page, PageSize                           int
}

type DemandPage struct {
	Items    []d.Demand `json:"items"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
	Total    int        `json:"total"`
}

type PlanFilter struct {
	DepotID, State, ServiceDate, Sort string
	Page, PageSize                    int
}

type PlanPage struct {
	Items    []d.Plan `json:"items"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
	Total    int      `json:"total"`
}

type Adjustment struct {
	Action      string `json:"action" validate:"required,oneof=assign_vehicle assign_driver split_trip lock_store unlock_store recompute"`
	TripID      string `json:"trip_id"`
	DemandID    string `json:"demand_id"`
	StoreID     string `json:"store_id"`
	VehicleID   string `json:"vehicle_id"`
	DriverID    string `json:"driver_id"`
	BaseVersion int64  `json:"base_version" validate:"gte=1"`
	Reason      string `json:"reason" validate:"required,min=2,max=500"`
}

type AlertFilter struct {
	DepotID, Severity, Status, Sort string
	Page, PageSize                  int
}

type AlertPage struct {
	Items    []d.Alert `json:"items"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Total    int       `json:"total"`
}

type MetricsFilter struct {
	DepotID     string
	ServiceDate string
}

type SeedData struct {
	Catalog Catalog
	Demands []d.Demand
	Plans   []d.Plan
	Alerts  []d.Alert
	Now     time.Time
}

func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
