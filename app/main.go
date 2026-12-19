//go:build !wasm

// Command app is an NSGo app written in TSX: App.tsx is its entry.
// nsgo dev and nsgo build compile it ahead; go run and go test compile it
// as it starts.
package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"

	"app/role"

	_ "app/access"
	_ "app/auth"
	_ "app/cashsessions"
	_ "app/catalog"
	_ "app/chrome"
	_ "app/customers"
	_ "app/dashboard"
	_ "app/data"
	_ "app/expenses"
	_ "app/inventory"
	_ "app/kit"
	_ "app/kitchen"
	_ "app/loyalty"
	_ "app/orders"
	_ "app/payments"
	_ "app/pos"
	_ "app/refunds"
	_ "app/settings"
	_ "app/split"
	_ "app/staff"
	_ "app/stations"
	_ "app/store"
	_ "app/tables"
	"app/updates"
	_ "app/whatsapp"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	tsxui "github.com/nsgo-dev/nsgo-tsx/pkg/ui"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/updater"
)

//go:embed *.tsx screens ui nsgo.yaml
var src embed.FS

// Root is the POS hub app: what App.tsx mounts.
var Root = compiler.App(src, "App.tsx")

// DeviceRoot is the role and PIN entry on first start and for other roles.
var DeviceRoot = compiler.App(src, "Device.tsx")

// KdsRoot is the web kitchen entry, served by the hub at /kds.
var KdsRoot = compiler.App(src, "Kds.tsx")

// The Lucide icons the sidebar navigation names.
func init() {
	tsxui.Icons(map[string]func() *core.SVG{
		"user-cog":      lucide.UserCog,
		"users":         lucide.Users,
		"chart-column":  lucide.ChartColumn,
		"log-out":       lucide.LogOut,
		"package":       lucide.Package,
		"receipt-text":  lucide.ReceiptText,
		"settings":      lucide.Settings,
		"shopping-cart": lucide.ShoppingCart,
		"warehouse":     lucide.Warehouse,
		"banknote":      lucide.Banknote,
		"wallet":        lucide.Wallet,
		"layout-grid":   lucide.LayoutGrid,
	})
}

func main() {
	if r := os.Getenv("FLO_ROLE"); r != "" {
		if err := role.SelectRole(role.Role(r)); err != nil {
			fmt.Fprintln(os.Stderr, "role:", err)
			os.Exit(1)
		}
	}
	if os.Getenv("FLO_HEADLESS") != "" {
		if err := runHeadless(); err != nil {
			fmt.Fprintln(os.Stderr, "headless:", err)
			os.Exit(1)
		}
		return
	}
	if role.CurrentRole() == role.Pos {
		if err := startHub(); err != nil {
			fmt.Fprintln(os.Stderr, "hub:", err)
		}
	}
	root := Root
	if role.CurrentRole() != role.Pos {
		root = DeviceRoot
	}
	cfg := updates.UpdaterConfig()
	if err := applyTestUpdateConfig(&cfg); err != nil {
		fmt.Fprintln(os.Stderr, "updater:", err)
	}
	if err := updater.Configure(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "updater:", err)
	}
	theme, err := nsgoThemeForGOOS(runtime.GOOS)
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme:", err)
		os.Exit(1)
	}
	nsgo.Run(withTheme(root, theme),
		nsgo.WindowSize(1280, 800),
		nsgo.WindowMaximized(),
		nsgo.WindowMaterial(windowMaterial()),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 960, MinHeight: 640}),
	)
}

// windowMaterial picks the system material behind the splash-free frame:
// macOS sidebar vibrancy, Windows 11 Mica, and NSGo's translucent material
// on Linux (none where the compositor cannot show it).
func windowMaterial() core.WindowMaterial {
	switch runtime.GOOS {
	case "darwin":
		return desktop.WindowMaterialSidebar
	case "windows":
		return desktop.WindowMaterialMica
	case "linux":
		return desktop.WindowMaterialSidebar
	default:
		return desktop.WindowMaterialNone
	}
}
