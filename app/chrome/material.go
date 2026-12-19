// Package chrome exposes the window's material state to TSX. NSGo keeps the
// window material in Go only: desktop.ShowsMaterial(cx) (nsgo desktop/desktop.go)
// is whether a material shows behind the window content, which nsgo ui's shell
// also reads (ui/shell.go Chrome returns 0 while it is true). The shell chrome
// in App.tsx clears its fill and CSS blur where it is true.
package chrome

import (
	"app/internal/fn"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func init() {
	fn.RegisterLocal("app/chrome", map[string]any{
		"showsMaterial": func(cx *core.Scope) bool { return desktop.ShowsMaterial(cx) },
	})
}
