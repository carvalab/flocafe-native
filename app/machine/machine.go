// Package machine is a thin XState v6 shaped layer over github.com/looplab/fsm.
// It keeps the state as a plain string (the FloCafe DB column value), runs the
// guards in Check, and returns effects as data instead of running IO.
package machine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/looplab/fsm"
)

// Event is one input for a machine.
type Event struct {
	Name string
	Data any
}

// Reason says why a move is refused. It is also an error, so a guard can
// return Reason{...} directly.
type Reason struct {
	Code    string
	Message string
}

func (r Reason) Error() string { return r.Code + ": " + r.Message }

// Effect is a side effect as data. The caller runs it.
type Effect struct {
	Kind string
	Data any
}

// T is one transition. The first transition whose guard passes wins.
type T[C any] struct {
	Event  string
	From   []string
	To     string
	Guard  func(C, Event) error
	Update func(C, Event) (C, []Effect)
}

// Def is a machine definition as data.
type Def[C any] struct {
	ID      string
	Initial string
	States  []string
	// Legacy names read-only states that exist only in old DB rows. No
	// transition targets them, so reachability from Initial skips them.
	Legacy []string
	T      []T[C]
}

// RefusalError is returned by Apply when no transition accepts the event.
type RefusalError struct {
	Reasons []Reason
}

func (e *RefusalError) Error() string {
	parts := make([]string, len(e.Reasons))
	for i, r := range e.Reasons {
		parts[i] = r.Error()
	}
	return strings.Join(parts, "; ")
}

// Code is the first reason code, or "" when there is no reason.
func (e *RefusalError) Code() string {
	if len(e.Reasons) == 0 {
		return ""
	}
	return e.Reasons[0].Code
}

func reasonFrom(err error) Reason {
	var r Reason
	if errors.As(err, &r) {
		return r
	}
	var rp *Reason
	if errors.As(err, &rp) && rp != nil {
		return *rp
	}
	return Reason{Code: "guard_refused", Message: err.Error()}
}

func internalName(i int, event string) string {
	return fmt.Sprintf("%s#%d", event, i)
}

func hasState(states []string, state string) bool {
	return slices.Contains(states, state)
}

func (d Def[C]) newFSM(start string) *fsm.FSM {
	events := make([]fsm.EventDesc, 0, len(d.T))
	for i, t := range d.T {
		events = append(events, fsm.EventDesc{
			Name: internalName(i, t.Event),
			Src:  append([]string(nil), t.From...),
			Dst:  t.To,
		})
	}
	return fsm.NewFSM(start, events, nil)
}

// matching returns the transitions for (state, event) in declaration order.
func (d Def[C]) matching(state, event string) []int {
	var out []int
	for i, t := range d.T {
		if t.Event == event && hasState(t.From, state) {
			out = append(out, i)
		}
	}
	return out
}

// Check reports why the event is refused in this state. An empty slice means
// the event is allowed. Guards run here; looplab's Can skips them.
func (d Def[C]) Check(state string, c C, e Event) []Reason {
	if !hasState(d.States, state) {
		return []Reason{{Code: "unknown_state", Message: fmt.Sprintf("state %q is not in %s", state, d.ID)}}
	}
	idx := d.matching(state, e.Name)
	if len(idx) == 0 {
		return []Reason{{Code: "event_not_allowed", Message: fmt.Sprintf("event %q is not allowed in state %q", e.Name, state)}}
	}
	var reasons []Reason
	for _, i := range idx {
		guard := d.T[i].Guard
		if guard == nil {
			return nil
		}
		if err := guard(c, e); err != nil {
			reasons = append(reasons, reasonFrom(err))
			continue
		}
		return nil
	}
	return reasons
}

// Apply runs the first transition whose guard passes. A refused event returns
// a *RefusalError, never a silent no-op. Apply is pure: it runs no IO and
// leaves the input context unchanged.
func (d Def[C]) Apply(state string, c C, e Event) (string, C, []Effect, error) {
	if !hasState(d.States, state) {
		return state, c, nil, &RefusalError{Reasons: []Reason{
			{Code: "unknown_state", Message: fmt.Sprintf("state %q is not in %s", state, d.ID)},
		}}
	}
	idx := d.matching(state, e.Name)
	if len(idx) == 0 {
		return state, c, nil, &RefusalError{Reasons: []Reason{
			{Code: "event_not_allowed", Message: fmt.Sprintf("event %q is not allowed in state %q", e.Name, state)},
		}}
	}
	var reasons []Reason
	chosen := -1
	for _, i := range idx {
		guard := d.T[i].Guard
		if guard == nil {
			chosen = i
			break
		}
		if err := guard(c, e); err != nil {
			reasons = append(reasons, reasonFrom(err))
			continue
		}
		chosen = i
		break
	}
	if chosen < 0 {
		return state, c, nil, &RefusalError{Reasons: reasons}
	}
	t := d.T[chosen]
	f := d.newFSM(state)
	err := f.Event(context.Background(), internalName(chosen, t.Event))
	var noTransition fsm.NoTransitionError
	if err != nil && !errors.As(err, &noTransition) {
		return state, c, nil, &RefusalError{Reasons: []Reason{
			{Code: "transition_failed", Message: err.Error()},
		}}
	}
	next := f.Current()
	if t.Update == nil {
		return next, c, nil, nil
	}
	nextCtx, effects := t.Update(c, e)
	return next, nextCtx, effects, nil
}

// Mermaid returns a stateDiagram-v2 of the definition, starting at Initial.
func (d Def[C]) Mermaid() string {
	out, err := fsm.VisualizeForMermaidWithGraphType(d.newFSM(d.Initial), fsm.StateDiagram)
	if err != nil {
		return ""
	}
	pairs := make([][2]string, 0, len(d.T))
	for i, t := range d.T {
		pairs = append(pairs, [2]string{internalName(i, t.Event), t.Event})
	}
	// Longest internal name first so "ready#1" cannot eat "reconcile_ready#17".
	sort.Slice(pairs, func(i, j int) bool { return len(pairs[i][0]) > len(pairs[j][0]) })
	for _, p := range pairs {
		out = strings.ReplaceAll(out, p[0], p[1])
	}
	return out
}

// Validate reports unknown states, unreachable states, and duplicates.
func (d Def[C]) Validate() error {
	if strings.TrimSpace(d.ID) == "" {
		return errors.New("machine: empty ID")
	}
	if len(d.States) == 0 {
		return fmt.Errorf("machine %s: no states", d.ID)
	}
	seen := map[string]bool{}
	for _, s := range d.States {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("machine %s: empty state name", d.ID)
		}
		if seen[s] {
			return fmt.Errorf("machine %s: duplicate state %q", d.ID, s)
		}
		seen[s] = true
	}
	if !seen[d.Initial] {
		return fmt.Errorf("machine %s: initial state %q is not in States", d.ID, d.Initial)
	}
	legacy := map[string]bool{}
	for _, s := range d.Legacy {
		if !seen[s] {
			return fmt.Errorf("machine %s: legacy state %q is not in States", d.ID, s)
		}
		if legacy[s] {
			return fmt.Errorf("machine %s: duplicate legacy state %q", d.ID, s)
		}
		if s == d.Initial {
			return fmt.Errorf("machine %s: legacy state %q cannot be Initial", d.ID, s)
		}
		legacy[s] = true
	}
	type key struct{ event, from, to string }
	seenT := map[key]bool{}
	for i, t := range d.T {
		if strings.TrimSpace(t.Event) == "" {
			return fmt.Errorf("machine %s: transition %d has empty event", d.ID, i)
		}
		if !seen[t.To] {
			return fmt.Errorf("machine %s: transition %d targets unknown state %q", d.ID, i, t.To)
		}
		if legacy[t.To] {
			return fmt.Errorf("machine %s: transition %d targets legacy state %q", d.ID, i, t.To)
		}
		if len(t.From) == 0 {
			return fmt.Errorf("machine %s: transition %d has no source state", d.ID, i)
		}
		for _, from := range t.From {
			if !seen[from] {
				return fmt.Errorf("machine %s: transition %d starts at unknown state %q", d.ID, i, from)
			}
			k := key{t.Event, from, t.To}
			if seenT[k] {
				return fmt.Errorf("machine %s: duplicate transition %s: %s -> %s", d.ID, t.Event, from, t.To)
			}
			seenT[k] = true
		}
	}
	reachable := map[string]bool{d.Initial: true}
	changed := true
	for changed {
		changed = false
		for _, t := range d.T {
			ok := false
			for _, from := range t.From {
				if reachable[from] {
					ok = true
					break
				}
			}
			if ok && !reachable[t.To] {
				reachable[t.To] = true
				changed = true
			}
		}
	}
	for _, s := range d.States {
		if !reachable[s] && !legacy[s] {
			return fmt.Errorf("machine %s: unreachable state %q", d.ID, s)
		}
	}
	return nil
}
