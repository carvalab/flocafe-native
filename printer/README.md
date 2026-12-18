# printer

Pure-Go ESC/POS transport for FloCafe receipts on Windows, Linux and macOS.
It sends raw bytes only: build the bytes with the receipt renderer, then call
`Send`. No cgo, so `CGO_ENABLED=0` builds work.

```go
import "flocafe-nsgo/printer"

err := printer.Send(ctx, "queue://EPSON TM-T20III", escposBytes)
printers, err := printer.List(ctx)
status, err := printer.Status(ctx, "tcp://192.0.2.50:9100")
```

## API

- `Send(ctx, target, data []byte) error`
  - `tcp://host:9100` (port defaults to 9100): raw TCP. Small payloads are
    written in one pass; payloads over 4096 bytes go in 4096-byte chunks with
    10 ms between chunks, one connection per `host:port` at a time. After the
    payload it sends `DLE EOT 1`, waits up to 600 ms for a reply, then
    half-closes. 5 s dial and write idle timeout.
  - `queue://<name>`: OS print queue. On Windows, winspool.drv RAW print; on
    Linux and macOS, `lp -d <name> -o raw -- <tmpfile>` (0600 temp file,
    removed after `lp`). An empty name on Linux/macOS uses the default CUPS
    queue. A CUPS queue that is disabled or not accepting jobs is refused
    first, from `lpstat -p` / `lpstat -a`.
  - `file:///path`: writes the bytes to a local file (mode 0600). For tests
    and demos.
- `List(ctx) ([]Printer, error)`: OS queues. Windows: `EnumPrintersW`
  (local and connection queues, level 4). Linux/macOS: `lpstat -e`.
- `Status(ctx, target) (*StatusResult, error)`: only `tcp://` targets. Sends
  `DLE EOT` queries 1 to 4 on one connection with an 800 ms timeout. Network
  failures come back in the result (`Reachable`, `Answered`), not as an
  error. Invalid status bytes are dropped.

Network target validation follows FloCafe: empty host, control characters,
cloud metadata hosts and IPs, `0.0.0.0`, `255.255.255.255`, and IPv4-mapped or
NAT64 forms of blocked IPv4 addresses are rejected. Resolved DNS addresses
get the same IP checks in `net.Dialer.Control` before connect.

## FloCafe source map (c71c7e10)

| Go code | FloCafe |
|---|---|
| `Send` `tcp://` (`tcp.go`) | `printViaNetwork()` in `main/printers/thermal.ts` |
| per-endpoint lock (`tcp.go`) | `withNetworkPortLock()` in `network-port-lock.ts` |
| target validation (`printer.go`) | `validateNetworkPrinterTarget()`, `createValidatedPrinterLookup()` in `network-target.ts` |
| `Send` `queue://` on Linux/macOS (`queue_unix.go`) | `printViaCups()` and `describeCupsQueueProblem()` in `thermal.ts` |
| `Send` `queue://` on Windows (`queue_windows.go`) | `printViaUSBWindows()` and `WINSPOOL_HELPER_SOURCE` in `thermal.ts` |
| `List` on Linux/macOS (`queue_unix.go`) | printer enumeration from `lpstat` in `detectMacOSPrinters()` / `detectLinuxPrinters()` |
| `List` on Windows (`queue_windows.go`) | queue list in `detectWindowsPrinters()` (Get-CimInstance there) |
| `Status` and DLE EOT decode (`status.go`) | `probeNetworkPrinterStatus()` and decoders in `escpos-status.ts` |

Windows API docs used for the winspool calls:
- https://learn.microsoft.com/en-us/windows/win32/printdocs/openprinter
- https://learn.microsoft.com/en-us/windows/win32/printdocs/startdocprinter
- https://learn.microsoft.com/en-us/windows/win32/printdocs/enddocprinter
- https://learn.microsoft.com/en-us/windows/win32/printdocs/enumprinters

Go `net.Dialer.Control` docs: https://pkg.go.dev/net#Dialer.Control

## Differences from FloCafe

- The Windows queue bypass (`windows-queue-bypass.ts`) is not in this module.
  A refused queue returns its error; the caller can retry with a `tcp://`
  target. The queue's TCP port lookup (`Win32_TCPIPPrinterPort`) is not done.
- The macOS Mac App Store path (`printViaLocalIpp`, IPP over the local CUPS
  socket) is not in this module.
- FloCafe checks printer addresses against its own local server ports. This
  module has no server ports, so that check is omitted.
- FloCafe runs PowerShell for Windows printing; this module calls winspool.drv
  directly in Go and does not need PowerShell.
- `List` on Windows uses `EnumPrintersW` instead of `Get-CimInstance`, so it
  returns queue names only.
- `Status` returns only the fields FloCafe's `PrinterStatusResult` reports and
  does not map them to a failure cause (`statusToFailureCause` stays in Go
  callers if needed).

## Tests

```
cd printer
go vet ./...
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...
```

Tests cover:
- a fake TCP printer: whole bytes in order for small and 10000-byte payloads,
  the trailing `DLE EOT 1` drain query, serialized connections per endpoint,
  connection refused, and rejected targets;
- `Status` against a fake printer (online, cover open, cutter error, paper
  out) and a silent printer;
- `file://` output;
- the `lp` path with fake `lp` and `lpstat` scripts on `PATH`: arguments,
  payload bytes, temp file mode 0600 and removal, empty queue name, unsafe
  name, disabled and not-accepting queue, `lp` failure, and `List` with
  `lpstat -e`.

Not tested:
- No Windows or macOS machine was available. Windows and macOS files only
  cross-compile; winspool.drv calls and `lpstat -p/-a` on macOS never ran.
- No real ESC/POS printer or CUPS queue was used. The TCP frame format,
  chunking, status decoding and `lp` invocation are checked against fakes
  only.
- Windows `EnumPrintersW` and the blocking-state refusal in `ensureReady`
  are unverified at runtime.
