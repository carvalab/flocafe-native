package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// A component body runs once, so `const x = props.y` freezes the first value:
// the kit NavRow kept its first highlight this way. Read props where they are
// used, or wrap them: `const x = () => props.y`.
var frozenProp = regexp.MustCompile(`(?m)^  (?:const|let)\s+\w+\s*=\s*props\.`) // top level of a component body only

func TestComponentsReadPropsLive(t *testing.T) {
	var files []string
	for _, g := range []string{"ui/*.tsx", "screens/*.tsx"} {
		m, err := filepath.Glob(g)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) < 20 {
		t.Fatalf("found only %d tsx files: wrong directory?", len(files))
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, loc := range frozenProp.FindAllIndex(src, -1) {
			t.Errorf("%s: %q copies a prop once; read it live (`() => props.x`)", f, src[loc[0]:loc[1]])
		}
	}
}

func TestFrozenPropPattern(t *testing.T) {
	for src, want := range map[string]bool{
		"  const on = props.selected === true;":     true,
		"  let v = props.variant || \"a\";":         true,
		"  const on = () => props.selected;":        false,
		"    const options = props.supplies().map(": false, // inside a helper: runs per call
	} {
		if got := frozenProp.MatchString(src); got != want {
			t.Errorf("%q: got %v, want %v", src, got, want)
		}
	}
}
