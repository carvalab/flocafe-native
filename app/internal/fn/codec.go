package fn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

// Data crosses the wire as JSON with the same lower-camel field names that
// TSX uses for registered Go functions (nsgo-tsx pkg/tsx/goface.go).

var errorType = reflect.TypeFor[error]()

func lowerCamel(s string) string {
	r := []rune(s)
	i := 0
	for i < len(r) && unicode.IsUpper(r[i]) {
		i++
	}
	switch {
	case i == 0:
		return s
	case i == 1 || i == len(r):
		i = min(i, len(r))
	default:
		i--
	}
	for j := range i {
		r[j] = unicode.ToLower(r[j])
	}
	return string(r)
}

// EncodeValue converts a Go value to JSON-compatible generic data with
// lower-camel struct keys.
func EncodeValue(v any) any {
	if v == nil {
		return nil
	}
	return encodeValue(reflect.ValueOf(v))
}

func encodeValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		return encodeValue(v.Elem())
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		return encodeValue(v.Elem())
	}
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Slice, reflect.Array:
		out := make([]any, v.Len())
		for i := range out {
			out[i] = encodeValue(v.Index(i))
		}
		return out
	case reflect.Map:
		out := map[string]any{}
		iter := v.MapRange()
		for iter.Next() {
			out[fmt.Sprint(iter.Key().Interface())] = encodeValue(iter.Value())
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() || f.Anonymous {
				continue
			}
			out[lowerCamel(f.Name)] = encodeValue(v.Field(i))
		}
		return out
	default:
		return v.Interface()
	}
}

// EncodeJSON marshals v with lower-camel struct keys.
func EncodeJSON(v any) ([]byte, error) {
	return json.Marshal(EncodeValue(v))
}

// DecodeJSON unmarshals JSON data into a value of type t, with lower-camel
// struct field names. Unknown keys are ignored.
func DecodeJSON(data []byte, t reflect.Type) (reflect.Value, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return reflect.Value{}, fmt.Errorf("bad arguments: %w", err)
	}
	return DecodeRaw(raw, t)
}

// DecodeRaw converts generic JSON data into a value of type t.
func DecodeRaw(raw any, t reflect.Type) (reflect.Value, error) {
	return decodeValue(raw, t)
}

func decodeValue(raw any, t reflect.Type) (reflect.Value, error) {
	out := reflect.New(t).Elem()
	if raw == nil {
		return out, nil
	}
	if t.Kind() == reflect.Pointer {
		p := reflect.New(t.Elem())
		v, err := decodeValue(raw, t.Elem())
		if err != nil {
			return out, err
		}
		p.Elem().Set(v)
		out.Set(p)
		return out, nil
	}
	if t.Kind() == reflect.Interface {
		if rv := reflect.ValueOf(raw); rv.Type().AssignableTo(t) {
			out.Set(rv)
		}
		return out, nil
	}
	switch t.Kind() {
	case reflect.Bool:
		b, ok := raw.(bool)
		if !ok {
			return out, typeErr(t, raw)
		}
		out.SetBool(b)
	case reflect.String:
		s, ok := raw.(string)
		if !ok {
			return out, typeErr(t, raw)
		}
		out.SetString(s)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := rawInt(raw)
		if err != nil {
			return out, typeErr(t, raw)
		}
		if out.OverflowInt(n) {
			return out, fmt.Errorf("number %d out of range for %s", n, t)
		}
		out.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := rawInt(raw)
		if err != nil || n < 0 {
			return out, typeErr(t, raw)
		}
		if out.OverflowUint(uint64(n)) {
			return out, fmt.Errorf("number %d out of range for %s", n, t)
		}
		out.SetUint(uint64(n))
	case reflect.Float32, reflect.Float64:
		f, ok := rawFloat(raw)
		if !ok {
			return out, typeErr(t, raw)
		}
		out.SetFloat(f)
	case reflect.Slice:
		items, ok := raw.([]any)
		if !ok {
			return out, typeErr(t, raw)
		}
		s := reflect.MakeSlice(t, len(items), len(items))
		for i, it := range items {
			v, err := decodeValue(it, t.Elem())
			if err != nil {
				return out, fmt.Errorf("index %d: %w", i, err)
			}
			s.Index(i).Set(v)
		}
		out.Set(s)
	case reflect.Array:
		items, ok := raw.([]any)
		if !ok || len(items) != t.Len() {
			return out, typeErr(t, raw)
		}
		for i, it := range items {
			v, err := decodeValue(it, t.Elem())
			if err != nil {
				return out, err
			}
			out.Index(i).Set(v)
		}
	case reflect.Map:
		m, ok := raw.(map[string]any)
		if !ok || t.Key().Kind() != reflect.String {
			return out, typeErr(t, raw)
		}
		outMap := reflect.MakeMapWithSize(t, len(m))
		for k, it := range m {
			v, err := decodeValue(it, t.Elem())
			if err != nil {
				return out, fmt.Errorf("key %q: %w", k, err)
			}
			outMap.SetMapIndex(reflect.ValueOf(k).Convert(t.Key()), v)
		}
		out.Set(outMap)
	case reflect.Struct:
		m, ok := raw.(map[string]any)
		if !ok {
			return out, typeErr(t, raw)
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() || f.Anonymous {
				continue
			}
			key := lowerCamel(f.Name)
			x, present := m[key]
			if !present {
				if x, present = m[f.Name]; !present {
					continue
				}
			}
			v, err := decodeValue(x, f.Type)
			if err != nil {
				return out, fmt.Errorf("%s: %w", key, err)
			}
			out.Field(i).Set(v)
		}
	default:
		return out, fmt.Errorf("unsupported type %s", t)
	}
	return out, nil
}

func typeErr(t reflect.Type, raw any) error {
	return fmt.Errorf("expected %s, got %T", t, raw)
}

func rawInt(raw any) (int64, error) {
	switch n := raw.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, nil
		}
		f, err := n.Float64()
		if err != nil || f != math.Trunc(f) {
			return 0, fmt.Errorf("not an integer")
		}
		return int64(f), nil
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case float64:
		if n != math.Trunc(n) {
			return 0, fmt.Errorf("not an integer")
		}
		return int64(n), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(n), 10, 64)
	default:
		return 0, fmt.Errorf("not a number")
	}
}

func rawFloat(raw any) (float64, bool) {
	switch n := raw.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case int64:
		return float64(n), true
	case int:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}
