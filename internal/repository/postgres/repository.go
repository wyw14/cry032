package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) PutPlan(ctx context.Context, plan d.Plan) error {
	payload, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	command, err := r.pool.Exec(ctx, `
		insert into delivery_plans(id,depot_id,version,state,payload,updated_at)
		values($1,$2,$3,$4,$5,$6)
		on conflict(id) do update set depot_id=excluded.depot_id,version=excluded.version,state=excluded.state,payload=excluded.payload,updated_at=excluded.updated_at
		where delivery_plans.version < excluded.version`, plan.ID, plan.DepotID, plan.Version, plan.State, payload, plan.UpdatedAt)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return d.ErrConflict
	}
	return nil
}

func (r *Repository) GetPlan(ctx context.Context, id string) (d.Plan, error) {
	var payload []byte
	if err := r.pool.QueryRow(ctx, `select payload from delivery_plans where id=$1`, id).Scan(&payload); err != nil {
		return d.Plan{}, mapNotFound(err)
	}
	var plan d.Plan
	return plan, json.Unmarshal(payload, &plan)
}

func (r *Repository) ListPlans(ctx context.Context, filter app.PlanFilter) ([]d.Plan, error) {
	rows, err := r.pool.Query(ctx, `select payload from delivery_plans where ($1='' or depot_id=$1) and ($2='' or state=$2)`, filter.DepotID, filter.State)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]d.Plan, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var plan d.Plan
		if err := json.Unmarshal(payload, &plan); err != nil {
			return nil, err
		}
		items = append(items, plan)
	}
	sort.Slice(items, func(i, j int) bool {
		if filter.Sort == "updated_asc" {
			return items[i].UpdatedAt.Before(items[j].UpdatedAt)
		}
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return items, rows.Err()
}

func (r *Repository) CommitPlan(ctx context.Context, expected int64, next d.Plan, snapshot *d.Snapshot, change *d.ChangeOrder) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	payload, err := json.Marshal(next)
	if err != nil {
		return err
	}
	var affected int64
	if expected == 0 {
		command, execErr := tx.Exec(ctx, `insert into delivery_plans(id,depot_id,version,state,payload,updated_at) values($1,$2,$3,$4,$5,$6) on conflict do nothing`, next.ID, next.DepotID, next.Version, next.State, payload, next.UpdatedAt)
		if execErr != nil {
			return execErr
		}
		affected = command.RowsAffected()
	} else {
		command, execErr := tx.Exec(ctx, `update delivery_plans set version=$3,state=$4,payload=$5,updated_at=$6 where id=$1 and depot_id=$2 and version=$7`, next.ID, next.DepotID, next.Version, next.State, payload, next.UpdatedAt, expected)
		if execErr != nil {
			return execErr
		}
		affected = command.RowsAffected()
	}
	if affected != 1 {
		return d.ErrConflict
	}
	if _, err := tx.Exec(ctx, `delete from delivery_trips where plan_id=$1`, next.ID); err != nil {
		return err
	}
	for _, trip := range next.Trips {
		tripPayload, marshalErr := json.Marshal(trip)
		if marshalErr != nil {
			return marshalErr
		}
		if _, err := tx.Exec(ctx, `insert into delivery_trips(id,plan_id,vehicle_id,driver_id,start_at,end_at,payload) values($1,$2,$3,$4,$5,$6,$7)`, trip.ID, next.ID, trip.VehicleID, trip.DriverID, nullableTime(trip.StartsAt), nullableTime(trip.EndsAt), tripPayload); err != nil {
			return mapConflict(err)
		}
	}
	if snapshot != nil {
		snapshotPayload, marshalErr := json.Marshal(snapshot)
		if marshalErr != nil {
			return marshalErr
		}
		if _, err := tx.Exec(ctx, `insert into plan_snapshots(plan_id,version,payload,created_at) values($1,$2,$3,$4)`, snapshot.PlanID, snapshot.Version, snapshotPayload, snapshot.CreatedAt); err != nil {
			return err
		}
	}
	if change != nil {
		changePayload, marshalErr := json.Marshal(change)
		if marshalErr != nil {
			return marshalErr
		}
		if _, err := tx.Exec(ctx, `insert into change_orders(id,plan_id,base_version,reason,action,payload,created_by,created_at) values($1,$2,$3,$4,$5,$6,$7,$8)`, change.ID, change.PlanID, change.BaseVersion, change.Reason, change.Action, changePayload, change.CreatedBy, change.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Repository) ConfirmPlan(ctx context.Context, planID string, expectedVersion int64, at time.Time) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var payload []byte
	if err := tx.QueryRow(ctx, `select payload from delivery_plans where id=$1 for update`, planID).Scan(&payload); err != nil {
		return mapNotFound(err)
	}
	var current d.Plan
	if err := json.Unmarshal(payload, &current); err != nil {
		return err
	}
	if current.Version != expectedVersion || current.State != "draft" {
		return d.ErrConflict
	}

	vehicleSet := make(map[string]struct{})
	for _, trip := range current.Trips {
		if trip.VehicleID != "" {
			vehicleSet[trip.VehicleID] = struct{}{}
		}
	}
	vehicleIDs := make([]string, 0, len(vehicleSet))
	for vehicleID := range vehicleSet {
		vehicleIDs = append(vehicleIDs, vehicleID)
	}
	sort.Strings(vehicleIDs)
	for _, vehicleID := range vehicleIDs {
		if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtext($1))`, vehicleID); err != nil {
			return err
		}
	}

	active := make([]d.Plan, 0)
	if len(vehicleIDs) > 0 {
		rows, queryErr := tx.Query(ctx, `
			select distinct p.payload
			from delivery_plans p
			join delivery_trips t on t.plan_id=p.id
			where p.id<>$1 and p.state in ('confirmed','executing')
			  and t.vehicle_id=any($2::text[])`, planID, vehicleIDs)
		if queryErr != nil {
			return queryErr
		}
		for rows.Next() {
			var activePayload []byte
			if scanErr := rows.Scan(&activePayload); scanErr != nil {
				rows.Close()
				return scanErr
			}
			var plan d.Plan
			if decodeErr := json.Unmarshal(activePayload, &plan); decodeErr != nil {
				rows.Close()
				return decodeErr
			}
			active = append(active, plan)
		}
		rowsErr := rows.Err()
		rows.Close()
		if rowsErr != nil {
			return rowsErr
		}
	}
	if len(d.VehicleWindowConflicts(current, active)) > 0 {
		return d.ErrIncompatible
	}

	next := current.Copy()
	next.State = "confirmed"
	next.Version++
	next.UpdatedAt = at
	nextPayload, err := json.Marshal(next)
	if err != nil {
		return err
	}
	command, err := tx.Exec(ctx, `
		update delivery_plans
		set version=$2,state=$3,payload=$4,updated_at=$5
		where id=$1 and version=$6 and state='draft'`, next.ID, next.Version, next.State, nextPayload, next.UpdatedAt, expectedVersion)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return d.ErrConflict
	}
	snapshot := d.Snapshot{PlanID: next.ID, Version: next.Version, Trips: next.Trips, CreatedAt: at}
	snapshotPayload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `insert into plan_snapshots(plan_id,version,payload,created_at) values($1,$2,$3,$4)`, snapshot.PlanID, snapshot.Version, snapshotPayload, snapshot.CreatedAt); err != nil {
		return mapConflict(err)
	}
	return tx.Commit(ctx)
}

func (r *Repository) PutSnapshot(ctx context.Context, snapshot d.Snapshot) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into plan_snapshots(plan_id,version,payload,created_at) values($1,$2,$3,$4)`, snapshot.PlanID, snapshot.Version, payload, snapshot.CreatedAt)
	return err
}

func (r *Repository) GetSnapshot(ctx context.Context, planID string, version int64) (d.Snapshot, error) {
	var payload []byte
	if err := r.pool.QueryRow(ctx, `select payload from plan_snapshots where plan_id=$1 and version=$2`, planID, version).Scan(&payload); err != nil {
		return d.Snapshot{}, mapNotFound(err)
	}
	var snapshot d.Snapshot
	return snapshot, json.Unmarshal(payload, &snapshot)
}

func (r *Repository) AppendEvent(ctx context.Context, event d.ExecutionEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into execution_events(id,trip_id,demand_id,kind,occurred_at,payload) values($1,$2,$3,$4,$5,$6)`, event.ID, event.TripID, event.DemandID, event.Kind, event.At, payload)
	return err
}

func (r *Repository) Events(ctx context.Context, tripID string) ([]d.ExecutionEvent, error) {
	rows, err := r.pool.Query(ctx, `select payload from execution_events where trip_id=$1 order by occurred_at,id`, tripID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]d.ExecutionEvent, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var event d.ExecutionEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			return nil, err
		}
		items = append(items, event)
	}
	return items, rows.Err()
}

func (r *Repository) PutChange(ctx context.Context, change d.ChangeOrder) error {
	payload, err := json.Marshal(change)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into change_orders(id,plan_id,base_version,reason,action,payload,created_by,created_at) values($1,$2,$3,$4,$5,$6,$7,$8)`, change.ID, change.PlanID, change.BaseVersion, change.Reason, change.Action, payload, change.CreatedBy, change.CreatedAt)
	return err
}

func (r *Repository) Catalog(ctx context.Context) (app.Catalog, error) {
	var payload []byte
	if err := r.pool.QueryRow(ctx, `select payload from catalog_state where id='default'`).Scan(&payload); err != nil {
		return app.Catalog{}, mapNotFound(err)
	}
	var catalog app.Catalog
	return catalog, json.Unmarshal(payload, &catalog)
}

func (r *Repository) SaveCatalog(ctx context.Context, catalog app.Catalog) error {
	payload, err := json.Marshal(catalog)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into catalog_state(id,payload,updated_at) values('default',$1,now()) on conflict(id) do update set payload=excluded.payload,updated_at=excluded.updated_at`, payload)
	return err
}

func (r *Repository) PutDemand(ctx context.Context, demand d.Demand) error {
	payload, err := json.Marshal(demand)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into delivery_demands(id,depot_id,store_id,service_date,zone,status,payload,created_at) values($1,$2,$3,$4,$5,$6,$7,$8)`, demand.ID, demand.DepotID, demand.StoreID, demand.ServiceDate, demand.Zone, demand.Status, payload, demand.CreatedAt)
	return err
}

func (r *Repository) GetDemand(ctx context.Context, id string) (d.Demand, error) {
	var payload []byte
	if err := r.pool.QueryRow(ctx, `select payload from delivery_demands where id=$1`, id).Scan(&payload); err != nil {
		return d.Demand{}, mapNotFound(err)
	}
	var demand d.Demand
	return demand, json.Unmarshal(payload, &demand)
}

func (r *Repository) ListDemands(ctx context.Context, filter app.DemandFilter) ([]d.Demand, error) {
	rows, err := r.pool.Query(ctx, `select payload from delivery_demands where ($1='' or depot_id=$1) and ($2='' or service_date=$2) and ($3='' or status=$3) and ($4='' or zone=$4)`, filter.DepotID, filter.ServiceDate, filter.Status, filter.Zone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]d.Demand, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var demand d.Demand
		if err := json.Unmarshal(payload, &demand); err != nil {
			return nil, err
		}
		items = append(items, demand)
	}
	return items, rows.Err()
}

func (r *Repository) PutAlert(ctx context.Context, alert d.Alert) error {
	payload, err := json.Marshal(alert)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into dispatch_alerts(id,code,trip_id,demand_id,severity,status,payload,created_at) values($1,$2,$3,$4,$5,$6,$7,$8) on conflict(id) do update set status=excluded.status,payload=excluded.payload`, alert.ID, alert.Code, alert.TripID, alert.DemandID, alert.Severity, alert.Status, payload, alert.CreatedAt)
	return err
}

func (r *Repository) ListAlerts(ctx context.Context, filter app.AlertFilter) ([]d.Alert, error) {
	rows, err := r.pool.Query(ctx, `select payload from dispatch_alerts where ($1='' or severity=$1) and ($2='' or status=$2) order by created_at desc`, filter.Severity, filter.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]d.Alert, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var alert d.Alert
		if err := json.Unmarshal(payload, &alert); err != nil {
			return nil, err
		}
		items = append(items, alert)
	}
	return items, rows.Err()
}

func (r *Repository) ResolveAlert(ctx context.Context, id, reason string, at time.Time) error {
	command, err := r.pool.Exec(ctx, `update dispatch_alerts set status='resolved',resolution_reason=$2,resolved_at=$3,payload=jsonb_set(jsonb_set(payload,'{Status}','"resolved"'),'{ResolvedAt}',to_jsonb($3::timestamptz)) where id=$1 and status='open'`, id, reason, at)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return d.ErrNotFound
	}
	return nil
}

func (r *Repository) PutReview(ctx context.Context, note d.ReviewNote) error {
	payload, err := json.Marshal(note)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into plan_reviews(id,plan_id,author_id,body,payload,created_at) values($1,$2,$3,$4,$5,$6)`, note.ID, note.PlanID, note.AuthorID, note.Body, payload, note.CreatedAt)
	return err
}

func (r *Repository) Reviews(ctx context.Context, planID string) ([]d.ReviewNote, error) {
	rows, err := r.pool.Query(ctx, `select payload from plan_reviews where plan_id=$1 order by created_at`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]d.ReviewNote, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var note d.ReviewNote
		if err := json.Unmarshal(payload, &note); err != nil {
			return nil, err
		}
		items = append(items, note)
	}
	return items, rows.Err()
}

func (r *Repository) Audit(ctx context.Context, entry d.AuditEntry) error {
	payload, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `insert into audit_events(id,actor_id,action,resource,resource_id,request_id,payload,created_at) values($1,$2,$3,$4,$5,$6,$7,$8)`, entry.ID, entry.ActorID, entry.Action, entry.Resource, entry.ResourceID, entry.RequestID, payload, entry.At)
	return err
}

func (r *Repository) Metrics(ctx context.Context, filter app.MetricsFilter) (d.FulfillmentMetrics, error) {
	result := d.FulfillmentMetrics{DepotID: filter.DepotID, ServiceDate: filter.ServiceDate}
	if err := r.pool.QueryRow(ctx, `select count(*) from delivery_demands where ($1='' or depot_id=$1) and ($2='' or service_date=$2)`, filter.DepotID, filter.ServiceDate).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := r.pool.Query(ctx, `select kind,count(distinct demand_id) from execution_events group by kind`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var count int
		if err := rows.Scan(&kind, &count); err != nil {
			return result, err
		}
		switch kind {
		case "delivered":
			result.Delivered = count
		case "rejected":
			result.Rejected = count
		case "returned":
			result.Returned = count
		}
	}
	_ = r.pool.QueryRow(ctx, `select count(*) from dispatch_alerts where code='late_risk'`).Scan(&result.Late)
	return result, rows.Err()
}

func (r *Repository) Remember(ctx context.Context, key, value string) (string, error) {
	var stored string
	var existed bool
	err := r.pool.QueryRow(ctx, `with inserted as (
		insert into idempotency_keys(key,value,created_at) values($1,$2,now()) on conflict do nothing returning value
	) select value,false from inserted union all select value,true from idempotency_keys where key=$1 limit 1`, key, value).Scan(&stored, &existed)
	if err != nil {
		return "", err
	}
	if existed {
		return stored, nil
	}
	return "", nil
}

func (r *Repository) RememberValue(ctx context.Context, key, value string) error {
	_, err := r.pool.Exec(ctx, `insert into idempotency_keys(key,value,created_at) values($1,$2,now()) on conflict(key) do update set value=excluded.value`, key, value)
	return err
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return d.ErrNotFound
	}
	return err
}

func mapConflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23P01" || pgErr.Code == "23505") {
		return d.ErrConflict
	}
	return err
}

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}
