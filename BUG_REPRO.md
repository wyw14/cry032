# Bug Reproduction

## Bug

The dispatch planner accepts a trip whose end time is outside the available
window of the assigned vehicle and driver. The plan remains a normal draft
instead of entering review with a resource conflict.

## Trigger

Create a plan whose vehicle and driver are available at the trip start but
their availability ends before the trip end, then submit the plan for
planning.

## Error

go test ./tests -run '^TestPlanRejectsTripBeyondResourceAvailability001$' -count=20
fails with:

expected review state for unavailable resources, got "draft"
