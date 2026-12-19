// Native macOS control crops for the D5 specimen sheet (docs/spec/ux-polish.md):
// AppKit's own NSButton, NSSegmentedControl, NSTextField, NSTextField title and
// a keypad NSButton, in the crop sizes of app/specimen.ts, saved as
// <out-dir>/native-<part>-<state>.png. Built with swiftc on the macOS runner
// by scripts/refs/macos.sh (CI only; not part of the app).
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
app.setActivationPolicy(.accessory)
let appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
app.appearance = appearance

func label(_ text: String, size: CGFloat, weight: NSFont.Weight = .regular) -> NSTextField {
    let l = NSTextField(labelWithString: text)
    l.font = NSFont.systemFont(ofSize: size, weight: weight)
    l.sizeToFit()
    return l
}

// control makes the native control for one part and state in a w x h view.
func control(part: String, state: String, w: Int, h: Int) -> NSView {
    let box = NSView(frame: NSRect(x: 0, y: 0, width: w, height: h))
    box.wantsLayer = true
    // The window's own background shows through, as the app's page does.

    func place(_ v: NSView, width: CGFloat? = nil, height: CGFloat? = nil) {
        var f = v.frame
        if let ww = width { f.size.width = ww }
        if let hh = height { f.size.height = hh }
        v.frame = f
        v.frame.origin = NSPoint(x: (CGFloat(w) - f.width) / 2, y: (CGFloat(h) - f.height) / 2)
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
        if state == "focus" { b.window?.makeFirstResponder(b) }
        return box
    }
    if part.hasPrefix("chip-") {
        let seg = NSSegmentedControl(labels: ["All"], trackingMode: .selectOne, target: nil, action: nil)
        seg.selectedSegment = part == "chip-on" ? 0 : -1
        seg.sizeToFit()
        place(seg)
        if state == "disabled" { seg.isEnabled = false }
        if state == "focus" { seg.window?.makeFirstResponder(seg) }
        return box
    }
    if part.hasPrefix("field-") {
        let caption = label("Name", size: 11)
        let f = NSTextField(frame: NSRect(x: 0, y: 0, width: CGFloat(w) - 40, height: 22))
        f.bezelStyle = .roundedBezel
        f.isBezeled = true
        f.stringValue = part == "field-filled" ? "Ada" : ""
        f.placeholderString = part == "field-empty" ? "Your name" : nil
        caption.frame.origin = NSPoint(x: (CGFloat(w) - f.frame.width) / 2, y: CGFloat(h) / 2 + 2)
        f.frame.origin = NSPoint(x: (CGFloat(w) - f.frame.width) / 2, y: CGFloat(h) / 2 - 26)
        box.addSubview(caption)
        box.addSubview(f)
        if state == "disabled" { f.isEnabled = false }
        if state == "focus" { f.window?.makeFirstResponder(f) }
        return box
    }
    if part == "page-header" {
        place(label("Settings", size: 22))
        return box
    }
    return box
}

for part in parts {
    for state in part.states {
        let win = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: part.w, height: part.h),
            styleMask: [.borderless], backing: .buffered, defer: false)
        win.isReleasedWhenClosed = false
        win.appearance = appearance
        win.backgroundColor = NSColor.windowBackgroundColor
        let content = control(part: part.name, state: state, w: part.w, h: part.h)
        win.contentView = content
        win.orderFrontRegardless()
        win.makeKey()
        if state == "focus", let first = content.subviews.first(where: { $0.acceptsFirstResponder }) {
            win.makeFirstResponder(first)
        }
        content.layoutSubtreeIfNeeded()
        content.displayIfNeeded()
        guard let rep = content.bitmapImageRepForCachingDisplay(in: content.bounds) else {
            FileHandle.standardError.write("macos-controls: no bitmap for \(part.name) \(state)\n".data(using: .utf8)!)
            exit(1)
        }
        content.cacheDisplay(in: content.bounds, to: rep)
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
    }
}
