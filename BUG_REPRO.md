# Bug Reproduction

## Bug

Two overlapping plans using the same vehicle can both be confirmed when the
confirmation requests arrive concurrently. The confirmation boundary does not
atomically re-check the vehicle overlap.

## Trigger

Create two draft plans with the same vehicle and overlapping trip intervals,
then confirm both plans concurrently.

## Error

go test -race ./tests -run '^TestConcurrentConfirmRejectsOverlappingVehiclePlans002$' -count=1 -timeout=20s
fails with:

expected one winner and one vehicle conflict: wins=2 conflicts=0
