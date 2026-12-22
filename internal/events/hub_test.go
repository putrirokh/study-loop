package events

import (
	"testing"
	"time"
)

func TestSubscribeReceivePublish(t *testing.T) {
	h := New()
	id, ch := h.Subscribe()

	h.Publish(Event{Type: "refresh"})

	select {
	case evt := <-ch:
		if evt.Type != "refresh" {
			t.Fatalf("event type = %q, want refresh", evt.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("no event received within a second")
	}

	h.Unsubscribe(id)
	if h.Subscribers() != 0 {
		t.Fatalf("Subscribers() = %d, want 0", h.Subscribers())
	}
}

func TestPublishWithoutSubscribers(t *testing.T) {
	h := New()
	h.Publish(Event{Type: "refresh"}) // must not panic or block
}

func TestSlowSubscriberIsSkippedNotBlocked(t *testing.T) {
	h := New()
	_, ch := h.Subscribe() // buffer of 8

	for i := 0; i < 20; i++ { // far more than the buffer
		h.Publish(Event{Type: "refresh"})
	}

	// Publish returned without blocking; buffered events still arrive.
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("expected at least one buffered event")
	}
}

func TestUnsubscribeClosesChannel(t *testing.T) {
	h := New()
	id, ch := h.Subscribe()
	h.Unsubscribe(id)

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("expected closed channel after unsubscribe")
		}
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after unsubscribe")
	}
}
