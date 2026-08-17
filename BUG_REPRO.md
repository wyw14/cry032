# Bug Reproduction

## Bug

Temperature readings outside the requirement temperature policy do not create a
demand-scoped alert, so the cold-chain exception is absent from the alert
queue.

## Trigger

Report an arrival temperature of 12 degrees for a refrigerated demand or
-10 degrees for a frozen demand, then list the resulting alerts.

## Error

go test ./tests -run '^TestTemperatureDeviationCreatesAlert003r2$' -count=20
fails with:

temperature alerts lost demand scope: map[string]bool{}
