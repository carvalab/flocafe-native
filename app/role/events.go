package role

import (
	"context"
	"errors"
	"sync"
	"time"

	"app/auth"
	"app/hub"
)

// PinUsers lists the staff names for the device's PIN picker. In the Waiter
// and Kitchen roles it reads the hub's public picker; in the POS role it reads
// the local database.
func PinUsers() ([]PinUser, error) {
	r := CurrentRole()
	if r != Waiter && r != Kitchen {
		users, err := auth.ListPinUsers()
		if err != nil {
			return nil, err
		}
		out := make([]PinUser, 0, len(users))
		for _, u := range users {
			out = append(out, PinUser{ID: u.ID, Name: u.Name})
		}
		return out, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	c, err := ensureClient(ctx, r)
	if err != nil {
		return nil, err
	}
	users, err := c.PinUsers(ctx)
	if err != nil {
		return nil, err
	}
	if users == nil {
		return nil, errors.New("no staff with a PIN")
	}
	return users, nil
}

var (
	watchMu     sync.Mutex
	watchClient *Client
	watchSeq    int64
	watchEvent  hub.Event
	watchNotify = make(chan struct{})
	watchCancel context.CancelFunc
)

func stopEventWatch() {
	watchMu.Lock()
	if watchCancel != nil {
		watchCancel()
	}
	watchCancel = nil
	watchClient = nil
	close(watchNotify)
	watchNotify = make(chan struct{})
	watchMu.Unlock()
}

func startEventWatch(c *Client) {
	watchMu.Lock()
	if watchClient == c && watchCancel != nil {
		watchMu.Unlock()
		return
	}
	if watchCancel != nil {
		watchCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	watchClient, watchCancel = c, cancel
	watchSeq = 0
	watchEvent = hub.Event{}
	watchMu.Unlock()
	go func() {
		for {
			_ = c.Events(ctx, func(ev hub.Event) {
				watchMu.Lock()
				if watchClient == c {
					watchSeq++
					ev.Seq = watchSeq
					watchEvent = ev
					close(watchNotify)
					watchNotify = make(chan struct{})
				}
				watchMu.Unlock()
			})
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
	}()
}

// NextEvent waits for the next order or item change from the hub's SSE stream.
// It returns the event at once when its sequence is newer than afterSeq, and
// returns the same sequence after 20 s with no event.
func NextEvent(ctx context.Context, afterSeq int64) (hub.Event, error) {
	r := CurrentRole()
	if r != Waiter && r != Kitchen {
		return hub.Event{}, errors.New("events are only for the waiter and kitchen roles")
	}
	c, err := ensureClient(ctx, r)
	if err != nil {
		return hub.Event{}, err
	}
	startEventWatch(c)
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	for {
		watchMu.Lock()
		if watchClient == c && watchSeq > afterSeq {
			ev := watchEvent
			watchMu.Unlock()
			return ev, nil
		}
		ch := watchNotify
		same := watchClient == c
		watchMu.Unlock()
		if !same {
			return hub.Event{}, errors.New("hub connection changed")
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return hub.Event{}, ctx.Err()
		case <-timer.C:
			return hub.Event{Seq: afterSeq}, nil
		}
	}
}
