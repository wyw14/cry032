package dispatch

import (
	"context"
	"strings"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func (s *Service) GetCatalog(ctx context.Context, actor d.Actor) (Catalog, error) {
	if actor.ID == "" {
		return Catalog{}, d.ErrForbidden
	}
	return s.store.Catalog(ctx)
}

func (s *Service) UpdateVehicle(ctx context.Context, actor d.Actor, meta RequestMeta, vehicle d.Vehicle) error {
	if !can(actor, d.RoleDispatcher) || strings.TrimSpace(vehicle.ID) == "" || strings.TrimSpace(vehicle.DepotID) == "" || vehicle.MaxWeight <= 0 || vehicle.MaxVolume <= 0 {
		return d.ErrForbidden
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return err
	}
	found := false
	for index := range catalog.Vehicles {
		if catalog.Vehicles[index].ID != vehicle.ID {
			continue
		}
		if vehicle.Version != catalog.Vehicles[index].Version {
			return d.ErrConflict
		}
		vehicle.Version++
		catalog.Vehicles[index] = vehicle
		found = true
		break
	}
	if !found {
		vehicle.Version = 1
		catalog.Vehicles = append(catalog.Vehicles, vehicle)
	}
	if err := s.store.SaveCatalog(ctx, catalog); err != nil {
		return err
	}
	return s.audit(ctx, actor, meta, "vehicle.update", "vehicle", vehicle.ID)
}

func (s *Service) UpdateRoadRule(ctx context.Context, actor d.Actor, meta RequestMeta, rule d.RoadRule) error {
	if !can(actor, d.RoleDispatcher) || rule.RoadID == "" || rule.From.IsZero() || !rule.From.Before(rule.To) || strings.TrimSpace(rule.Reason) == "" {
		return d.ErrForbidden
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return err
	}
	replaced := false
	for index := range catalog.RoadRules {
		if catalog.RoadRules[index].RoadID == rule.RoadID {
			catalog.RoadRules[index] = rule
			replaced = true
			break
		}
	}
	if !replaced {
		catalog.RoadRules = append(catalog.RoadRules, rule)
	}
	if err := s.store.SaveCatalog(ctx, catalog); err != nil {
		return err
	}
	return s.audit(ctx, actor, meta, "road-rule.update", "road_rule", rule.RoadID)
}
