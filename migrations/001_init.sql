create extension if not exists btree_gist;

create table if not exists catalog_state(
  id text primary key,
  payload jsonb not null,
  updated_at timestamptz not null default now()
);

create table if not exists delivery_demands(
  id text primary key,
  depot_id text not null,
  store_id text not null,
  service_date date not null,
  zone text not null check(zone in ('frozen','chilled','ambient')),
  status text not null check(status in ('pending','planned','dispatched','delivered','rejected','returned','cancelled')),
  payload jsonb not null,
  created_at timestamptz not null
);
create index if not exists idx_delivery_demands_filter on delivery_demands(depot_id,service_date,status,zone);

create table if not exists delivery_plans(
  id text primary key,
  depot_id text not null,
  version bigint not null check(version > 0),
  state text not null check(state in ('draft','confirmed','executing','completed','cancelled')),
  payload jsonb not null default '{}'::jsonb,
  updated_at timestamptz not null
);
create index if not exists idx_delivery_plans_filter on delivery_plans(depot_id,state,updated_at);

create table if not exists plan_snapshots(
  plan_id text not null references delivery_plans(id) on delete cascade,
  version bigint not null check(version > 0),
  payload jsonb not null,
  created_at timestamptz not null,
  primary key(plan_id,version)
);

create table if not exists delivery_trips(
  id text primary key,
  plan_id text not null references delivery_plans(id) on delete cascade,
  vehicle_id text not null,
  driver_id text not null,
  start_at timestamptz,
  end_at timestamptz,
  payload jsonb not null default '{}'::jsonb
);

create table if not exists execution_events(
  id text primary key,
  trip_id text not null,
  demand_id text not null,
  kind text not null,
  occurred_at timestamptz not null,
  payload jsonb not null default '{}'::jsonb
);
create index if not exists idx_execution_events_trip on execution_events(trip_id,occurred_at,id);

create table if not exists change_orders(
  id text primary key,
  plan_id text not null references delivery_plans(id) on delete cascade,
  base_version bigint not null,
  reason text not null,
  action text not null,
  payload jsonb not null default '{}'::jsonb,
  created_by text not null,
  created_at timestamptz not null
);

create table if not exists dispatch_alerts(
  id text primary key,
  code text not null,
  trip_id text not null default '',
  demand_id text not null default '',
  severity text not null check(severity in ('low','medium','high','critical')),
  status text not null check(status in ('open','resolved')),
  resolution_reason text not null default '',
  resolved_at timestamptz,
  payload jsonb not null,
  created_at timestamptz not null
);
create index if not exists idx_dispatch_alerts_queue on dispatch_alerts(status,severity,created_at desc);

create table if not exists plan_reviews(
  id text primary key,
  plan_id text not null references delivery_plans(id) on delete cascade,
  author_id text not null,
  body text not null,
  payload jsonb not null,
  created_at timestamptz not null
);

create table if not exists audit_events(
  id text primary key,
  actor_id text not null,
  action text not null,
  resource text not null,
  resource_id text not null,
  request_id text not null,
  payload jsonb not null,
  created_at timestamptz not null
);
create index if not exists idx_audit_events_resource on audit_events(resource,resource_id,created_at);

create table if not exists idempotency_keys(
  key text primary key,
  value text not null,
  created_at timestamptz not null
);

do $$
begin
  if not exists (select 1 from pg_constraint where conname='no_vehicle_overlap') then
    alter table delivery_trips add constraint no_vehicle_overlap exclude using gist(vehicle_id with =, tstzrange(start_at,end_at,'[)') with &&);
  end if;
end $$;
