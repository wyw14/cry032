insert into catalog_state(id,payload)
values ('default', '{
  "depots":[{"ID":"depot-north","Name":"北区冷链中心","Timezone":"Asia/Shanghai","Enabled":true}],
  "stores":[{"ID":"store-river","DepotID":"depot-north","Name":"滨河门店","Address":"滨河路 18 号","Enabled":true},{"ID":"store-lake","DepotID":"depot-north","Name":"湖畔门店","Address":"湖畔路 6 号","Enabled":true}],
  "vehicles":[{"ID":"truck-01","DepotID":"depot-north","MaxWeight":1800,"MaxVolume":16,"Compartments":{"frozen":600,"chilled":700,"ambient":500},"AvailableFrom":"2026-08-17T08:00:00Z","AvailableTo":"2026-08-17T20:00:00Z","Maintenance":false,"Version":1}],
  "drivers":[{"ID":"driver-li","Name":"李师傅","MaxWorkMinutes":480,"AvailableFrom":"2026-08-17T08:00:00Z","AvailableTo":"2026-08-17T18:00:00Z","Enabled":true,"Version":1}],
  "road_rules":[{"RoadID":"road-store-river","From":"2026-08-17T08:30:00Z","To":"2026-08-17T09:30:00Z","Reason":"早市限行"}]
}'::jsonb)
on conflict(id) do nothing;

insert into delivery_demands(id,depot_id,store_id,service_date,zone,status,payload,created_at)
values
('demand-frozen','depot-north','store-river','2026-08-17','frozen','pending','{"ID":"demand-frozen","DepotID":"depot-north","StoreID":"store-river","Zone":"frozen","Weight":260,"Volume":3.2,"WindowStart":"2026-08-17T10:00:00Z","WindowEnd":"2026-08-17T12:00:00Z","Priority":3,"UnloadMinutes":25,"ServiceDate":"2026-08-17","Status":"pending"}'::jsonb,'2026-08-17T08:00:00Z')
on conflict(id) do nothing;

insert into dispatch_alerts(id,code,trip_id,demand_id,severity,status,payload,created_at)
values('alert-temp','temperature_deviation','trip-executing','demand-frozen','high','open','{"ID":"alert-temp","Code":"temperature_deviation","TripID":"trip-executing","DemandID":"demand-frozen","Message":"冷藏舱温度高于阈值","Severity":"high","Status":"open"}'::jsonb,'2026-08-17T08:20:00Z')
on conflict(id) do nothing;
