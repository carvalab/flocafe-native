package main

import (
	"os"
	"regexp"
	"testing"
)

// galleryBranchExceptions are zz-gallery.tsx branches that are not gallery screens.
var galleryBranchExceptions = map[string]string{
	"ProbeOverflow": "content-past-window probe fixture (app/content_past_window_test.go)",
}

// TestGalleryScreenListMatchesBranches fails when galleryScreenList and the
// Screen branches in zz-gallery.tsx differ.
func TestGalleryScreenListMatchesBranches(t *testing.T) {
	src, err := os.ReadFile("zz-gallery.tsx")
	if err != nil {
		t.Fatalf("read zz-gallery.tsx: %v", err)
	}
	branches := map[string]bool{}
	for _, m := range regexp.MustCompile(`name === "([A-Za-z0-9_]+)"`).FindAllStringSubmatch(string(src), -1) {
		branches[m[1]] = true
	}
	listed, ranks := map[string]bool{}, map[int]string{}
	for _, s := range galleryScreenList {
		if listed[s.Name] {
			t.Errorf("galleryScreenList names %q twice", s.Name)
		}
		listed[s.Name] = true
		if s.Top > 0 {
			if ranks[s.Top] != "" {
				t.Errorf("galleryScreenList gives Top %d to more than one screen", s.Top)
			}
			ranks[s.Top] = s.Name
		}
		if !branches[s.Name] {
			t.Errorf("galleryScreenList screen %q has no branch in zz-gallery.tsx", s.Name)
		}
	}
	for name := range branches {
		if _, ok := galleryBranchExceptions[name]; !ok && !listed[name] {
			t.Errorf("zz-gallery.tsx branch %q is not in galleryScreenList", name)
		}
	}
	for rank := 1; rank <= len(ranks); rank++ {
		if ranks[rank] == "" {
			t.Errorf("galleryScreenList Top ranks must run 1..%d without a gap", len(ranks))
		}
	}
}
