// Package fn is the one function table for the app: every package registers
// its TSX functions here. On the POS hub the wrapper calls the local function
// and the hub server exposes the recorded function over HTTPS. In the Waiter
// and Kitchen roles the wrapper has the same Go signature and calls the hub.
package fn

import (
	"context"
	"errors"
	"reflect"
	"sync"

	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
)

// Func is one registered TSX function.
type Func struct {
	Pkg        string
	Name       string
	Value      reflect.Value // the local Go function
	TakesActor bool          // the first argument is the actorID
}

// actorFunc marks a function whose first argument is the actorID.
type actorFunc struct{ f any }

// Actor marks a registered function whose first argument is the actorID. The
// hub fills that argument from the PIN session, never from the request. A
// function without this mark gets every argument from the request as sent.
func Actor(f any) any { return actorFunc{f} }

// Transport carries remote calls when this device is not the hub.
type Transport interface {
	// Remote reports whether calls go to the hub now.
	Remote() bool
	// Call sends one function call to the hub. args are typed Go values.
	Call(ctx context.Context, pkg, name string, args []any) (any, error)
}

var (
	mu        sync.RWMutex
	funcs     = map[string]Func{}
	transport Transport
)

// Register records funcs for HTTP and registers TSX wrappers with the same Go
// signatures. It replaces tsx.RegisterFunctions for every domain package.
func Register(pkg string, m map[string]any) {
	wrapped := map[string]any{}
	for name, raw := range m {
		f, takesActor := raw, false
		if a, ok := raw.(actorFunc); ok {
			f, takesActor = a.f, true
		}
		fv := reflect.ValueOf(f)
		if !fv.IsValid() || fv.Kind() != reflect.Func {
			panic("fn: " + pkg + "." + name + " is not a func")
		}
		key := pkg + "." + name
		if takesActor {
			ft := fv.Type()
			if ft.NumIn() == 0 || ft.In(0).Kind() != reflect.String || ft.In(0) != reflect.TypeFor[string]() {
				panic("fn: " + key + ": an actor function takes actorID string first")
			}
		}
		mu.Lock()
		if _, dup := funcs[key]; dup {
			mu.Unlock()
			panic("fn: duplicate function " + key)
		}
		funcs[key] = Func{Pkg: pkg, Name: name, Value: fv, TakesActor: takesActor}
		mu.Unlock()
		wrapped[name] = makeWrapper(pkg, name, fv).Interface()
	}
	tsx.RegisterFunctions(pkg, wrapped)
}

// RegisterLocal registers TSX functions that always run on this device. They
// are not recorded for HTTP (the role and device functions).
func RegisterLocal(pkg string, m map[string]any) {
	tsx.RegisterFunctions(pkg, m)
}

// SetTransport sets the remote transport used by every wrapper.
func SetTransport(t Transport) {
	mu.Lock()
	defer mu.Unlock()
	transport = t
}

func getTransport() Transport {
	mu.RLock()
	defer mu.RUnlock()
	return transport
}

// Lookup returns a recorded function by package and name.
func Lookup(pkg, name string) (Func, bool) {
	mu.RLock()
	defer mu.RUnlock()
	f, ok := funcs[pkg+"."+name]
	return f, ok
}

// Call runs one recorded function through the same wrapper the TSX bridge
// uses. It is used by headless modes and tests.
func Call(ctx context.Context, pkg, name string, args ...any) (any, error) {
	f, ok := Lookup(pkg, name)
	if !ok {
		return nil, errors.New("unknown function: " + pkg + "." + name)
	}
	ft := f.Value.Type()
	if ft.NumIn() != len(args) {
		return nil, errors.New("wrong argument count for " + pkg + "." + name)
	}
	if tr := getTransport(); tr != nil && tr.Remote() {
		return tr.Call(ctx, pkg, name, args)
	}
	in := make([]reflect.Value, ft.NumIn())
	for i := range in {
		v, err := decodeValue(args[i], ft.In(i))
		if err != nil {
			return nil, err
		}
		in[i] = v
	}
	return resultOf(ft, f.Value.Call(in))
}

// resultOf returns the first non-error result, or an error from the last
// return value when it is one.
func resultOf(ft reflect.Type, out []reflect.Value) (any, error) {
	if ft.NumOut() == 0 {
		return nil, nil
	}
	if last := ft.Out(ft.NumOut() - 1); last == errorType {
		if err, _ := out[ft.NumOut()-1].Interface().(error); err != nil {
			return nil, err
		}
		if ft.NumOut() == 1 {
			return nil, nil
		}
		return out[0].Interface(), nil
	}
	if ft.NumOut() != 1 {
		return nil, errors.New("remote functions must return one value and an optional error")
	}
	return out[0].Interface(), nil
}

func makeWrapper(pkg, name string, fv reflect.Value) reflect.Value {
	ft := fv.Type()
	return reflect.MakeFunc(ft, func(in []reflect.Value) []reflect.Value {
		outs := make([]reflect.Value, ft.NumOut())
		errIdx := -1
		if ft.NumOut() > 0 && ft.Out(ft.NumOut()-1) == errorType {
			errIdx = ft.NumOut() - 1
		}
		fail := func(err error) []reflect.Value {
			if errIdx >= 0 {
				outs[errIdx] = reflect.ValueOf(&err).Elem()
				return outs
			}
			panic(err)
		}
		tr := getTransport()
		if tr == nil || !tr.Remote() {
			return fv.Call(in)
		}
		args := make([]any, len(in))
		for i, v := range in {
			args[i] = encodeValue(v)
		}
		res, err := tr.Call(context.Background(), pkg, name, args)
		if err != nil {
			return fail(err)
		}
		if errIdx > 0 {
			v, derr := decodeValue(res, ft.Out(0))
			if derr != nil {
				return fail(derr)
			}
			outs[0] = v
		} else if errIdx < 0 && ft.NumOut() == 1 {
			v, derr := decodeValue(res, ft.Out(0))
			if derr != nil {
				return fail(derr)
			}
			outs[0] = v
		}
		if errIdx >= 0 {
			outs[errIdx] = reflect.Zero(errorType)
		}
		return outs
	})
}
