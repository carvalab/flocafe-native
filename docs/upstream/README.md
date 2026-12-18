# Upstream drafts

Nothing here has been sent. Each draft waits for the owner's OK.

| Draft | To | Status |
|---|---|---|
| `flocafe-discussion.md` | FloCafe Discussions | ready; the 10 high items in `docs/E2E-REPORT.md` are fixed |
| `flocafe-pr.md` | FloCafe PR | waits for a maintainer's approval in the Discussion |
| nsgo build-break issue | nsgo / nsgo-tsx | not needed: fixed upstream on 2026-12-18 |

The build-break: on 2026-12-16, nsgo main `49c80423e` did not build with nsgo-tsx main `e93ac99` (`updater.State.Available` changed type). On 2026-12-18, nsgo `v0.7.0` builds with nsgo-tsx `6898e31` ("chore(release): 0.2.0"). The MVP moved to both in `9c98c4b`. One small point is left: nsgo-tsx has no `v0.2.0` tag (the remote has only `v0.1.0`), so `go get github.com/nsgo-dev/nsgo-tsx@v0.2.0` fails and the MVP pins the commit. My guess is that the tag will follow; I wrote no issue for it.
