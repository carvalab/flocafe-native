# Cold-contributor test 3 (branch pocket/cold-contributor-test-3-same-settings-ta-6ac1b7, not merged)

Same task, after the test 2 fixes. CHECK_OK on the first full check, no known list grew. Its 7 guesses are product choices (names, defaults, place in the list), not process. The one doc gap left (`app.type` appends; use `app.clear`) is now in `CONTRIBUTING.md`. Its notes, as written:

# Cold-contributor notes: settings tab "Receipt footer"

Working log of doc gaps, guesses and failures. Written as I go, per the task rules.

## Guesses (docs silent or unclear)

1. **File, section id, label, and testID prefix.**
   Needed: the exact `<Name>` in `app/screens/<Name>SettingsTab.tsx`, the section
   `id` used in `Settings.tsx` / `<Settings section="<id>">`, and the testID prefix
   for `<tab>-...`.
   Looked: `CONTRIBUTING.md:51-66` ("A settings tab": `<Name>SettingsTab.tsx`,
   `{ id: "<id>", label: "<label>" }`, `testID="<id>-section"`, testIDs `<tab>-...`).
   It gives no mapping rule from the visible tab label "Receipt footer" to the
   file name, id or testID prefix.
   Guessed: file `app/screens/ReceiptFooterSettingsTab.tsx`, id `receipt-footer`,
   nav label `Receipt footer`, root testID `receipt-footer-section`, other
   testIDs `receipt-footer-*` (e.g. `receipt-footer-text`, `receipt-footer-save`,
   `receipt-footer-status`).

2. **Placement of the tab in the sections array.**
   Needed: where next to the related section.
   Looked: `CONTRIBUTING.md:60-62` ("Place the tab next to its related section")
   and `app/screens/Settings.tsx:187-208` (sections array: `printer` "Receipt
   printer" is the related section).
   Guessed: put `{ id: "receipt-footer", label: "Receipt footer" }` directly
   after `{ id: "printer", ... }` in the sections array, and the `<If>` block
   next to the `printer` block.

3. **Initial values for the new controls.**
   Needed: default footer text, default filter, default Print footer value.
   Looked: `CONTRIBUTING.md:63-66` ("Follow a neighbouring tab for initial
   values ... local `signal` state plus a status text"), the neighbouring tabs
   (`PrivacySettingsTab.tsx:19-21`, `UpdatesSettingsTab.tsx:20-24`,
   `OrderFlowSettingsTab.tsx:24-35`). None gives initial values for a new tab,
   and the task does not name any.
   Guessed: footer text `"Thank you for your visit"`, filter `"all"`, Print
   footer `true`, status `""`.

4. **What Save does with local-only state.**
   Needed: what the primary Save button does when there is no Go call.
   Looked: `CONTRIBUTING.md:63-66` ("local `signal` state plus a status text,
   and a Go call only when the tab saves data") and neighbouring tabs.
   Guessed: Save sets the status text to `"Saved"` (cleared before each save and
   when a control changes). No Go call, no persistence.

5. **TSX test file name.**
   Needed: the `<name>` in `app/<name>.test.tsx`.
   Looked: `CONTRIBUTING.md:82-86` (`app/<name>.test.tsx`, examples
   `app/updates-tab.test.tsx`, `app/settings-tabs.test.tsx`).
   Guessed: `app/receipt-footer-tab.test.tsx`.

6. **Chip filter test selector for one specific chip.**
   Needed: how to assert which of two Chips is selected.
   Looked: `CONTRIBUTING.md:84-86` (use `id:<group> >> state:selected`, not
   `id:<chip> >> state:selected`), `app/ui/Chip.tsx` (the selected state is on
   the Chip's own view with its `testID`), `nsgotest/selector.go` (`>>` finds
   strictly inside). The docs name a "group" but no component or convention
   defines where the group testID goes for a row of chips.
   Guessed: wrap each Chip in its own unstyled `View` whose testID is
   `<tab>-filter-all-group` / `<tab>-filter-only-paid-group`, so the documented
   `id:<group> >> state:selected` selector checks that chip's own state.

7. **No Top rank in the gallery list.**
   Needed: whether the new settings tab needs `Top: n` or `MatrixOnly`.
   Looked: `CONTRIBUTING.md:68-80` ("For a full-window task screen with states
   and actions, set `Top: n`") and `app/gallery_screens.go` (settings tabs have
   `Top` 0). A settings tab is not a full-window task screen and has no matrix
   actions tied to it.
   Guessed: add `{Name: "ReceiptFooterSettingsTab"}` with no Top or MatrixOnly.

## Gate/test failures

1. **TDD red: focused TSX test before the tab existed.**
   Command: `go tool nsgo test -run 'TestTSX/receipt-footer-tab.test.tsx'` from `app/`.
   Message: `at receipt-footer-tab.test.tsx:21:15` (press `id:settings-nav-receipt-footer` failed; the
   printed tree showed the Settings nav ending at `settings-nav-updates`).
   Did the docs tell me? The task required a failing test first (TDD skill), so this red was expected;
   no doc said the test would pass before the tab existed.

2. **Focused TSX test: `app.type` appends to the field's value.**
   Message: `Error: expected "Thank you for your visitNo refunds after 30 minutes" to be "No refunds after 30 minutes"`.
   Did the docs tell me? No. Neither `CONTRIBUTING.md` nor the TSX test examples say that `app.type`
   appends instead of replacing, nor that `app.clear(selector)` exists. I found `clear` only in the
   `nsgo-tsx` type declaration `pkg/types/test.d.ts:124`. Fix: `await app.clear(...)` before `app.type(...)`.
