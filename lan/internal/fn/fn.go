// Package fn is the one function table behind both transports: HTTP JSON for
// remote clients and TSX's RegisterFunctions for the native UI (H3).
package fn

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type Func func(ctx context.Context, args json.RawMessage) (any, error)

// Registry maps names to functions. A TSX bridge can register the same Go
// function value through tsx.RegisterFunctions (it accepts func(context.Context, T) (R, error))
// after wrapping it with Bind, so no second route layer exists.
type Registry struct {
	mu   sync.RWMutex
	fns  map[string]Func
	auth func(*http.Request) bool
}

func New(auth func(*http.Request) bool) *Registry {
	return &Registry{fns: map[string]Func{}, auth: auth}
}

func (r *Registry) Register(name string, f Func) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.fns[name]; dup {
		panic("fn: duplicate function " + name)
	}
	r.fns[name] = f
}

// Bind adapts a typed Go function to the JSON table. The same argument and
// result conversion matches what TSX's RegisterFunctions does with
// reflection (pkg/tsx/goface.go, classes.go in nsgo-tsx).
func Bind[In, Out any](r *Registry, name string, f func(context.Context, In) (Out, error)) {
	r.Register(name, func(ctx context.Context, raw json.RawMessage) (any, error) {
		var in In
		if len(bytes.TrimSpace(raw)) > 0 {
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&in); err != nil {
				return nil, fmt.Errorf("bad arguments: %w", err)
			}
		}
		return f(ctx, in)
	})
}

// Call runs one function locally, as the TSX bridge does.
func (r *Registry) Call(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
	r.mu.RLock()
	f, ok := r.fns[name]
	r.mu.RUnlock()
	if !ok {
		return nil, errNotFound(name)
	}
	out, err := f(ctx, args)
	if err != nil {
		return nil, err
	}
	return json.Marshal(out)
}

type errNotFound string

func (e errNotFound) Error() string { return "unknown function: " + string(e) }

// ServeHTTP serves POST /api/fn/<name>. Authentication is checked before the
// body is read; failures return a generic error, never internals.
func (r *Registry) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if r.auth != nil && !r.auth(req) {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	name := strings.TrimPrefix(req.URL.Path, "/api/fn/")
	if name == "" || strings.Contains(name, "/") {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, 64<<10))
	if err != nil {
		http.Error(w, `{"error":"bad body"}`, http.StatusBadRequest)
		return
	}
	out, err := r.Call(req.Context(), name, body)
	if err != nil {
		status := http.StatusBadRequest
		var nf errNotFound
		if errors.As(err, &nf) {
			status = http.StatusNotFound
		}
		// The function validates its input; report only the safe message.
		msg, _ := json.Marshal(map[string]string{"error": err.Error()})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(msg)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(out)
}
