package dispatch

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type demandCreator interface {
	CreateDemandAtomic(context.Context, string, d.Demand, d.AuditEntry) (d.Demand, error)
}

func (s *Service) CreateDemand(ctx context.Context, actor d.Actor, meta RequestMeta, demand d.Demand) (d.Demand, error) {
	if !can(actor, d.RoleDispatcher) {
		return d.Demand{}, d.ErrForbidden
	}
	if demand.ID == "" {
		demand.ID = "demand-" + uuid.NewString()
	}
	if err := demand.Validate(); err != nil {
		return d.Demand{}, err
	}
	if meta.IdempotencyKey == "" {
		return d.Demand{}, fmt.Errorf("%w: idempotency key required", d.ErrIncompatible)
	}
	catalog, err := s.store.Catalog(ctx)
	if err != nil {
		return d.Demand{}, err
	}
	if !catalogHasStore(catalog, demand.DepotID, demand.StoreID) {
		return d.Demand{}, d.ErrNotFound
	}
	demand.Status = "pending"
	demand.CreatedBy = actor.ID
	demand.CreatedAt = s.clock.Now()
	key := strings.Join([]string{actor.ID, "create-demand", meta.IdempotencyKey}, ":")
	audit := d.AuditEntry{ID: meta.RequestID + ":demand.create", ActorID: actor.ID, Action: "demand.create", Resource: "demand", ResourceID: demand.ID, RequestID: meta.RequestID, At: s.clock.Now()}
	if creator, ok := s.store.(demandCreator); ok {
		return creator.CreateDemandAtomic(ctx, key, demand, audit)
	}
	if existingID, err := s.store.Remember(ctx, key, demand.ID); err != nil {
		return d.Demand{}, err
	} else if existingID != "" {
		return s.store.GetDemand(ctx, existingID)
	}
	if err := s.store.PutDemand(ctx, demand); err != nil {
		return d.Demand{}, err
	}
	if err := s.audit(ctx, actor, meta, "demand.create", "demand", demand.ID); err != nil {
		return d.Demand{}, err
	}
	return demand, nil
}

func (s *Service) ListDemands(ctx context.Context, actor d.Actor, filter DemandFilter) (DemandPage, error) {
	if actor.ID == "" {
		return DemandPage{}, d.ErrForbidden
	}
	allowedSort := map[string]bool{"": true, "window_asc": true, "window_desc": true, "priority_desc": true}
	if !allowedSort[filter.Sort] {
		return DemandPage{}, fmt.Errorf("%w: unsupported demand sort", d.ErrIncompatible)
	}
	items, err := s.store.ListDemands(ctx, filter)
	if err != nil {
		return DemandPage{}, err
	}
	if filter.Sort == "priority_desc" {
		sort.SliceStable(items, func(i, j int) bool { return items[i].Priority > items[j].Priority })
	}
	page, size := normalizePage(filter.Page, filter.PageSize)
	total := len(items)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return DemandPage{Items: items[start:end], Page: page, PageSize: size, Total: total}, nil
}

func catalogHasStore(catalog Catalog, depotID, storeID string) bool {
	for _, store := range catalog.Stores {
		if store.ID == storeID && store.DepotID == depotID && store.Enabled {
			return true
		}
	}
	return false
}
