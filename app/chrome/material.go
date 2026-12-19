// Package chrome exposes the window's material state to TSX. NSGo keeps the
// window material in Go only: desktop.ShowsMaterial(cx) (nsgo desktop/desktop.go)
// is whether a material shows behind the window content, which nsgo ui's shell
// also reads (ui/shell.go Chrome returns 0 while it is true). The shell chrome
// in App.tsx clears its fill and CSS blur where it is true.
package chrome

import (
	"fmt"

	"app/internal/fn"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func init() {
	fn.RegisterLocal("app/chrome", map[string]any{
		"showsMaterial": func(cx *core.Scope) bool { return desktop.ShowsMaterial(cx) },
		"systemAccent":  SystemAccent,
	})
}

// SystemAccent is the accent the OS reports as #rrggbb, or "" where it reports
// none (core Env.AccentColor is 0). TSX token("accent") cannot tell the two
// apart: without a system accent it is nsgo's default blue (core/theme.go).
func SystemAccent(cx *core.Scope) string {
	c := cx.Env().AccentColor()
	if c == 0 {
		return ""
	}
	return fmt.Sprintf("#%06x", uint32(c)>>8)
}
