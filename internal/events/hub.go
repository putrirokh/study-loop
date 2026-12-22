// Package events is an in-process publish/subscribe hub for live
// updates. Subscribers are SSE stream handlers; publishers are service
// mutations (see ADR-0009). Single-instance by design — events are not
// persisted or fanned out across processes.
package events

import "sync"

// Event is a named signal; payloads stay minimal because clients react
// by re-fetching the fragments they render.
type Event struct {
	Type string
}

type Hub struct {
	mu      sync.Mutex
	nextID  int
	clients map[int]chan Event
}

func New() *Hub {
	return &Hub{clients: make(map[int]chan Event)}
}

// Subscribe registers a subscriber and returns its id plus a channel
// of events.
func (h *Hub) Subscribe() (int, <-chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextID
	h.nextID++
	ch := make(chan Event, 8)
	h.clients[id] = ch
	return id, ch
}

// Unsubscribe removes and closes the subscriber's channel.
func (h *Hub) Unsubscribe(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.clients[id]; ok {
		delete(h.clients, id)
		close(ch)
	}
}

// Publish fans the event out to every subscriber. A subscriber whose
// buffer is full is skipped, so a slow client can never block a
// mutation.
func (h *Hub) Publish(evt Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.clients {
		select {
		case ch <- evt:
		default:
		}
	}
}

// Subscribers reports how many clients are currently connected.
func (h *Hub) Subscribers() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}
