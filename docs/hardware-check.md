# Hardware checks

Five checks need real hardware. Each one below says what to install, what
to click, what a pass looks like, and what to send back.

If you have Go installed, you can run the app from source instead of a binary:
see "Try it" in the root `README.md`.

## Binaries

From the repo root:

```sh
sh app/scripts/build-all.sh
```

This writes four unsigned binaries to `dist/` (about 42 s):

| OS | File |
|---|---|
| Windows x64 | `dist/app-windows-amd64.exe` |
| macOS Apple Silicon | `dist/app-darwin-arm64` |
| macOS Intel | `dist/app-darwin-amd64` |
| Linux x64 | `dist/app-linux-amd64` |

They are cross-built from Linux with plain `CGO_ENABLED=0 go build -trimpath
-ldflags='-s -w'`. Only the Linux binary has run here (under Xvfb, not on a
screen). CI runs the test suite on Windows and macOS, but these binaries have never
run there, and none is signed.

## Run with a COPY of the database

Never point the app at the store's live `flo.db`. The app writes orders,
payments and settings to the open file.

1. Close FloCafe on the store PC.
2. Copy `flo.db` and any `flo.db-wal` and `flo.db-shm` beside it into a new
   folder (for example `flo-check/`). Delete nothing in the live folder.
3. Start the app with `FLO_DB` set to that copy. Leave `FLO_PRINTER` unset: it
   is a test-only override. `FLO_TICKET_DIR` is optional (preview PNGs).

Windows PowerShell (in the folder with the copy and the binary):

```powershell
$env:FLO_DB = "C:\flo-check\flo.db"
$env:FLO_TICKET_DIR = "C:\flo-check\tickets"
.\app-windows-amd64.exe
```

macOS / Linux:

```sh
chmod +x ./app-darwin-arm64          # or app-darwin-amd64
FLO_DB="$PWD/flo-check/flo.db" FLO_TICKET_DIR="$PWD/flo-check/tickets" ./app-darwin-arm64
```

If `FLO_DB` is not set, the app opens `testdata/flo.db` under the current
folder, never a live file. Sign in with a staff member's PIN from that DB.
The dev copy made by `app/scripts/copy-db.sh` has Demo Owner PIN `1234`.

On macOS, if Gatekeeper blocks the unsigned binary, right-click it and choose
Open, or run `xattr -d com.apple.quarantine ./app-darwin-arm64`.

## 1. Windows USB receipt printer through the OS queue

Install: the printer's Windows driver, so the queue shows in Windows Settings
→ Printers & scanners. Confirm its exact name in PowerShell with `Get-Printer`.

Steps:
1. Start the app as above on the Windows PC.
2. Sign in as owner or manager, open **Settings**.
3. Under **Receipt printer**, tap the queue in **Printers found on this
   computer**. The app sets `queue://<name>`. Or open **Advanced** and type
   `queue://<exact queue name>` in **Printer target**.
4. Tap **Test print**. This saves settings, then prints a sample ticket.

Pass: paper comes out of the USB printer with your business name and one item
named `Test print`. The screen shows `Test print sent` and `Test print sent
to queue://<name>`. A failure shows a red error box (for example `printer:
cannot open printer "..." failed (Win32 error ...)` or an out-of-paper/offline
message).

Send back: a photo of the printed ticket, the exact queue name, and the
Settings screen text or the full error.

Not checked yet: the Windows winspool code compiles and has never run.

## 2. Network printer on port 9100

Install: nothing; the printer must be reachable on the LAN and accept raw
print jobs on port 9100 (RAW / JetDirect). A fixed IP or DHCP reservation
helps.

Steps:
1. From the PC, confirm the port: Windows `Test-NetConnection 192.0.2.50
   -Port 9100`; macOS or Linux `nc -z 192.0.2.50 9100`. Pass here is
   `TcpTestSucceeded : True` (or no error from `nc`).
2. Start the app with the DB copy. Open **Settings** → **Advanced** →
   **Printer target**, enter `tcp://192.0.2.50:9100` (use your printer's
   IP), and tap **Test print**.
3. Read the status line under the queue list: `Printer online` is best;
   `Printer reachable, no status reply` still prints on many models that do
   not answer status queries.

Pass: the same test ticket prints. Send back: a photo of the ticket, the
printer make/model and IP, and the status line (or the error text).

## 3. macOS start and print

Install: a Mac with a print queue (System Settings → Printers & Scanners).
Check the queue name with `lpstat -e` in Terminal.

Steps:
1. Use `app-darwin-arm64` on Apple Silicon, `app-darwin-amd64` on Intel.
2. Start it with the DB copy command above.
3. Pass start when the PIN login screen appears, you can sign in, and the
   tables screen loads.
4. Open **Settings**, tap the queue in **Printers found on this computer**
   (sets `queue://<name>`) or set `tcp://<IP>:9100` under **Advanced**, then
   tap **Test print**.

Pass: the window opens, sign-in works, and the test ticket prints. Send back:
macOS version and chip, a photo of the screen, and a photo of the ticket or
the error text.

Not checked yet: the macOS binary has never run, and it is unsigned.

## 4. Touch screen

Install: nothing extra. Run any OS binary on the touch device (same DB copy
steps).

Steps with a finger only:
1. Login: tap your staff row, tap the PIN digits, tap Sign in.
2. Sidebar: tap the toggle, tap a nav item, tap the toggle again.
3. POS: tap a table, tap a product, tap Pay, pick the payment method,
   tap Complete payment, then tap New order.
4. Settings: tap **Test print**.

Pass: every control responds to the first tap, with no double tap needed.
Buttons and rows are at least 44 pt tall, the PIN keypad digits register on
first tap, and the sidebar opens and closes. Send back: device and OS, a
photo of the screen, and the first control that missed a tap.

Not checked yet: no touch hardware has run this app.

## 5. LAN with 2 devices

Not built today: there is no multi-device mode. No HTTP server, no mDNS
advertise or browse, no QR pairing screen, and no device tokens. `docs/lan.md`
is a design study only; the Go pairing state machine
(`app/flows/pairing.go`) has no UI or network transport.

Steps that exist today: none to share data between two devices. The only
LAN check is check 2's port test, repeated from the second device:

- On a second device on the same Wi-Fi, run `Test-NetConnection
  <printer-IP> -Port 9100` (Windows) or `nc -z <printer-IP> 9100` (macOS,
  Linux).
- Pass: the second device reaches the printer on 9100.

Do not put one `flo.db` on a shared folder for two devices; SQLite over a
network share is unsafe. Each device needs its own copy.

Send back: the second-device port test result. No two-device pairing test is
possible until the LAN work is built.

## What has not been checked

- No Windows, macOS or touch hardware run.
- No real printer ran these checks here; tests here used a fake TCP listener
  and file targets.
- LAN multi-device, pairing and discovery are not built in the MVP.
