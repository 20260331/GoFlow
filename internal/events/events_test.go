package events

import "testing"

func TestBusPublishDeliversIndependentAttributeSnapshots(t *testing.T) {
	bus := NewBus()
	var received Event
	bus.Subscribe(func(event Event) {
		received = event
	})

	attributes := map[string]string{"status": "queued"}
	bus.Publish(Event{Type: ExecutionStarted, Attributes: attributes})
	attributes["status"] = "changed-after-publish"

	if got := received.Attributes["status"]; got != "queued" {
		t.Fatalf("handler received aliased attributes: got %q, want %q", got, "queued")
	}
}

func TestHistoryListReturnsIndependentAttributeSnapshots(t *testing.T) {
	history := NewHistory(10)
	event := Event{Type: ExecutionFinished, Attributes: map[string]string{"status": "succeeded"}}
	history.Handler()(event)

	event.Attributes["status"] = "changed-after-record"
	first := history.List()
	if got := first[0].Attributes["status"]; got != "succeeded" {
		t.Fatalf("history stored aliased attributes: got %q, want %q", got, "succeeded")
	}

	first[0].Attributes["status"] = "changed-after-list"
	second := history.List()
	if got := second[0].Attributes["status"]; got != "succeeded" {
		t.Fatalf("history exposed aliased attributes: got %q, want %q", got, "succeeded")
	}
}
