package main

// Gate for slice D1 (docs/spec/ux-polish.md): reads the machine-readable
// block "## D1 committed values" in docs/ux/os-tokens.md (each value cites a
// D0 row) and checks the tokens in app/ui/look.ts against it. A number more
// than 1 px off or a colour more than 2 deltaE off fails the gate.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const lookTS = "ui/look.ts"
const osTokensDoc = "../docs/ux/os-tokens.md"

// d1Block reads the json fence after the D1 heading.
func d1Block(t *testing.T) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(osTokensDoc)
	if err != nil {
		t.Fatalf("read %s: %v", osTokensDoc, err)
	}
	doc := string(data)
	idx := strings.Index(doc, "## D1 committed values")
	if idx < 0 {
		t.Fatalf("%s has no '## D1 committed values' section", osTokensDoc)
	}
	rest := doc[idx:]
	start := strings.Index(rest, "```json")
	if start < 0 {
		t.Fatalf("no ```json block under '## D1 committed values' in %s", osTokensDoc)
	}
	rest = rest[start+len("```json"):]
	end := strings.Index(rest, "```")
	if end < 0 {
		t.Fatalf("unclosed json block in %s", osTokensDoc)
	}
	var block map[string]map[string]any
	if err := json.Unmarshal([]byte(rest[:end]), &block); err != nil {
		t.Fatalf("parse D1 json block: %v", err)
	}
	return block
}

// lookObjects returns the parsed mac, win and linux token objects from
// app/ui/look.ts.
func lookObjects(t *testing.T) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(lookTS)
	if err != nil {
		t.Fatalf("read %s: %v", lookTS, err)
	}
	src := string(data)
	out := map[string]map[string]any{}
	for _, tc := range []struct{ os, name string }{{"macos", "mac"}, {"windows", "win"}, {"linux", "linux"}} {
		marker := "const " + tc.name + ": LookTokens = {"
		i := strings.Index(src, marker)
		if i < 0 {
			t.Fatalf("%s: missing %q", lookTS, marker)
		}
		body, err := lookObjectBody(src[i+len(marker)-1:])
		if err != nil {
			t.Fatalf("%s %s: %v", lookTS, tc.name, err)
		}
		obj, err := lookParseObject(body)
		if err != nil {
			t.Fatalf("%s %s: %v", lookTS, tc.name, err)
		}
		out[tc.os] = obj
	}
	return out
}

// lookObjectBody returns the balanced {...} starting at s[0].
func lookObjectBody(s string) (string, error) {
	depth, inStr, esc := 0, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[:i+1], nil
			}
		}
	}
	return "", fmt.Errorf("unclosed object")
}

// lookStripComments removes // and /* */ comments outside strings.
func lookStripComments(s string) string {
	var b strings.Builder
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b.WriteByte(c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// lookParseObject parses an object literal body (including its braces) into
// nested maps, strings and float64 numbers. String concatenations keep their
// string literals joined by a space; identifiers such as press carry no
// measured value.
func lookParseObject(body string) (map[string]any, error) {
	s := lookStripComments(body)
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "{") {
		return nil, fmt.Errorf("object does not start with {")
	}
	out, next, err := lookParseMap(s)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(next) != "" && strings.TrimSpace(next) != ";" {
		return nil, fmt.Errorf("trailing text after object: %q", strings.TrimSpace(next))
	}
	return out, nil
}

func lookParseMap(s string) (map[string]any, string, error) {
	s = strings.TrimLeft(s, " \t\r\n")
	if !strings.HasPrefix(s, "{") {
		return nil, s, fmt.Errorf("want {, got %q", lookHead(s, 20))
	}
	s = s[1:]
	out := map[string]any{}
	for {
		s = strings.TrimLeft(s, " \t\r\n,")
		if strings.HasPrefix(s, "}") {
			return out, s[1:], nil
		}
		if s == "" {
			return nil, s, fmt.Errorf("unclosed map")
		}
		// Key: identifier or quoted.
		var key string
		if s[0] == '"' {
			k, rest, err := lookReadString(s)
			if err != nil {
				return nil, s, err
			}
			key, s = k, strings.TrimLeft(rest, " \t\r\n")
		} else {
			i := 0
			for i < len(s) && (isLookIdent(s[i])) {
				i++
			}
			key, s = s[:i], strings.TrimLeft(s[i:], " \t\r\n")
		}
		if !strings.HasPrefix(s, ":") {
			return nil, s, fmt.Errorf("key %q: want :, got %q", key, lookHead(s, 20))
		}
		s = strings.TrimLeft(s[1:], " \t\r\n")
		var val any
		var err error
		switch {
		case strings.HasPrefix(s, "{"):
			var m map[string]any
			m, s, err = lookParseMap(s)
			val = m
		case strings.HasPrefix(s, "\""):
			val, s, err = lookParseStringExpr(s)
		default:
			i := 0
			for i < len(s) && s[i] != ',' && s[i] != '}' && s[i] != '\n' {
				i++
			}
			raw := strings.TrimSpace(s[:i])
			s = s[i:]
			// Expressions such as arrow funcs or arrays are not tokens we measure.
			if n, e := strconv.ParseFloat(strings.TrimSuffix(raw, "f"), 64); e == nil {
				val = n
			} else {
				val = raw
			}
		}
		if err != nil {
			return nil, s, fmt.Errorf("key %q: %v", key, err)
		}
		out[key] = val
	}
}

func isLookIdent(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func lookHead(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// lookReadString reads one "..." literal at s[0] and returns its value.
func lookReadString(s string) (string, string, error) {
	if !strings.HasPrefix(s, "\"") {
		return "", s, fmt.Errorf("want string, got %q", lookHead(s, 20))
	}
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			i++
			b.WriteByte(s[i])
			continue
		}
		if c == '"' {
			return b.String(), s[i+1:], nil
		}
		b.WriteByte(c)
	}
	return "", s, fmt.Errorf("unclosed string")
}

// lookParseStringExpr reads a string concatenation up to the next comma or
// closing brace at top level, keeping the string literals joined by a space.
func lookParseStringExpr(s string) (string, string, error) {
	var parts []string
	i := 0
	for i < len(s) {
		c := s[i]
		if c == '"' {
			v, rest, err := lookReadString(s[i:])
			if err != nil {
				return "", s, err
			}
			parts = append(parts, v)
			i = len(s) - len(rest)
			continue
		}
		if c == ',' || c == '}' {
			break
		}
		i++
	}
	return strings.Join(parts, " "), s[i:], nil
}

// lookGet walks a dot path in a parsed token object.
func lookGet(obj map[string]any, path string) (any, bool) {
	var cur any = obj
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[part]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

type lookRGBA struct{ r, g, b, a float64 }

var (
	lookNamedColor = regexp.MustCompile(`^(?:bg|text|border)-(white|black)(?:/(\d+(?:\.\d+)?|\[[0-9.]+\]))?$`)
	lookHexColor   = regexp.MustCompile(`^(?:bg|text|border)-\[#([0-9a-fA-F]{6})([0-9a-fA-F]{2})?\](?:/(\d+(?:\.\d+)?|\[[0-9.]+\]))?$`)
)

func lookAlpha(mod string) float64 {
	if mod == "" {
		return 1
	}
	if inner, ok := strings.CutPrefix(mod, "["); ok {
		inner = strings.TrimSuffix(inner, "]")
		if f, err := strconv.ParseFloat(inner, 64); err == nil {
			return f
		}
		return 1
	}
	f, err := strconv.ParseFloat(mod, 64)
	if err != nil {
		return 1
	}
	return f / 100
}

// lookColorOf returns the resting colour of prefix in classes for scheme.
// State variants other than dark are skipped.
func lookColorOf(classes, scheme, prefix string) (lookRGBA, bool) {
	var light, dark *lookRGBA
	for _, raw := range strings.Fields(classes) {
		parts := strings.Split(raw, ":")
		util := parts[len(parts)-1]
		if !strings.HasPrefix(util, prefix+"-") {
			continue
		}
		isDark, skip := false, false
		for _, v := range parts[:len(parts)-1] {
			if v == "dark" {
				isDark = true
			} else {
				skip = true
			}
		}
		if skip {
			continue
		}
		var c *lookRGBA
		if m := lookNamedColor.FindStringSubmatch(util); m != nil {
			v := 0.0
			if m[1] == "white" {
				v = 255
			}
			c = &lookRGBA{v, v, v, lookAlpha(m[2])}
		} else if m := lookHexColor.FindStringSubmatch(util); m != nil {
			n, _ := strconv.ParseInt(m[1], 16, 64)
			a := lookAlpha(m[3])
			if m[2] != "" {
				ha, _ := strconv.ParseInt(m[2], 16, 64)
				a = float64(ha) / 255
			}
			c = &lookRGBA{float64((n >> 16) & 255), float64((n >> 8) & 255), float64(n & 255), a}
		}
		if c == nil {
			continue
		}
		if isDark {
			dark = c
		} else {
			light = c
		}
	}
	if scheme == "dark" {
		if dark != nil {
			return *dark, true
		}
	}
	if light != nil {
		return *light, true
	}
	return lookRGBA{}, false
}

func lookParseExpectedColor(s string) (lookRGBA, error) {
	m := regexp.MustCompile(`^#([0-9a-fA-F]{6})(?:/(\d+(?:\.\d+)?|\[[0-9.]+\]))?$`).FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return lookRGBA{}, fmt.Errorf("bad colour %q", s)
	}
	n, _ := strconv.ParseInt(m[1], 16, 64)
	return lookRGBA{float64((n >> 16) & 255), float64((n >> 8) & 255), float64(n & 255), lookAlpha(m[2])}, nil
}

func lookLab(c lookRGBA) [3]float64 {
	lin := func(v float64) float64 {
		x := v / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.r), lin(c.g), lin(c.b)
	x := (0.4124564*r + 0.3575761*g + 0.1804375*b) / 0.95047
	y := 0.2126729*r + 0.7151522*g + 0.0721750*b
	z := (0.0193339*r + 0.1191920*g + 0.9503041*b) / 1.08883
	f := func(v float64) float64 {
		if v > 216.0/24389.0 {
			return math.Cbrt(v)
		}
		return (24389.0/27.0*v + 16) / 116
	}
	fx, fy, fz := f(x), f(y), f(z)
	return [3]float64{116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)}
}

func lookDeltaE(a, b lookRGBA) float64 {
	la, lb := lookLab(a), lookLab(b)
	return math.Sqrt((la[0]-lb[0])*(la[0]-lb[0]) + (la[1]-lb[1])*(la[1]-lb[1]) + (la[2]-lb[2])*(la[2]-lb[2]))
}

var (
	lookRoundedRe = regexp.MustCompile(`^rounded-(?:\[([0-9.]+)px\]|(.+))$`)
	lookTextRe    = regexp.MustCompile(`^text-\[([0-9.]+)(px|pt)\]$`)
	lookTextScale = map[string]float64{"xs": 12, "sm": 14, "base": 16, "lg": 18, "xl": 20, "2xl": 24, "3xl": 30, "4xl": 36}
	lookRoundMap  = map[string]float64{"": 4, "none": 0, "sm": 4, "md": 6, "lg": 8, "xl": 12, "2xl": 16, "3xl": 24, "full": 9999}
	lookMinHMap   = map[string]float64{"": 0, "px": 1, "0": 0, "1": 4, "2": 8, "3": 12, "4": 16, "5": 20, "6": 24, "7": 28, "8": 32, "9": 36, "10": 40, "11": 44, "12": 48, "16": 64}
	lookSpaceMap  = map[string]float64{"0": 0, "0.5": 2, "1": 4, "1.5": 6, "2": 8, "2.5": 10, "3": 12, "4": 16, "5": 20, "6": 24, "8": 32}
)

func lookPxPart(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "px]") {
		inner := s[1 : len(s)-1]
		inner = strings.TrimSuffix(inner, "px")
		f, err := strconv.ParseFloat(inner, 64)
		return f, err == nil
	}
	return 0, false
}

// lookMetricOf extracts suffix metrics from a token class string:
// radius, size, leading, weight, px, py, minHeight.
func lookMetricOf(classes, metric string) (string, bool) {
	fields := strings.Fields(classes)
	for _, raw := range fields {
		if strings.Contains(raw, ":") {
			continue // states only
		}
		switch metric {
		case "radius":
			if strings.HasPrefix(raw, "rounded") && !strings.HasPrefix(raw, "rounded-t-") && !strings.HasPrefix(raw, "rounded-b-") && !strings.HasPrefix(raw, "rounded-l-") && !strings.HasPrefix(raw, "rounded-r-") && !strings.HasPrefix(raw, "rounded-tl-") && !strings.HasPrefix(raw, "rounded-tr-") && !strings.HasPrefix(raw, "rounded-bl-") && !strings.HasPrefix(raw, "rounded-br-") {
				if raw == "rounded" {
					return "4px", true
				}
				if m := lookRoundedRe.FindStringSubmatch(raw); m != nil {
					if m[1] != "" {
						return m[1] + "px", true
					}
					if v, ok := lookRoundMap[m[2]]; ok {
						return strconv.FormatFloat(v, 'f', -1, 64) + "px", true
					}
				}
			}
		case "size":
			if strings.HasPrefix(raw, "text-") {
				if m := lookTextRe.FindStringSubmatch(raw); m != nil {
					return m[1] + m[2], true
				}
				if v, ok := lookTextScale[strings.TrimPrefix(raw, "text-")]; ok {
					return strconv.FormatFloat(v, 'f', -1, 64) + "px", true
				}
			}
		case "leading":
			if strings.HasPrefix(raw, "leading-") {
				v := strings.TrimPrefix(raw, "leading-")
				if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
					return v[1 : len(v)-1], true
				}
				if v == "none" {
					return "100%", true
				}
				if v == "tight" {
					return "125%", true
				}
				if v == "snug" {
					return "137.5%", true
				}
				if v == "normal" {
					return "150%", true
				}
				if v == "relaxed" {
					return "162.5%", true
				}
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					return fmt.Sprintf("%gpx", f*4), true
				}
			}
		case "weight":
			weights := map[string]float64{"thin": 100, "extralight": 200, "light": 300, "normal": 400, "medium": 500, "semibold": 600, "bold": 700, "extrabold": 800, "black": 900}
			if w, ok := strings.CutPrefix(raw, "font-"); ok {
				if v, ok := weights[w]; ok {
					return fmt.Sprintf("%g", v), true
				}
				if strings.HasPrefix(w, "[") && strings.HasSuffix(w, "]") {
					return strings.TrimSuffix(strings.TrimPrefix(w, "["), "]"), true
				}
			}
		case "px", "py", "minHeight":
			prefix := map[string]string{"px": "px-", "py": "py-", "minHeight": "min-h-"}[metric]
			if v, ok := strings.CutPrefix(raw, prefix); ok {
				if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
					return v[1 : len(v)-1], true
				}
				if metric == "minHeight" {
					if px, ok := lookMinHMap[v]; ok {
						return strconv.FormatFloat(px, 'f', -1, 64) + "px", true
					}
				} else if px, ok := lookSpaceMap[v]; ok {
					return strconv.FormatFloat(px, 'f', -1, 64) + "px", true
				}
			}
		}
	}
	if metric == "weight" {
		// Tailwind's default font weight is 400.
		return "400", true
	}
	return "", false
}

func lookPxValue(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if v, ok := strings.CutSuffix(s, "px"); ok {
		return strconv.ParseFloat(v, 64)
	}
	if v, ok := strings.CutSuffix(s, "pt"); ok {
		f, err := strconv.ParseFloat(v, 64)
		return f * 96 / 72, err
	}
	return 0, fmt.Errorf("not a length: %q", s)
}

func TestLookTokensMatchD1CommittedValues(t *testing.T) {
	block := d1Block(t)
	objects := lookObjects(t)
	var failures []string
	for _, osName := range []string{"macos", "windows", "linux"} {
		expected, ok := block[osName]
		if !ok {
			failures = append(failures, osName+": missing from D1 block")
			continue
		}
		obj := objects[osName]
		for key, rawWant := range expected {
			want := fmt.Sprint(rawWant)
			// Colour keys: <token>.<bg|text|border>.<light|dark>
			parts := strings.Split(key, ".")
			suffix := parts[len(parts)-1]
			if len(parts) >= 3 && (suffix == "light" || suffix == "dark") {
				aspect := parts[len(parts)-2]
				if aspect == "bg" || aspect == "text" || aspect == "border" {
					tokenPath := strings.Join(parts[:len(parts)-2], ".")
					v, ok := lookGet(obj, tokenPath)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: look.ts has no token %s", osName, key, tokenPath))
						continue
					}
					classes, ok := v.(string)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: token %s is not a class string", osName, key, tokenPath))
						continue
					}
					got, ok := lookColorOf(classes, suffix, aspect)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: no %s colour for %s in %q", osName, key, aspect, suffix, classes))
						continue
					}
					wantC, err := lookParseExpectedColor(want)
					if err != nil {
						failures = append(failures, fmt.Sprintf("%s %s: %v", osName, key, err))
						continue
					}
					de := lookDeltaE(got, wantC)
					if de > 2 || math.Abs(got.a-wantC.a) > 0.02 {
						failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s (deltaE %.1f)", osName, key, lookFormatColor(got), want, de))
					}
					continue
				}
			}
			// Metric keys: <token>.<radius|size|leading|weight|px|py|minHeight>
			if len(parts) >= 2 {
				metric := suffix
				if metric == "radius" || metric == "size" || metric == "leading" || metric == "weight" || metric == "px" || metric == "py" || metric == "minHeight" {
					tokenPath := strings.Join(parts[:len(parts)-1], ".")
					v, ok := lookGet(obj, tokenPath)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: look.ts has no token %s", osName, key, tokenPath))
						continue
					}
					classes, ok := v.(string)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: token %s is not a class string", osName, key, tokenPath))
						continue
					}
					got, ok := lookMetricOf(classes, metric)
					if !ok {
						failures = append(failures, fmt.Sprintf("%s %s: token %s has no %s value in %q", osName, key, tokenPath, metric, classes))
						continue
					}
					if metric == "leading" && strings.HasSuffix(want, "%") {
						if got != want {
							failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s", osName, key, got, want))
						}
						continue
					}
					if metric == "weight" {
						g, err1 := strconv.ParseFloat(got, 64)
						w, err2 := strconv.ParseFloat(want, 64)
						if err1 != nil || err2 != nil || g != w {
							failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s", osName, key, got, want))
						}
						continue
					}
					gv, err1 := lookPxValue(got)
					wv, err2 := lookPxValue(want)
					if err1 != nil || err2 != nil || math.Abs(gv-wv) > 1 {
						failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s", osName, key, got, want))
					}
					continue
				}
			}
			// Raw token value: number or colour string.
			v, ok := lookGet(obj, key)
			if !ok {
				failures = append(failures, fmt.Sprintf("%s %s: look.ts has no token %s", osName, key, key))
				continue
			}
			switch got := v.(type) {
			case float64:
				wv, err := strconv.ParseFloat(strings.TrimSuffix(want, "px"), 64)
				if err != nil || math.Abs(got-wv) > 1 {
					failures = append(failures, fmt.Sprintf("%s %s: got %g, want %s", osName, key, got, want))
				}
			case string:
				gotC, err1 := lookParseExpectedColor(got)
				wantC, err2 := lookParseExpectedColor(want)
				if err1 != nil || err2 != nil {
					if got != want {
						failures = append(failures, fmt.Sprintf("%s %s: got %q, want %q", osName, key, got, want))
					}
					continue
				}
				de := lookDeltaE(gotC, wantC)
				if de > 2 || math.Abs(gotC.a-wantC.a) > 0.02 {
					failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s (deltaE %.1f)", osName, key, got, want, de))
				}
			default:
				failures = append(failures, fmt.Sprintf("%s %s: unsupported token type %T", osName, key, v))
			}
		}
	}
	if len(failures) > 0 {
		t.Fatalf("%d D1 token mismatches:\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

func lookFormatColor(c lookRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x/%.3g", int(c.r+0.5), int(c.g+0.5), int(c.b+0.5), c.a)
}

// d5HoverBlock reads the json fence under "## D5 hover values" in os-tokens.md.
func d5HoverBlock(t *testing.T) map[string]map[string]string {
	t.Helper()
	data, err := os.ReadFile(osTokensDoc)
	if err != nil {
		t.Fatalf("read %s: %v", osTokensDoc, err)
	}
	doc := string(data)
	idx := strings.Index(doc, "## D5 hover values")
	if idx < 0 {
		t.Fatalf("%s has no '## D5 hover values' section", osTokensDoc)
	}
	rest := doc[idx:]
	start := strings.Index(rest, "```json")
	if start < 0 {
		t.Fatalf("no ```json block under '## D5 hover values' in %s", osTokensDoc)
	}
	rest = rest[start+len("```json"):]
	end := strings.Index(rest, "```")
	if end < 0 {
		t.Fatalf("unclosed json block in %s", osTokensDoc)
	}
	var block map[string]map[string]string
	if err := json.Unmarshal([]byte(rest[:end]), &block); err != nil {
		t.Fatalf("parse D5 hover json block: %v", err)
	}
	return block
}

// lookHoverClasses keeps the hover variants of classes and drops the hover
// variant name, so lookColorOf reads them as resting colours.
func lookHoverClasses(classes string) string {
	var out []string
	for _, raw := range strings.Fields(classes) {
		parts := strings.Split(raw, ":")
		if len(parts) < 2 {
			continue
		}
		hover, keep := false, []string{}
		for _, v := range parts[:len(parts)-1] {
			if v == "hover" {
				hover = true
			} else {
				keep = append(keep, v)
			}
		}
		if hover {
			out = append(out, strings.Join(append(keep, parts[len(parts)-1]), ":"))
		}
	}
	return strings.Join(out, " ")
}

// TestLookHoverTokensMatchD5Values checks the hover fills of the kit tokens
// against the D5 hover table (docs/ux/os-tokens.md). macOS has no hover.
func TestLookHoverTokensMatchD5Values(t *testing.T) {
	block := d5HoverBlock(t)
	objects := lookObjects(t)
	var failures []string
	for _, osName := range []string{"macos", "windows", "linux"} {
		obj := objects[osName]
		expected, ok := block[osName]
		if !ok {
			failures = append(failures, osName+": missing from D5 hover block")
			continue
		}
		for key, want := range expected {
			i := strings.LastIndex(key, ".hover.")
			if i < 0 {
				failures = append(failures, fmt.Sprintf("%s %s: key must end .hover.light or .hover.dark", osName, key))
				continue
			}
			tokenPath, scheme := key[:i], strings.TrimPrefix(key[i:], ".hover.")
			v, ok := lookGet(obj, tokenPath)
			if !ok {
				failures = append(failures, fmt.Sprintf("%s %s: look.ts has no token %s", osName, key, tokenPath))
				continue
			}
			classes, ok := v.(string)
			if !ok {
				failures = append(failures, fmt.Sprintf("%s %s: token %s is not a class string", osName, key, tokenPath))
				continue
			}
			got, ok := lookColorOf(lookHoverClasses(classes), scheme, "bg")
			if !ok {
				failures = append(failures, fmt.Sprintf("%s %s: no hover bg colour for %s in %q", osName, key, scheme, classes))
				continue
			}
			wantC, err := lookParseExpectedColor(want)
			if err != nil {
				failures = append(failures, fmt.Sprintf("%s %s: %v", osName, key, err))
				continue
			}
			if de := lookDeltaE(got, wantC); de > 2 || math.Abs(got.a-wantC.a) > 0.02 {
				failures = append(failures, fmt.Sprintf("%s %s: got %s, want %s (deltaE %.1f)", osName, key, lookFormatColor(got), want, de))
			}
		}
		if osName != "macos" {
			continue
		}
		for _, token := range []string{"button.primary", "button.secondary", "button.destructive", "button.plain", "chip.on", "chip.off", "row", "sidebarRow"} {
			v, ok := lookGet(obj, token)
			classes, _ := v.(string)
			if !ok || lookHoverClasses(classes) != "" {
				failures = append(failures, fmt.Sprintf("macos %s: hover class present or token missing; macOS keeps rest", token))
			}
		}
	}
	if len(failures) > 0 {
		t.Fatalf("%d D5 hover token mismatches:\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

// App.tsx reads the sidebar width from look.ts (D5 step 5): the width signal
// starts at look.sidebarWidth and the shell takes it as its default width.
// Title bar height is not wired: nsgo v0.7.0 ui.SidebarShell has no header
// height prop (ShellHeaderHeight = max(ui.HeaderHeight 48, window controls)).
func TestAppSidebarWidthReadsLook(t *testing.T) {
	data, err := os.ReadFile("App.tsx")
	if err != nil {
		t.Fatalf("read App.tsx: %v", err)
	}
	src := string(data)
	for _, want := range []string{"signal(look.sidebarWidth)", "defaultWidth={look.sidebarWidth}"} {
		if !strings.Contains(src, want) {
			t.Errorf("App.tsx: want %q", want)
		}
	}
	for _, old := range []string{"signal(240)", "defaultWidth={240}"} {
		if strings.Contains(src, old) {
			t.Errorf("App.tsx still hard-codes %q", old)
		}
	}
}

// D6 item 6: the app header is upstream <TitleBar> (nsgo/base, nsgo-tsx
// pkg/tsx/desktop.go titleBarFace), which clears the window controls from its
// place in the window; a hand-made copy read its frame in its parent and padded
// for the traffic lights the sidebar already holds. And
// look.ts has no unused titleBarHeight tokens (nsgo ShellHeaderHeight owns
// the shell header height).
func TestAppHeaderReadsTitleBarAndDropsHeight(t *testing.T) {
	app, err := os.ReadFile("App.tsx")
	if err != nil {
		t.Fatalf("read App.tsx: %v", err)
	}
	if !strings.Contains(string(app), "<TitleBar") || strings.Contains(string(app), "titleBar()") {
		t.Errorf("App.tsx must use upstream <TitleBar> from nsgo/base, not pad from titleBar() itself")
	}
	look, err := os.ReadFile("ui/look.ts")
	if err != nil {
		t.Fatalf("read ui/look.ts: %v", err)
	}
	if strings.Contains(string(look), "titleBarHeight") {
		t.Errorf("ui/look.ts still has an unused titleBarHeight token")
	}
}
