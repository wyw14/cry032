package callbacks

import (
	"context"
	"testing"
)

func TestPublishedEventPayloadCannotBeMutatedThroughAliases013(t *testing.T) {
	adapter := &Local{}
	payload := map[string]string{"status": "confirmed", "plan_id": "plan-013"}
	if err := adapter.Publish(context.Background(), Event{Topic: "plan.confirmed", ResourceID: "plan-013", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	payload["status"] = "cancelled"
	first := adapter.Events()
	if len(first) != 1 || first[0].Payload["status"] != "confirmed" {
		t.Fatalf("caller mutated stored callback: %#v", first)
	}
	first[0].Payload["status"] = "returned"
	second := adapter.Events()
	if second[0].Payload["status"] != "confirmed" {
		t.Fatalf("read result mutated callback history: %#v", second)
	}
}
