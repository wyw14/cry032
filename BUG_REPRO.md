# Bug Reproduction

## Bug

Fulfillment metrics aggregate execution events and late alerts outside the
requested depot, service date, and route. A scoped dashboard therefore leaks
and mixes other operational data.

## Trigger

Seed demands, execution events, and late alerts across two depots, dates, and
routes, then query one depot/date/route scope.

## Error

go test ./tests -run '^TestFulfillmentMetricsScope005$' -count=20
fails with:

scoped metrics leaked another depot/date/route: Total=2 Delivered=2 Late=3
