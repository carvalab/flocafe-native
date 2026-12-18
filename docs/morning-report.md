# Morning report, 2026-12-17

Branch `mvp-analysis` in `<repo>`. Nothing pushed. The pitch is `REPORT.md`; the log, with times, is `night-plan.md`.
The pitch is not sent upstream: that waits for your OK.

## Done since the first report

- **v161 tests:** every Go and TSX test now runs on FloCafe's v80 and v161 schemas, each test on its own DB copy (`app/internal/testdb`, `FLO_TEST_SCHEMA=v161`).
- **Bugs found by v161:** every payment hung when "require an open shift" was on (a DB deadlock in `pos/pay.go`); the open-shift rule was per store, not per user (FloCafe migration 120).
- **State machine gaps:** no faked manager PIN (a system event `cancel_empty` instead); FloCafe's own refusal texts.
- **Flows vs FloCafe** (`flow-compare.md`, 12 screenshots): cash pay 5 taps (FloCafe 7), card pay 6 (7). Order search, typed counted cash at close, no kitchen dead end.
- **Hardware kit:** `app/scripts/build-all.sh` and `docs/hardware-check.md` (5 checks for a Windows PC with a USB printer).
- **Features, each checked against FloCafe's own code:** add-ons and sizes with their stock; recipes (ingredient stock and ingredient cost); expense payments; category delete when not empty; phone duplicates; kitchen stations with per-station tickets and a kitchen ticket language; split again; old cash shift auto-close (dated on its own day); the "split checks" setting; a sample ticket that adds up.
- **Not gaps after all:** FloCafe has no staff shifts apart from cash sessions, no expense payment reversal and no "unsplit".

Final checks on a fresh DB copy, both schemas: `go vet`, `go test` (22 packages), `nsgo check`, `nsgo test` (140 passed, 1 skipped), 7 round-trips and goldens, file cap, gofmt.

## Decisions taken without you (all can be undone)

- FloCafe wins over a "nicer" rule. Example: a void gives back no stock, and a refund gives back only add-on stock, because FloCafe does so (`orders.ts:6619`, `refund.ts:712-735`).
- Flow polish target: no more taps than FloCafe, and steps that protect money stay.
- `split_checks_enabled` is off by default, as in FloCafe. A store with it off sees no "By item" split.
- `nyaruka/phonenumbers` is not added. Phone duplicates use digits only. It passes the 4-month rule; adding it is your call (closer parity vs a bigger binary).

## Failures and fixes in the night

- A merged worker restored stock on void and refund, against FloCafe. The recipes worker found it; I checked FloCafe and it was fixed in `4067d74`. The golden now covers sale + void and sale + refund.
- The server restarted during a check, after 02:11. The merge was already committed; I re-ran the check in full.
- A test wrote a ticket file into the repo. It is now untracked and ignored.

## Not checked, and open

- Windows, macOS, real printers, touch screens, a LAN with 2 real devices, a real store DB.
- `go tool nsgo build` refuses the local `replace` module on license text; `build-all.sh` uses plain `go build`.
- nsgo main and nsgo-tsx main do not build together. The MVP pins an older nsgo.
- Under 50% use and not built: the tables screen, QR menu, full tax settings, server app and LAN pairing, WhatsApp, data, loyalty. PDF has no NSGo path.
- Round 5 is running: destructive red buttons, plurals, refund panel in view, 0-decimal currencies, chefs per kitchen station.

## Advice for the machine

- Set `TMPDIR=$HOME/.cache/tmp`, because `/tmp` is RAM (tmpfs).
- Run Pi Pocket as a systemd user service, so a restart or an OOM kill brings it back.
