package events

import "testing"

func TestEventAttributesAreIsolatedForPublishersAndHistorySnapshots(t *testing.T) {
	t.Run("publisher", func(t *testing.T) {
		bus := NewBus()
		bus.Subscribe(func(event Event) {
			event.Attributes["owner"] = "subscriber"
		})

		attributes := map[string]string{"owner": "publisher"}
		bus.Publish(Event{Type: ExecutionStarted, Attributes: attributes})
		if got := attributes["owner"]; got != "publisher" {
			t.Fatalf("publisher attributes were changed by a subscriber: got %q", got)
		}
	})

	t.Run("history snapshot", func(t *testing.T) {
		bus := NewBus()
		history := NewHistory(4)
		bus.Subscribe(history.Handler())
		bus.Publish(Event{Type: ExecutionStarted, Attributes: map[string]string{"owner": "publisher"}})

		first := history.List()
		if len(first) != 1 {
			t.Fatalf("history length = %d, want 1", len(first))
		}
		first[0].Attributes["owner"] = "caller"
		second := history.List()
		if got := second[0].Attributes["owner"]; got != "publisher" {
			t.Fatalf("history snapshot changed stored attributes: got %q", got)
		}
	})
}
