package hub

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Event is one SSE message: an order or one of its items changed status.
type Event struct {
	Seq     int64  `json:"seq"`
	Kind    string `json:"kind"`
	OrderID int64  `json:"order_id"`
}

type broker struct {
	mu   sync.Mutex
	seq  int64
	subs map[chan Event]struct{}
}

func newBroker() *broker {
	return &broker{subs: map[chan Event]struct{}{}}
}

func (b *broker) subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 8)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
}

// publish assigns the next sequence number and sends the event to every
// subscriber. A subscriber that cannot keep up is dropped (its stream closes
// and the client reconnects and reads the full list again).
func (b *broker) publish(kind string, orderID int64) Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.seq++
	ev := Event{Seq: b.seq, Kind: kind, OrderID: orderID}
	for ch := range b.subs {
		select {
		case ch <- ev:
		default:
			delete(b.subs, ch)
			close(ch)
		}
	}
	return ev
}

// seq returns the last sequence number.
func (b *broker) lastSeq() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seq
}

func (h *Hub) eventsHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.session(r); !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unavailable")
		return
	}
	// Subscribe before saying connected, so a change published right after the
	// client sees the stream open is not lost.
	ch, cancel := h.events.subscribe()
	defer cancel()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	// A client that closes and reopens its stream passes the last sequence it
	// saw as after=N. If a change landed in the gap, report the latest one at
	// once so the client reads the full list again.
	if raw := r.URL.Query().Get("after"); raw != "" {
		if after, err := strconv.ParseInt(raw, 10, 64); err == nil {
			if last := h.events.lastSeq(); last > after {
				data, _ := json.Marshal(Event{Seq: last})
				_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
		}
	}
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			data, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-ping.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}
