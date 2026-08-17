package dispatch

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/service/solver"
)

type LedgerEntry struct {
	DemandID      string `json:"demand_id"`
	PlannedState  string `json:"planned_state"`
	ObservedState string `json:"observed_state"`
	ExceptionNote string `json:"exception_note"`
}

// ReconcileLedger compares the immutable dispatch snapshot with execution
// events. Terminal events are collapsed per demand, while an exception note
// remains visible for the dispatcher review queue.
func ReconcileLedger(plan d.Plan, events []d.ExecutionEvent) []LedgerEntry {
	planned := make(map[string]string)
	for _, trip := range plan.Trips {
		for _, demandID := range trip.DemandIDs {
			planned[demandID] = "planned"
		}
	}
	observed := make(map[string]d.ExecutionEvent)
	for _, event := range events {
		if event.DemandID == "" {
			continue
		}
		previous, exists := observed[event.DemandID]
		if !exists || event.At.After(previous.At) {
			observed[event.DemandID] = event
		}
	}
	ids := make([]string, 0, len(planned))
	for id := range planned {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]LedgerEntry, 0, len(ids))
	for _, id := range ids {
		entry := LedgerEntry{DemandID: id, PlannedState: planned[id], ObservedState: planned[id]}
		if event, exists := observed[id]; exists {
			entry.ObservedState = event.Kind
			entry.ExceptionNote = strings.TrimSpace(event.Reason)
		}
		result = append(result, entry)
	}
	return result
}

func SnapshotFingerprint(snapshot d.Snapshot) string {
	parts := []string{snapshot.PlanID, fmt.Sprint(snapshot.Version)}
	for _, trip := range snapshot.Trips {
		parts = append(parts, trip.ID, trip.VehicleID, trip.DriverID, trip.State)
		parts = append(parts, trip.DemandIDs...)
		parts = append(parts, solver.RouteFingerprintParts(trip.Legs)...)
	}
	digest := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(digest[:])
}

func HasUnresolvedException(entries []LedgerEntry) bool {
	for _, entry := range entries {
		if entry.ObservedState == "exception" && entry.ExceptionNote != "" {
			return true
		}
	}
	return false
}
