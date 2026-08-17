# Bug Reproduction

## Bug

Changing a route leg's road, endpoints, duration, or timestamps does not
change the execution snapshot fingerprint. Distinct route plans can therefore
share one fingerprint.

## Trigger

Create an execution snapshot, change a route leg field, and compute the
snapshot fingerprint again.

## Error

go test ./tests -run '^TestSnapshotFingerprintIncludesRouteLegChanges004$' -count=20
fails with:

route change produced the same snapshot fingerprint
