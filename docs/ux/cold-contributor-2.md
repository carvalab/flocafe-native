# Cold-contributor test 2 (branch pocket/cold-contributor-test-2-same-settings-ta-b67617, not merged)

Same task as test 1, after D9 and D10. No known list grew. The first full check failed only on the missing gitignored 1-year DB in the worktree. The fixes that followed: the full-check DB step, a one-file test command, the `>>` selector rule and no `PageHeader` inside Settings (`CONTRIBUTING.md`), and a settings-frame test that reads `zz-gallery.tsx` instead of a second list. Its notes, as written:

# Cold contributor notes: Receipt footer settings tab

Where the docs were silent or unclear, what I needed, where I looked, and what I guessed.

## Guesses

1. **Settings tab test file name.** I needed the name of `app/<name>.test.tsx` for the new test.
   Looked: `CONTRIBUTING.md:85` only says "Add a TSX test in `app/<name>.test.tsx` with
   `nsgo/test` (`open`, `press`, `expect`), like `app/updates-tab.test.tsx` and
   `app/settings-tabs.test.tsx`". Guessed `app/receipt-footer-tab.test.tsx`, named after the
   nav section id.
2. **Focused test command.** The TDD skill says to discover the focused test command from the
   repo. `CONTRIBUTING.md:117-138` and `app/README.md:57-63` only give the full suite
   (`go tool nsgo test`). Guessed `cd app && env CGO_ENABLED=0 go tool nsgo test -run
   'TestTSX/receipt-footer-tab'`. First try `-run 'receipt footer'` ran 0 tests because the
   subtest name is the file name plus the test title with underscores (`TestTSX` wrapper).
3. **Selected state of a filter chip in `nsgo/test`.** I needed to assert the selected chip.
   Looked: `app/settings-tabs.test.tsx:47-48,62-63,76-77` shows `state:checked`/`state:unchecked`
   on a Switch `stateTestID` wrapper, but no example uses `state:selected` or a Chip. The
   selector `>>` looks inside the previous match, so `id:receipt-footer-all >> state:selected`
   never matched and failed my test. Guessed a wrapper `View testID="receipt-footer-filters"`
   around the two chips and asserted `id:receipt-footer-filters >> state:selected`.
4. **Page header inside a settings tab.** The task asks for "a page header". Looked:
   `CONTRIBUTING.md:48-64` says copy the root width and `look.card` from
   `app/screens/AccountSettingsTab.tsx:30` and `PrivacySettingsTab.tsx:46`; neither neighbour
   uses `PageHeader`; existing tabs put an inline `Text class="text-xl font-semibold"`
   inside the card (`PrivacySettingsTab.tsx:51`, `UpdatesSettingsTab.tsx:105`). Guessed to
   put `<PageHeader>` (`app/ui/PageHeader.tsx`) above the card and no inline card title.
5. **Initial values.** The task gives no defaults. Guessed empty footer text, filter "All"
   selected, and "Print footer" on (checked), like the default-on switches in
   `PrivacySettingsTab.tsx:20` and `UpdatesSettingsTab.tsx:20-21`.
6. **Save behavior and status text.** The task says local TSX signals, no Go data code;
   `CONTRIBUTING.md:61-63` says local `signal` state plus a status text, and a Go call only
   when the tab saves data. Guessed Save sets a local status text "Saved" beside the button
   and persists nothing.
7. **testIDs.** `CONTRIBUTING.md:62` says use `<tab>-...` testIDs. No rule names the slug
   or elements. Guessed slug `receipt-footer` and ids `receipt-footer-section`,
   `receipt-footer-title`, `receipt-footer-text`, `receipt-footer-filters`,
   `receipt-footer-all`, `receipt-footer-only-paid`, `receipt-footer-print`,
   `receipt-footer-print-state`, `receipt-footer-save`, `receipt-footer-status`.
8. **Settings nav id and placement.** `CONTRIBUTING.md:59` says one entry
   `{ id: "<id>", label: "<label>" }` and "Place the tab next to its related section."
   Guessed id `receipt-footer`, label `Receipt footer`, placed right after `printer`
   ("Receipt printer").
9. **Gallery frame test list (`app/gallery_settings_frame_test.go`).** `CONTRIBUTING.md:70-73`
   says `galleryScreenList` in `app/gallery_screens.go` is "one source" that the UX tests
   and the A2 matrix read. But `app/gallery_settings_frame_test.go:15-29` keeps its own
   hardcoded `tabs` list and never reads `galleryScreenList`. A new tab is not checked by
   that test unless added there. Guessed to add `{"ReceiptFooterSettingsTab",
   "receipt-footer", "receipt-footer-section"}`. (The doc did not say this list exists.)
10. **`copy-db.sh` from a worktree.** `CONTRIBUTING.md:123` gives the full check with
    `FLOCAFE_DIR=${FLOCAFE_DIR:-$HOME/Work/FloCafe}`, but `app/README.md:12` says only
    `sh app/scripts/copy-db.sh`. Running that directly in the worktree failed with
    `cp: cannot stat '.../worktrees/Cold.../app/../../FloCafe/flo.db'` because the script
    defaults to a sibling checkout (`app/scripts/copy-db.sh:7`). I used
    `FLOCAFE_DIR=$HOME/Work/FloCafe sh app/scripts/copy-db.sh`. The full check line does set
    `FLOCAFE_DIR`, so this is only a gap for a person running the script alone.
11. **Full check needs the gitignored 1-year DB.** `CONTRIBUTING.md:122-140` lists
    `golden-cash-sessions-1y` (and `day-diff`) in the full check, but does not say they
    need `bench/data/flo-1y.db`, which is gitignored (`.gitignore:8`) and so missing in a
    fresh worktree. I did not guess a path from the docs; I found the script's
    `SRC="${FLO_1Y_DB:-$APP/../bench/data/flo-1y.db}"` (`app/scripts/golden-cash-sessions-1y.sh:7`)
    and symlinked `bench/data/flo-1y.db` from the main checkout's ignored copy
    (`/home/pacman/Work/flocafe-nsgo/bench/data/flo-1y.db`) before the second full check.

## Doc line drift (not a guess)

- `CONTRIBUTING.md:54` cites `app/screens/AccountSettingsTab.tsx:30` for `look.card`; line 30
  is the `<View class={card}>` use. The `const card = "gap-4 p-5 " + look.card;` definition is
  at `app/screens/AccountSettingsTab.tsx:8`.

## Gate and test failures

- **TDD RED run** (expected, before the tab existed):
  `env CGO_ENABLED=0 go tool nsgo test -run 'TestTSX/receipt-footer-tab'` failed with
  `✗ TestTSX/receipt-footer-tab.test.tsx` and `at Object.press` when pressing
  `id:settings-nav-receipt-footer` (no Settings section yet). The docs did not name this
  command (guess 2).
- **Focused test after first implementation** failed with
  `expected false to be true` on `id:receipt-footer-all >> state:selected`. The docs did not
  explain the `state:` selector's descendant rule (guess 3). Fixed with the wrapper testID.
- **First full check failed at `golden-cash-sessions-1y`:**
  `golden-cash-sessions-1y FAIL` then
  `cp: cannot stat '/home/pacman/.pi-pocket/worktrees/cold-contributor-test-2-same-settings-ta-b67617/app/../bench/data/flo-1y.db': No such file or directory`.
  The docs gave the full check command and the script names, but did not say the check
  needs a gitignored 1-year DB that is absent in a worktree (guess 11). Everything before
  it passed (`go vet`, `go test ./...`, `go tool nsgo check`, `go tool nsgo test` with 330
  passed, and the six scripts before it).
- **Second full check after symlinking `bench/data/flo-1y.db`:** `CHECK_OK`. All gates passed:
  raw controls, known lists, gallery screen list vs branches, settings frame test, a11y
  gallery, layout probe, contrast, and the 330 TSX tests. The first full check was not
  green; the code did not change between the two runs.
