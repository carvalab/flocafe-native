# NSGo and NSGo TSX capabilities for a desktop point-of-sale app

Evidence only from source, read-only, pinned commits:

| Repo | Path | Commit |
|---|---|---|
| nsgo | `nsgo` | `49c80423e` (v0.6.1-nightly.20261216-33) |
| nsgo-tsx | `nsgo-tsx` | `e93ac99` (v0.1.0-2) |

Status words: **native** (API in the repo), **plugin** (needs an NSGo TSX
package or another repo's plugin), **workaround** (Go code or extra Go module
the app writes itself), **missing** (no API and no documented path).

Scope decision (owner, 2025-12-16): the UI stack is NSGo TSX. So every section
states what a **TSX app** can reach: its TSX side, its own Go side (registered
Go components, functions and classes, trusted native code), and NSGo's
modules. "Go side" means the app's own Go code in `main.go` and `native.go`.

**Not checked in this task:** no test of `nsgo` or `nsgo-tsx` was run. Two
small probes were run (section 1). "Not run" marks what was only read.

## 1. How nsgo-tsx runs TSX

| Question | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| JS engine | native | moejs `v0.1.1`, pure Go, no cgo, no Node; on the web target the page's own engine in a hidden iframe | `nsgo-tsx/go.mod` (`github.com/MoeForge/moejs v0.1.1`); `docs/architecture/engines.md` "The engines"; `internal/js/moejs_values.go`; CI runs the runtime on moejs and Chromium (`-target web`) | yes | yes | yes |
| TS support | native | esbuild strips types, lowers to ES2020, bundles to one script; JSX lowered by `pkg/bundler/jsx.go`; type checking by `tsgo` (TypeScript 7 in Go) on `nsgo check` | `pkg/bundler/bundler.go` package comment; `docs/architecture/compiling.md`; `pkg/bundler/jsx_test.go` | yes | yes | yes |
| Language limits | native | moejs has no `using`, decorators, `Temporal`, `ShadowRealm`, `Intl.Collator`; dates in `Intl` are English on moejs, `Intl.NumberFormat`/`PluralRules`/`Collator` come from Go via CLDR | `moejs@v0.1.1/TODO.md` "Not supported yet"; `docs/architecture/engines.md` ("What moejs lacks") | yes | yes | yes |
| npm packages | workaround | No npm, no `node_modules`. A bare import must be a module the runtime serves; other imports are relative paths, directories or JSON. Vendor one file in the app directory and import it by relative path | `docs/architecture/compiling.md` ("Compiling": "A bare import is a module the runtime serves"); `pkg/bundler/bundler.go` | yes | yes | yes |
| `decimal.js` unchanged | workaround | Runs unchanged on moejs. Probe: moejs `v0.1.1` with `decimal.js` 10.6.0 gave `0.1+0.2=0.3`, `19.99*3=59.97`, `1.005.toFixed(2)=1.01`, `1/3=0.333333`, `sqrt(2)=1.4142135624`, `12345678901234567890.123*100` exact. Probe: `bundler.Compile` (esbuild) bundled `decimal.js` imported by relative path into a TSX bundle (356,734 bytes). Not run in a live TSX app | probes from this task, moejs `engine` + `pkg/bundler` (source now at `/tmp/decprobe`, `/tmp/decproxy`); `pkg/bundler/bundler.go` | yes | yes | yes |
| TSX calls Go | native | Register before `nsgo.Run`: `tsx.Register` (Go components), `tsx.RegisterFunctions`, `tsx.RegisterClass[T]`, `tsx.RegisterStatics`. A leading `context.Context` makes the call async and returns a Promise; a leading `*core.Scope` passes the bundle scope. Types go to `.nsgo/types` | `docs/public/en/go-interop.md`; `pkg/tsx/goface.go`, `pkg/tsx/classes.go`; `examples/tasks/native.go`; `template/mixed/native.go.tmpl`; tests `pkg/tsx/classes_test.go`, `pkg/tsx/bindings_test.go` | yes | yes | yes |
| Go calls TSX | native | `tsx.View`, `tsx.Load`, `tsx.Plugin.Call` run TSX packages; `tsx.Sandboxed` applies limits | `pkg/tsx/view_test.go` `TestViewRunsAVerifiedPackage`, `TestViewRendersNamedExportsWithIndependentState`; `docs/architecture/sandbox.md` | yes | yes | yes |
| Cost of interop | native | Reflection over Go methods stops linker stripping: about +20 MB on a stripped desktop build (+0.5 MB from moejs itself) | `docs/architecture/runtime.md` ("Generated types and binary size"); `docs/public/en/go-interop.md` | yes | yes | yes |

## 2. UI

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| Lists with many rows | native | `core.List` builds only rows near the screen, recycles cells, `NumColumns` makes a grid, `OnLoadMore`, `StickyHeaderIndices`; TSX `<List>` with `each`/`keyExtractor` | `docs/public/en/lists.md`; `core/list.go`; `pkg/tsx/baselist.go`; tests `pkg/tsx/list_rows_test.go` `TestListKeyExtractorSplicesAMillionRowsByPosition`; `core/list_test.go` `TestKeyedListKeepsTheVisibleRowsInPlace` | yes | yes | yes |
| Data grid | native | `base/datatable`: a million rows, sticky header, fixed columns, sorting, selection, resizable and movable columns; TSX `<DataTable data columns>` | `base/datatable/datatable.go`; test `base/datatable/datatable_test.go` `TestDataTableLargeTableScrollsOneToOneAndRebases`; TSX test `pkg/tsx/base_test.go` `TestDataTableAndPlot` | yes | yes | yes |
| Panels and dock | native | `base.DockArea` in TSX with panels; `ResizablePanel` | `pkg/tsx/base_test.go` `TestDockAreaTakesLayoutsAndRenderFunctions`, `TestResizablePanelsAndPopovers` | yes | yes | yes |
| Text input | native | `base.Input` / `ui.Input`; TSX `<Input value onChange>`; `KeyboardType` includes `number-pad`, `decimal-pad`, `numeric` | `pkg/types/base.d.ts`; `pkg/types/types.d.ts:688`; `pkg/tsx/base_test.go` `TestBaseControls`; `core/input.go` | yes | yes | yes |
| Numeric keypad | workaround | No on-screen keypad widget found for desktop. `NumberInput` (steppers, min/max/step, formats decimals) is native; `KeyboardType` is only a touch keyboard hint (`base/numberinput.go` uses `core.KeyboardDecimal` on phones). A POS keypad must be built from a View grid of buttons. Searched: `ui/`, `base/`, `pkg/tsx/`, `pkg/types/*.d.ts` for `numpad`/`keypad`/`NumberInput` | `base/numberinput.go`; `ui/numberinput.go`; `pkg/tsx/controls.go:97`; `pkg/tsx/bindings_test.go:56` | yes | yes | yes |
| Modals | native | `base.Dialog`, `AlertDialog`, `ToastManager`, popovers, context menus; TSX `<Dialog>`, `AlertDialog.show`, `ToastManager` | `pkg/types/base.d.ts`; `pkg/tsx/base_test.go` `TestAlertDialogAndToasts`; `core/overlay.go`; `platform-capabilities.yaml` `KindModal` | yes | yes | yes |
| Theming | native | `core.Theme` light/dark palettes, `ParseTheme` reads YAML or shadcn/ui JSON, `cx.SetTheme`, subtree appearance, system accent; Tailwind classes in TSX, theme file named in the TSX plugin's `theme` setting | `docs/architecture/themes.md`; `core/theme.go`; `core/theme_test.go`; `docs/architecture/compiling.md` | yes (appearance per window) | yes (appearance per window) | yes |
| i18n | native | `nsgo/i18n`: `t`, `setLocale`, `language`, `availableLocales`, `addTranslations`; text in `locales/*.yml`; CLDR parent fallback then English; Go `i18n` package for plurals and dates | `pkg/tsx/translations.go`, `pkg/compiler/locales.go`; tests `pkg/tsx/i18n_test.go` `TestTheAppTextIsItsLocalesFiles`, `pkg/tsx/translations_test.go` `TestTranslationsFollowTheLanguage`; `i18n/format.go`, `i18n/date_test.go` | yes | yes | yes |
| Accessibility | native | Labels, roles, hints, values, checked/selected/expanded/busy/invalid, `LabelFor`, `AccessibilityActions`, `ActiveDescendant`; TSX `accessibilityLabel`, `testID`, ARIA-style state props. Automated contract tests pass on all targets; **manual screen-reader check is `pending`** on macOS (VoiceOver), Windows (Narrator/NVDA), Linux (Orca) | `docs/public/en/accessibility.md`; `accessibility-capabilities.yaml` (`real_screen_reader` status `pending` for macos/windows/linux); `core/accessibility_test.go` `TestAccessibilityPropsFollowTheirSignals`; `pkg/tsx/labels_test.go` `TestVisibleLabelsInTSX` | yes (manual check open) | yes (manual check open) | yes (manual check open) |
| Rich text, diff, terminal | native | Optional sessions: `<TextView>`, `<Editor>`, `<DiffView>`, `<RichEditor>`, `<Terminal>`; each needs its Go side-effect import | `docs/public/en/components.md`; `pkg/tsx/base_test.go` `TestTextViewRendersMarkdown`, `TestRichEditorEditsMarkdown` | yes | yes | yes |
| Test harness | native | `nsgotest` presses, types and reads the screen headless; `nsgo test` runs `*.test.tsx` | `docs/public/en/testing.md`; `pkg/tsxtest/tsxtest.go`; `examples/tasks/app.test.tsx` | yes | yes | yes |

## 3. Storage

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| SQLite | workaround | No NSGo SQLite API. The app's Go side adds `github.com/ncruces/go-sqlite3` with `gormlite` (pure Go, no cgo). NSGo rejects cgo on these targets, so `mattn/go-sqlite3` fails at run time. `nsgo build` and `nsgo check` reject cgo in app packages | `docs/public/en/files.md` "Local SQLite with GORM"; `docs/public/en/native-libraries.md`; `cmd/nsgo/cgo.go` (`checksCgo`, `mattnSQLite`); `template/server-todolist/server/local/local.go.tmpl` (gormlite, `memdb` vfs); `internal/testhost/testdata/sqlite/db.go` | yes | yes | yes |
| TSX reaches SQLite | workaround | Register Go functions on `native.go` that query and return values; TSX awaits them (a leading `context.Context` gives a Promise) | `docs/public/en/go-interop.md`; `template/server-todolist/native.go.tmpl` | yes | yes | yes |
| Key-value storage | native | `cx.Storage()` strings by key, tracked reads, 5 MiB default quota; TSX `Storage.getItem/setItem/removeItem/keys/clear` (Promise); sandbox gets its own partition or `DisableStorage` | `core/storage.go`; `docs/public/en/files.md` "Storage"; tests `core/storage_test.go` `TestStorageQuota`, `pkg/tsx/elements_test.go` (Storage), `pkg/tsx/sandbox_test.go` | yes | yes | yes |
| App directories | native | `cx.DataDir()`, `CacheDir()`, `LogsDir()`, `ConfigDir()` | `core/userdirs.go`; `core/userdirs_test.go`; `docs/public/en/files.md` | yes | yes | yes |
| File access from Go | native | Go `os` package on any path; Go side is trusted native code | `nsgo-tsx/ARCHITECTURE.md` boundaries ("Go code, an app's and its components', is trusted native code; only TSX is signed, sandboxed") | yes | yes | yes |
| File access from TSX | workaround | No `fs` module in TSX. `fetch` reads `http`, `https`, `data:` and `file:` URLs; a sandbox refuses `file:` | `pkg/tsx/web.go:738` ("http(s), data: and file:"), `pkg/tsx/web.go:698` (sandbox `file:` refused); `docs/architecture/runtime.md` "Web APIs" | yes | yes | yes |
| File dialogs | workaround | Go: `cx.PickFiles`, `cx.PickDirectories`, `cx.SaveFile`, `cx.ChooseSaveDestination` (macOS, Windows, Linux answer a path). TSX `Picker` has only `pickImages` and `takePhoto`. `ui/filepicker` is a Go view (`nsgo-module.yaml` `file-picker`) and is not registered for TSX. Call the Go pickers from a registered Go function | `docs/public/en/files.md` "Photos and files"; `pkg/types/index.d.ts:360-367`; `nsgo-module.yaml`; searched `pkg/tsx/*.go`, `pkg/types/*.d.ts` for `filepicker`/`PickFiles`: none | yes | yes | yes |
| Bundled assets | native | `resources/` ships in the package; `cx.ReadAsset("asset:...")`; bundler inlines imported images and fonts | `docs/public/en/files.md`; `docs/architecture/compiling.md` | yes | yes | yes |

## 4. Network

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| HTTP client (TSX) | native | `fetch` over Go's `net/http` (http, https, data:, file:), plus `URL`, `Blob`, `FormData`, `AbortController`, streams, `TextEncoder` | `docs/architecture/runtime.md` "Web APIs"; `pkg/tsx/web.go`; test `pkg/tsx/fetch_access_test.go` | yes | yes | yes |
| HTTP client (Go) | native | `net/http` works on every target; `core.NewResource` for reactive loads, `core.Suspense` | `docs/public/en/networking.md`; `core/resource.go`, `core/resource_test.go` | yes | yes | yes |
| HTTP server inside the app | workaround | No NSGo API. Go standard library `net.Listen` + `http.Server` is available to the app's Go side. NSGo itself runs its dev server that way. The TSX to-do template runs gin over an in-process transport, not a socket. No release example in the repo listens on a port | `cmd/nsgo/dev.go:661` (`net.ListenTCP`), `:701` (`http.Server`); `template/server-todolist/server/local/local.go.tmpl` (`httptest` transport); searched `examples/`, `template/`: no listening release app | yes | yes | yes |
| WebSocket | workaround | No WebSocket API in TSX modules or NSGo core (module list in `runtime.md` has none). Browser `WebSocket` exists only on the web page; sandbox web blocks it. Go side can speak it with `net/http` or a pure-Go module the app adds (not verified in the repo) | searched `pkg/tsx/*.go`, `pkg/types/*.d.ts`, `core/*.go`: no WebSocket server or client; `pkg/websrc/isolated.js:49`; `pkg/tsx/isolated_web_test.go:80` | yes (Go side) | yes (Go side) | yes (Go side) |
| mDNS / DNS-SD | native (Go only) | `cx.AdvertiseService` and `cx.BrowseServices` (service type, name, port, TXT); `cx.Env().CanDiscoverServices()`. macOS Bonjour, Windows `DnsService*`, Linux Avahi over GDBus | `core/discovery.go`; `docs/public/en/networking.md`; `core/env.go:840`; `internal/platform/windows/discovery.go`; `internal/platform/linux/discovery.go`; `platform-capabilities.yaml` (lines 862, 866 notes); test `core/discovery_test.go` `TestDiscoveryLifetime` | yes (DNS-SD) | yes (Avahi daemon) | yes (Bonjour) |
| mDNS from TSX | workaround | Not exposed in TSX modules (searched `pkg/tsx/*.go`, `pkg/types/*.d.ts` for `Advertise`/`BrowseServices`/`discover`: none). Register a Go function with a leading `*core.Scope` and call `cx.AdvertiseService`/`cx.BrowseServices` there; push results to TSX through a registered function or callback | `docs/public/en/go-interop.md`; `core/discovery.go` | yes | yes | yes |
| Network state | native | `cx.Env().Network()` (online, expensive) and `cx.OnNetworkChange` | `docs/public/en/networking.md` | yes | yes | yes |
| Platform notes | native | Apple needs `NSBonjourServices` and `NSLocalNetworkUsageDescription` in `apple.info` | `docs/public/en/networking.md` | n/a | n/a | config needed |
| Background downloads | native | `cx.Download` keeps downloading on iOS, macOS and Android | `docs/public/en/networking.md` | no evidence | no evidence | yes |

## 5. Printing (ESC/POS, USB, serial, spooler, PDF)

**No printing API exists in either repo.** Searched `nsgo` and
`nsgo-tsx` for `escpos`, `esc/pos`, `thermal`, `receipt`, `printer`,
`spooler`, `cups`, `pdf` in `*.go` and `*.md`: no hits in `core/`, `base/`,
`ui/`, `desktop/`, `pkg/tsx/`. Only unrelated hits (a Lucide `PawPrint` icon,
the `internal/brotli` PDF MIME type). All rows below are workarounds on the
app's Go side; none was run.

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| ESC/POS to network printer (raw TCP 9100) | workaround | Go standard library `net.Dial("tcp", host:9100)` and write the ESC/POS bytes, inside a registered Go function. A sandboxed TSX package cannot open sockets, so printing belongs to the host's Go side | no printing API found (search above); Go side is trusted native code (`ARCHITECTURE.md` boundaries); `core/access.go` (network capability is for http(s) URLs) | yes (Go net) | yes (Go net) | yes (Go net) |
| USB printer | workaround / unverified | No API. Paths: load a native library with purego and ship it with `nsgo-natives.yaml`, or load a desktop native extension (`nativeext`), or a pure-Go USB module (not verified). Needs a per-OS driver, so Windows is the uncertain one | `docs/public/en/native-libraries.md`; `docs/public/en/native-extensions.md`; `docs/architecture/pure-go-ffi.md` | unverified | unverified | unverified |
| Serial (RS-232) printer | workaround / unverified | No API. Same options as USB. Path names differ (`COM1`, `/dev/ttyS0`, `/dev/cu.*`) | same as USB; searched `core/`, `desktop/`: no serial port API | unverified | unverified | unverified |
| OS print spooler | workaround | No API. Run the OS print command from Go (`os/exec`): `lp`/`lpr` on macOS and Linux, PowerShell `Out-Printer` on Windows (not tested). No repo evidence for `os/exec` being restricted in a release app | searched `core/`, `desktop/`, `base/`: no print API; `desktop/` has no spooler calls | unverified | unverified | unverified |
| PDF | missing | No PDF writer. Options: a Go PDF module the app adds (not verified), or render HTML in `WebView` (no print method on `WebView` either) | searched both repos for `pdf`: only MIME types; `core/webview.go` has `Load`, `Reload`, `Evaluate`, no print | unverified | unverified | unverified |

## 6. Desktop

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| Windowing | native | `core.Window`, `WindowOptions`, panels, title bars, transparent windows, placement, frame save/restore; TSX `Window` and `currentWindow()` act on the app's window, `<TitleBar>` draws the bar | `core/window.go`; `docs/public/en/windows.md`; `pkg/types/desktop.d.ts:55-57`; tests `pkg/tsx/desktop_test.go` `TestCurrentWindowIsTheAppsWindow`, `TestTitleBarKeepsClearOfTheWindowControls`; `core/window_test.go` | yes | yes (Wayland limits placement, `desktop.CanPlaceWindows`) | yes |
| Multiple windows (customer display, kitchen screen) | native (Go opens them) | `cx.OpenWindow(opts, content)` and `cx.OpenPanel`; `Window.ShowAt`/`MoveTo` place a window on a display, `displays()` lists screens. TSX has no `openWindow`: a registered Go component or function opens the second window and mounts TSX content in it (same runtime) | `core/window.go:190`, `:240`, `:499`; `pkg/tsx/window_test.go` (`windowHost` opens a window showing TSX content); `docs/public/en/windows.md`; `pkg/tsx/desktop_test.go` `TestTitleBarInASecondWindowFollowsThatWindow` | yes | yes (Wayland cannot place) | yes |
| Tray | native | `desktop.NewTray`; TSX `Tray.set({icon, tooltip, menu, onClick})`, `Tray.set(null)` removes; Linux needs a StatusNotifier host (GNOME needs the AppIndicator extension) | `docs/public/en/components.md` "Run from the menu bar"; `pkg/tsx/desktop.go`; tests `pkg/tsx/desktop_test.go` `TestTraySetAddsAnIconAndUpdatesIt`, `TestTrayIconViewUpdatesLive`; `examples/tray` | yes | yes (host needed) | yes |
| Auto-update (binary) | native | `updater` package and TSX `nsgo/updater` (`checkForUpdate`, `checkInBackground`, `checkDaily`, `status`, `capability`, `setAutomaticChecks/Downloads`, `setChannel`). Signed Ed25519 release manifest, SHA-256 check, install policy per copy: dpkg/pacman/AppImage on Linux, setup or portable exe on Windows, disk image on direct macOS; store builds use the store. Needs the `direct` channel and a release key | `docs/architecture/updates.md`; `docs/public/en/building/publishing.md`; `pkg/tsx/updater.go`; tests `core/updater_test.go` `TestUpdaterStateReportsAreTrackedAcrossScopes`, `pkg/tsx/updater_test.go` | yes | yes | direct builds yes, App Store via store |
| Auto-update (TSX only) | native | `pkg/ota`: signed `.nsgopkg` package plus signed manifest; download, verify, atomic stage, trial on next start, health confirm, rollback to previous or built-in bundle. Needs no native rebuild | `docs/public/en/ota.md`; `pkg/ota/ota_test.go` `TestDownloadVerifyTrialPromoteAndAntiDowngrade`, `TestCrashRollbackAndBadPackageSkip`, `TestAppWithConfigCheckOnStartAndManualHealthConfirm` | yes | yes | yes |
| Packaging per OS | native | macOS `.app` + `.dmg`; Windows native setup + uninstaller + optional portable `.exe`; Linux `.deb`, pacman package, `.AppImage`; store: `.pkg`, `.msix`, `.aab` | `docs/public/en/building/index.md`; `docs/public/en/building/installers.md`; `docs/architecture/tool.md:229-241` | yes | yes | yes |
| Code signing | native | macOS: `sign.identity`, hardened runtime, notarization stapled to DMG. Windows: Authenticode from `.pfx` in Go (no Windows SDK) or `sign.sign_command`; signs exe, libraries, installer, MSIX. Android keystore. Tests verify signed Windows installer payloads | `docs/public/en/building/signing.md`; `docs/architecture/tool.md:336-344`; tests `cmd/nsgo/windows_installer_test.go` `TestWindowsInstallerSignedPayload`, `cmd/nsgo/winsign_msix_test.go`, `cmd/nsgo/commands_test.go:375` | yes | n/a | yes (Apple signing needs macOS) |
| Cross-compiling from Linux | workaround / partial | Pure Go, `CGO_ENABLED=0`, so Windows and Linux packages build on Linux (the Windows installer is a Go program, without `makensis` or the Windows SDK; Authenticode signing runs in Go). **macOS `.app`/`.dmg` cannot be built on Linux**: needs `codesign`, `lipo`, `ditto`, `hdiutil`; `nsgo doctor` reports "needs a Mac with Xcode" | `cmd/nsgo/cgo.go`; `docs/architecture/tool.md:230`; `docs/public/en/building/signing.md` ("Signing runs in Go, so a Mac signs Windows builds without the Windows SDK"); `cmd/nsgo/doctor.go:244-246`; `cmd/nsgo/macdev_test.go:21` skips "needs darwin codesign" | n/a (host) | n/a (host) | cannot build on Linux |
| Running on this Linux host | not run | Windows and macOS packages were not built here in this task | n/a | not run | n/a | not run |

## 7. Other

| Need | Status | Answer | Evidence (file, test) | Windows | Linux | macOS |
|---|---|---|---|---|---|---|
| WebView | native | `core.WebView` and TSX `<WebView>`: WKWebView (macOS/iOS), WebView2 (Windows), WebKitGTK (Linux); `Ref.Load`, `Reload`, `GoBack`, `Evaluate`, `OnError`; renderer crash recovery on all three desktops; navigation and subresource policies; named `DataStore` and proxy on the three desktops | `docs/public/en/web-views.md`; `core/webview.go`; `pkg/types/index.d.ts:60`; tests `core/webview_test.go`, `pkg/tsx/webview_sandbox_test.go` `TestSandboxWebViewNavigationPolicyAndRefMethods` | yes (WebView2) | yes (WebKitGTK) | yes (WKWebView) |
| Embedding the Next.js UI as fallback | workaround | A `<WebView>` can load a URL or HTML. Next.js needs either a Node server (not shipped by NSGo) or a static export served by the app's Go side on `127.0.0.1` (Go HTTP server, see section 4), or `ServeScheme`/`srcdoc` HTML. Not tried with a Next.js app; on the web target cross-origin iframe limits apply. A sandboxed TSX package needs the `webview` capability | `docs/public/en/web-views.md`; `docs/architecture/sandbox.md`; `pkg/tsx/webview_sandbox_test.go` | workaround | workaround | workaround |
| Background tasks | native | Go goroutines run while the app runs; TSX async Go functions run on their own goroutine with a `context.Context`; TSX `setTimeout`/`setInterval`/`requestAnimationFrame` run on the engine goroutine. OS background refresh is mobile only (`core/background.go`: macOS/iOS/tvOS/Android), not a POS need | `docs/architecture/runtime.md`; `docs/public/en/go-interop.md`; `core/background.go`; `core/async.go` | yes (in-process) | yes (in-process) | yes (in-process) |
| Crash hooks | native (Go only) | `cx.CrashReports()` lists diagnostics written by an earlier process (`Version`, `Build`, `Platform`, `Kind`, `Time`), `Open()`, `Acknowledge()`. Not exposed to TSX (searched `pkg/tsx/*.go` for `CrashReport`: none) | `core/crashreport.go`; `docs/public/en/files.md` (`cx.LogsDir()`) | yes | yes | yes |
| Telemetry | missing | No telemetry or analytics SDK in either repo (searched `*.go` in `core/`, `desktop/`, `pkg/tsx/`: none). Logging uses `log.Print`, `NSGO_LOG` level, `cx.LogsDir()`; the app adds its own HTTP reporting | `docs/public/en/debugging.md`; `core/crashreport.go` | n/a | n/a | n/a |
| DevTools | native (experimental) | DevTools with a token, `-trace` for update traces, Delve attach for Go | `docs/public/en/debugging.md`; `api-stability.yaml` (`devtools: experimental`) | yes | yes | yes |

## 8. Plain NSGo vs NSGo TSX

NSGo is at `v0.6.1-nightly.20261216`, TSX at `v0.1.0`. `api-stability.yaml`
marks most NSGo packages `stable` and lists `automation`, `audio/voice`,
`camera`, `devtools`, `gpu`, `keyboard`, `miniprogram`, `nativeext` and
`screencapture` as `experimental`; the README still says the API is not stable
yet. `nsgo-tsx` ships no `api-stability.yaml`. Plain NSGo is Go components in
one binary: every API in this document is native, with no JS engine, no
interop layer and no ~20 MB reflection cost. NSGo TSX adds TSX, Tailwind
classes, hot reload, generated types and signed sandboxed packages, but each
byte of business logic still reaches Go through registered Go functions and
classes. The owner chose NSGo TSX for FloCafe; plain NSGo is only the fallback.

## Risks

1. **Printing is not built in.** ESC/POS over TCP 9100 is plain Go code, but USB, serial and spooler paths are unverified, and no repo code proves a POS printer works. Test with the real printer model first.
2. **Manual accessibility check is open.** `accessibility-capabilities.yaml` marks `real_screen_reader` as `pending` on Windows (Narrator/NVDA), Linux (Orca) and macOS (VoiceOver). Automated tests pass.
3. **macOS packages cannot be built on Linux.** Only Windows and Linux packages build on the Linux host. A Mac (or a macOS runner) is needed for `.app`, `.dmg`, signing and notarization.
4. **TSX has no direct file dialogs, file system or DNS-SD.** Every one of them needs a registered Go function. Plan a `native.go` layer early.
5. **No WebSocket module.** LAN multi-terminal sync must use the Go side, for example a Go HTTP server with WebSocket, or mDNS plus HTTP polling.
6. **cgo is rejected on desktop targets.** `mattn/go-sqlite3` fails at run time; only pure-Go SQLite such as `ncruces/go-sqlite3` works. Any Go dependency with cgo is out.
7. **TSX is v0.1.0 and pre-1.0.** `nsgo-tsx` pins a nightly NSGo (`v0.6.1-nightly...`) and has no API stability file. Upgrades can break the interop layer.
8. **The engine is not V8.** moejs lacks several newer JS features and most `Intl` locale data; dates format in English on native. `decimal.js` runs (probe), but any npm library must be vendored and checked first.
9. **Auto-update needs a release key and the `direct` channel.** The updater docs list untested cases: non-root `pkexec`, a Developer ID macOS update, Windows arm64, physical Android.
10. **Coexistence with the Electron UI.** The WebView fallback needs a local HTTP server or static export for Next.js; no such setup was built or run here.
