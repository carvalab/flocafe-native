//go:build wasm

// The web kitchen build: the hub serves it at /kds. It has no DB code, because
// the browser never opens flo.db; it calls the hub over fetch and EventSource.
package main

import (
	"embed"

	_ "app/chrome" // ui/accent.ts and ui/Button.tsx read systemAccent()

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
)

//go:embed Kds.tsx screens/KitchenCore.tsx ui/ErrorBanner.tsx nsgo.yaml
var kdsSrc embed.FS

// KdsRoot is the web kitchen page.
var KdsRoot = compiler.App(kdsSrc, "Kds.tsx")

func main() {
	nsgo.Run(withSystemControls(KdsRoot))
}
