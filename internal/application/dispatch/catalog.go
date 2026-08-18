package dispatch

import (
	"context"
	"strings"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type catalogUpdater interface {
	UpdateCatalogAtomic(context.Context, CatalogMutation, d.AuditEntry) error
}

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
	mutation := func(catalog *Catalog) error {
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
		return nil
	}
	audit := d.AuditEntry{ID: meta.RequestID + ":vehicle.update", ActorID: actor.ID, Action: "vehicle.update", Resource: "vehicle", ResourceID: vehicle.ID, RequestID: meta.RequestID, At: s.clock.Now()}
	if updater, ok := s.store.(catalogUpdater); ok {
		return updater.UpdateCatalogAtomic(ctx, mutation, audit)
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return err
	}
	if err := mutation(&catalog); err != nil {
		return err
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
	mutation := func(catalog *Catalog) error {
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
		return nil
	}
	audit := d.AuditEntry{ID: meta.RequestID + ":road-rule.update", ActorID: actor.ID, Action: "road-rule.update", Resource: "road_rule", ResourceID: rule.RoadID, RequestID: meta.RequestID, At: s.clock.Now()}
	if updater, ok := s.store.(catalogUpdater); ok {
		return updater.UpdateCatalogAtomic(ctx, mutation, audit)
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return err
	}
	if err := mutation(&catalog); err != nil {
		return err
	}
	if err := s.store.SaveCatalog(ctx, catalog); err != nil {
		return err
	}
	return s.audit(ctx, actor, meta, "road-rule.update", "road_rule", rule.RoadID)
}
