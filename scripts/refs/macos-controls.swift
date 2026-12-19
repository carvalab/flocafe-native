// Native macOS control crops for the D5 specimen sheet (docs/spec/ux-polish.md):
// AppKit's own NSButton, NSSegmentedControl, NSTextField, NSTextField title and
// a keypad NSButton, in the crop sizes of app/specimen.ts, saved as
// <out-dir>/native-<part>-<state>.png. Built with swiftc on the macOS runner
// by scripts/refs/macos.sh (CI only; not part of the app).
//
// Capture: a layer-backed AppKit control does not draw through
// bitmapImageRepForCachingDisplay + cacheDisplay; the window has to be captured
// as WindowServer composites it (nsgo's own macOS test host notes this in
// internal/platform/macos/testsurface.go: "WindowServer keeps the Core
// Animation effects ... that an AppKit cacheDisplayInRect: redraw omits").
// ScreenCaptureKit's current-process API needs no Screen Recording permission:
// https://developer.apple.com/documentation/screencapturekit/scshareablecontent/getcurrentprocessshareablecontent(completionhandler:)
// https://developer.apple.com/documentation/screencapturekit/scscreenshotmanager/captureimage(contentfilter:configuration:completionhandler:)
// https://developer.apple.com/documentation/screencapturekit/sccontentfilter/init(desktopindependentwindow:)
// The fallback is the system screencapture tool by window id (`-l`, `-o` no
// shadow): CGWindowListCreateImage is unavailable in the macOS 15+ SDK.
//
// Window: the part's crop size plus MARGIN on each side, cropped back to the
// crop size in the centre, so the window's rounded corner and edge are not in
// the crop (same rule as app/specimen.ts and the other OS samples).
//
// States: rest, focus (the window's first responder), disabled (isEnabled =
// false), selected (segmented control selectedSegment, NSButton state). Hover
// and the sidebar NSOutlineView row and the sheet are not captured here:
// AppKit has no API to set a control's hover state without a real pointer over
// it, a source-list row needs the running app's data source, and no native
// sample sheet exists. specimen.html lists those pairs as missing.
//
// Usage: macos-controls <0|1 light or dark> <out-dir>
import AppKit
import ImageIO
import ScreenCaptureKit

// app/specimen.ts SPECIMEN_MARGIN: extra points on each side of the part.
let margin = 24

struct Part {
    let name: String
    let states: [String]
    let w: Int
    let h: Int
}

let parts: [Part] = [
    Part(name: "button-primary", states: ["rest", "focus", "disabled"], w: 180, h: 72),
    Part(name: "button-secondary", states: ["rest", "focus", "disabled"], w: 180, h: 72),
    Part(name: "button-plain", states: ["rest", "focus", "disabled"], w: 180, h: 72),
    Part(name: "chip-on", states: ["rest", "focus", "disabled"], w: 140, h: 72),
    Part(name: "chip-off", states: ["rest", "focus", "disabled"], w: 140, h: 72),
    Part(name: "field-empty", states: ["rest", "focus"], w: 260, h: 96),
    Part(name: "field-filled", states: ["rest", "focus", "disabled"], w: 260, h: 96),
    Part(name: "page-header", states: ["rest"], w: 260, h: 80),
    Part(name: "numpad-key", states: ["rest", "focus"], w: 96, h: 80),
]

let args = CommandLine.arguments
guard args.count == 3 else {
    FileHandle.standardError.write("usage: macos-controls <0|1> <out-dir>\n".data(using: .utf8)!)
    exit(2)
}
let dark = args[1] == "1"
let outDir = args[2]
try? FileManager.default.createDirectory(atPath: outDir, withIntermediateDirectories: true)

let app = NSApplication.shared
// Regular policy and finishLaunching, as nsgo's native window tests do
// (internal/platform/macos/panels_native_test.go:35-36): an app that never
// finishes launching cannot become active, so no window of it becomes key.
app.setActivationPolicy(.regular)
app.finishLaunching()
let appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
app.appearance = appearance

func label(_ text: String, size: CGFloat, weight: NSFont.Weight = .regular) -> NSTextField {
    let l = NSTextField(labelWithString: text)
    l.font = NSFont.systemFont(ofSize: size, weight: weight)
    l.sizeToFit()
    return l
}

// control makes the native control for one part and state in a w x h area
// centred in the window, which is (w + 2*margin) x (h + 2*margin) points.
func control(part: String, state: String, w: Int, h: Int) -> NSView {
    let bw = CGFloat(w + 2 * margin), bh = CGFloat(h + 2 * margin)
    let box = NSView(frame: NSRect(x: 0, y: 0, width: bw, height: bh))
    box.wantsLayer = true
    // The window's own background shows through, as the app's page does.

    func place(_ v: NSView, width: CGFloat? = nil, height: CGFloat? = nil) {
        var f = v.frame
        if let ww = width { f.size.width = ww }
        if let hh = height { f.size.height = hh }
        v.frame = f
        v.frame.origin = NSPoint(x: (bw - f.width) / 2, y: (bh - f.height) / 2)
        box.addSubview(v)
    }

    if part.hasPrefix("button-") || part == "numpad-key" {
        let title = part == "button-primary" ? "Save" : part == "button-secondary" ? "Cancel" : part == "button-plain" ? "More" : "7"
        let b = NSButton(title: title, target: nil, action: nil)
        b.bezelStyle = part == "button-plain" ? .inline : .rounded
        if part == "button-primary" { b.keyEquivalent = "\r" }
        b.isBordered = part != "button-plain"
        b.sizeToFit()
        if part == "numpad-key" {
            b.setFrameSize(NSSize(width: 84, height: 32))
        }
        place(b)
        if state == "disabled" { b.isEnabled = false }
        return box
    }
    if part.hasPrefix("chip-") {
        let seg = NSSegmentedControl(labels: ["All"], trackingMode: .selectOne, target: nil, action: nil)
        seg.selectedSegment = part == "chip-on" ? 0 : -1
        seg.sizeToFit()
        place(seg)
        if state == "disabled" { seg.isEnabled = false }
        return box
    }
    if part.hasPrefix("field-") {
        let caption = label("Name", size: 11)
        let f = NSTextField(frame: NSRect(x: 0, y: 0, width: CGFloat(w) - 40, height: 22))
        f.bezelStyle = .roundedBezel
        f.isBezeled = true
        f.stringValue = part == "field-filled" ? "Ada" : ""
        f.placeholderString = part == "field-empty" ? "Your name" : nil
        caption.frame.origin = NSPoint(x: (bw - f.frame.width) / 2, y: bh / 2 + 2)
        f.frame.origin = NSPoint(x: (bw - f.frame.width) / 2, y: bh / 2 - 26)
        box.addSubview(caption)
        box.addSubview(f)
        if state == "disabled" { f.isEnabled = false }
        return box
    }
    if part == "page-header" {
        place(label("Settings", size: 22))
        return box
    }
    return box
}

// Reply carries the completion handler's result back to the main thread.
final class Reply: @unchecked Sendable {
    private let lock = NSLock()
    private var image: CGImage?
    private var message: String?

    func set(image: CGImage?, message: String?) {
        lock.lock()
        self.image = image
        self.message = message
        lock.unlock()
    }

    func get() -> (CGImage?, String?) {
        lock.lock()
        defer { lock.unlock() }
        return (image, message)
    }
}

// waitReply waits for a completion handler while the run loop keeps turning.
func waitReply(_ done: DispatchSemaphore, seconds: Double) -> Bool {
    let deadline = Date(timeIntervalSinceNow: seconds)
    while Date() < deadline {
        if done.wait(timeout: .now()) == .success { return true }
        RunLoop.current.run(mode: .default, before: Date(timeIntervalSinceNow: 0.005))
    }
    return done.wait(timeout: .now()) == .success
}

// captureScreenCaptureKit captures this process's own window at its backing
// resolution, with no Screen Recording permission.
func captureScreenCaptureKit(_ win: NSWindow) -> (CGImage?, String?) {
    let number = CGWindowID(win.windowNumber)
    let frame = win.frame
    let scale = win.backingScaleFactor
    let reply = Reply()
    let done = DispatchSemaphore(value: 0)
    SCShareableContent.getCurrentProcessShareableContent { content, error in
        if let error = error {
            reply.set(image: nil, message: "\(error)")
            done.signal()
            return
        }
        guard let content = content,
              let scWin = content.windows.first(where: { $0.windowID == number }) else {
            reply.set(image: nil, message: "own window \(number) is not in the process content")
            done.signal()
            return
        }
        let filter = SCContentFilter(desktopIndependentWindow: scWin)
        let config = SCStreamConfiguration()
        config.width = Int((frame.width * scale).rounded())
        config.height = Int((frame.height * scale).rounded())
        config.showsCursor = false
        config.ignoreShadowsSingleWindow = true
        SCScreenshotManager.captureImage(contentFilter: filter, configuration: config) { image, error in
            if let error = error {
                reply.set(image: nil, message: "\(error)")
            } else if let image = image {
                reply.set(image: image, message: nil)
            } else {
                reply.set(image: nil, message: "no image")
            }
            done.signal()
        }
    }
    guard waitReply(done, seconds: 5) else {
        return (nil, "ScreenCaptureKit timed out")
    }
    return reply.get()
}

// captureWindowList is the fallback: the window's on-screen composite by its
// window number, through /usr/sbin/screencapture, without its shadow.
func captureWindowList(_ win: NSWindow) -> CGImage? {
    let path = NSTemporaryDirectory() + "macos-controls-\(win.windowNumber).png"
    let p = Process()
    p.executableURL = URL(fileURLWithPath: "/usr/sbin/screencapture")
    p.arguments = ["-x", "-o", "-l", String(win.windowNumber), path]
    guard (try? p.run()) != nil else { return nil }
    p.waitUntilExit()
    defer { try? FileManager.default.removeItem(atPath: path) }
    guard p.terminationStatus == 0,
          let src = CGImageSourceCreateWithURL(URL(fileURLWithPath: path) as CFURL, nil) else { return nil }
    return CGImageSourceCreateImageAtIndex(src, 0, nil)
}

// captureCrop waits for the window to composite, captures it and crops the
// centre to the part's crop size.
func captureCrop(_ win: NSWindow, w: Int, h: Int) -> (CGImage?, String) {
    let totalW = CGFloat(w + 2 * margin), totalH = CGFloat(h + 2 * margin)
    var last = "no attempt"
    for _ in 0..<25 {
        win.displayIfNeeded()
        RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.08))
        var (image, message) = captureScreenCaptureKit(win)
        if image == nil {
            image = captureWindowList(win)
            if image == nil { continue } else { message = nil }
        }
        guard let img = image else { continue }
        let sx = CGFloat(img.width) / totalW, sy = CGFloat(img.height) / totalH
        guard abs(sx - sy) < 0.05, sx >= 1 else {
            last = "capture \(img.width)x\(img.height) does not match the \(Int(totalW))x\(Int(totalH)) window"
            continue
        }
        let cw = Int((CGFloat(w) * sx).rounded()), ch = Int((CGFloat(h) * sy).rounded())
        let rect = CGRect(x: (img.width - cw) / 2, y: (img.height - ch) / 2, width: cw, height: ch)
        if let crop = img.cropping(to: rect) {
            return (crop, "")
        }
        last = message ?? "crop failed"
    }
    return (nil, last)
}

// A borderless window cannot become key by default (NSWindow.canBecomeKey is
// true only with a title bar or resize bar), and only the key window draws the
// default button in the accent and the focus ring:
// https://developer.apple.com/documentation/appkit/nswindow/canbecomekey
final class KeyWindow: NSWindow {
    override var canBecomeKey: Bool { true }
    override var canBecomeMain: Bool { true }
}

for part in parts {
    for state in part.states {
        let win = KeyWindow(
            contentRect: NSRect(x: 0, y: 0, width: part.w + 2 * margin, height: part.h + 2 * margin),
            styleMask: [.borderless], backing: .buffered, defer: false)
        win.isReleasedWhenClosed = false
        win.appearance = appearance
        win.backgroundColor = .windowBackgroundColor
        win.hasShadow = false
        let content = control(part: part.name, state: state, w: part.w, h: part.h)
        win.contentView = content
        win.orderFrontRegardless()
        // The deprecated call, as nsgo's activateApp does (internal/platform/macos/
        // macos.go:1365): macOS 14's activate() is asynchronous and may be refused.
        app.activate(ignoringOtherApps: true)
        win.makeKeyAndOrderFront(nil)
        // Activation completes only once the app handles its events (nsgo
        // windowsession_test.go:58), so pump them, not only the run loop.
        let settle = Date(timeIntervalSinceNow: 4)
        while !(app.isActive && win.isKeyWindow) && Date() < settle {
            if let e = app.nextEvent(matching: .any, until: Date(timeIntervalSinceNow: 0.05), inMode: .default, dequeue: true) {
                app.sendEvent(e)
            }
        }
        if !win.isKeyWindow {
            FileHandle.standardError.write("macos-controls: \(part.name) \(state): window is not key, the default button draws inactive\n".data(using: .utf8)!)
        }
        if state == "focus", let first = content.subviews.first(where: { $0.acceptsFirstResponder }) {
            win.makeFirstResponder(first)
        }
        content.layoutSubtreeIfNeeded()
        content.displayIfNeeded()
        let (crop, why) = captureCrop(win, w: part.w, h: part.h)
        guard let image = crop else {
            FileHandle.standardError.write("macos-controls: no capture for \(part.name) \(state): \(why)\n".data(using: .utf8)!)
            exit(1)
        }
        let rep = NSBitmapImageRep(cgImage: image)
        guard let png = rep.representation(using: .png, properties: [:]) else {
            FileHandle.standardError.write("macos-controls: no PNG for \(part.name) \(state)\n".data(using: .utf8)!)
            exit(1)
        }
        let path = "\(outDir)/native-\(part.name)-\(state).png"
        do {
            try png.write(to: URL(fileURLWithPath: path))
        } catch {
            FileHandle.standardError.write("macos-controls: \(path): \(error)\n".data(using: .utf8)!)
            exit(1)
        }
        win.orderOut(nil)
        RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.02))
    }
}
