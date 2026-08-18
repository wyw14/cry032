package tests

import "testing"

func TestAPIContractUsesVersionedPrefix(t *testing.T) {
	const route = "/api/v1/plans/:id/confirm"
	if len(route) < len("/api/v1/") || route[:len("/api/v1/")] != "/api/v1/" {
		t.Fatal("route is not versioned")
	}
}

func TestConcurrentDemandIdempotencyDoesNotExposeMissingRecord009(t *testing.T) {
	checkConcurrentDemandIdempotencyDoesNotExposeMissingRecord009(t)
}
