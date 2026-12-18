# History audit before public export

Date: 2026-12-18. Audit worker branch based on `4092377`. At that point the
repository had 379 commits, one author (`Pablo Carvajal
<vivacarvajalito@gmail.com>`), 67 branches, 0 tags; the shared `.git` directory
was 246 MB. After the updater merge (`mvp-analysis`, up to `c52c35e`) HEAD has
392 commits and `.git` is 247 MB; row 15 covers the one new gitleaks finding
from that merge.

The export does not copy this history. `scripts/export-public.sh <ref> <out>`
builds a new repository with new commits from the tree at `<ref>`, minus the
paths under "Leave out of the export". The findings below are fixed in the
exported tree by scrubbing, or removed by that path filter.

## Tools

| Tool | Version | Command |
|---|---|---|
| gitleaks | v8.30.1 (`github.com/zricethezav/gitleaks/v8`) | `gitleaks git --config .gitleaks.toml --log-opts="--all" .` |
| trufflehog | v3.100.2 (`github.com/trufflesecurity/trufflehog/v3`, built from source; the module has `replace` directives so `go install` refuses it) | `trufflehog git file://<repo> --no-update --json --results=verified,unknown` |
| git-sizer | v1.6.0 | `git-sizer --verbose` |
| blob scan | Python script over `git rev-list --objects --all` and `git cat-file` | emails, home paths, private IPs, `phc_`, tokens, keys, `.db` and files over 1 MB |

## Results

- **gitleaks, all history:** on the base branch, 3 findings, all
  `generic-api-key`, all test fixtures. After the updater merge a fourth
  finding appears on the public update verification key (row 15). With
  `.gitleaks.toml` (shared by local runs and CI) gitleaks exits 0 and
  reports no leaks; the final scan of this branch scanned 302 commits.
- **trufflehog, all history:** 27,753 chunks, 331 MB, 0 verified secrets, 0
  unverified secrets, exit 0.
- **Blob content scan:** 1,776 text blobs under 2 MB checked (larger blobs are
  binaries and were size-checked only). No `phc_` PostHog key, no private key,
  no `ghp_`/`AKIA`/`sk-` token in any tracked blob or commit. Every email found is a demo, example or test
  address (`@demo.local`, `@example.com`, `@test.local`, `@flo.local`,
  `@b.co`, `@x.local`).
- **git-sizer:** 379 commits, 131 KiB of commits, 1.49 k trees (1.04 MiB),
  1.78 k blobs (257 MiB). Maximum blob size 79.3 MiB. Biggest checkout
  87.8 MiB. The size comes from a compiled binary and a test DB in history.

## Findings and decisions

| # | Finding | Where (commit, path) | Decision | What to do |
|---:|---|---|---|---|
| 1 | Compiled `day-diff-write` binary, 83 MB, committed 3 times (blobs `d39eaacc`, `b2c0c333`, `1505e38d`, 79.3 MiB each) | Added `ff59a9e`, changed `8e6bce7` and `3c3582e`, removed `1f52892` (2026-12-18); path `app/day-diff-write` | Leave out of the export | Not in the current tree (`1f52892` deleted it; the Go source is in `app/scripts/day-diff-write/`). The export starts from a clean tree, so the binary never enters the new history. |
| 2 | FloCafe demo DB fixture, 1.5 MB (`44ca5583`) | Added `9249dea` and `46a5a1d`, replaced by `1385c94` (2026-12-16 to 2026-12-18); path `app/testdata/fixtures/flo-v161.db` | Leave out of the export | File is already gone from the current tree. `*.db` is ignored; the export tool also excludes `*.db`. |
| 3 | 24 raw PostHog CSV exports and 2 scc CSVs (26 CSV files) in `docs/data/` | Added `b1c6449`, `3bb11df`, `5d94696`, `578e6a2`, `ec06587` (2026-12-16) | Leave out of the export | Excluded path `docs/data/*.csv`. Aggregate numbers already quoted in prose in `docs/usage.md`, `docs/contract.md` and others stay. The 4 scc text/tsv files stay (code-size counts, not PostHog). |
| 4 | Local home directory paths (`/home/<user>`) in 15 files (bench results, docs, one script) and in 15 commits | Introduced `d39a417` (2026-12-16), last changed `1f52892` (2026-12-18); e.g. `bench/results/*.json`, `docs/morning-report.md`, `docs/soak.md`, `docs/e2e/backoffice.md`, `app/scripts/golden-cash-sessions-1y.sh` | Scrub | Replaced with neutral forms (`<repo>`, `<worktree>`, `$FLOCAFE_DIR`, `~/flocafe-bench`, `~/Downloads`) in this tree. The old history keeps them; the export gets the scrubbed tree only. |
| 5 | Personal checkout paths `~/Work/FloCafe`, `~/Work/nsgo`, `~/Work/nsgo-tsx` in scripts, tests, docs | Several commits from `0ce6b2f` (2026-12-16) to `9c98c4b` / `1f52892` (2026-12-18) | Scrub | Scripts read `FLOCAFE_DIR` with default `../FloCafe` next to the repo. Docs say `FLOCAFE_DIR`. |
| 6 | Private LAN addresses from the 192.168.0.0/16 range in tests, fixtures, goldens, docs and one placeholder | Added `1763a5d` and `0174520` (2026-12-17); paths `app/testdata/kot-fixture.json`, `app/testdata/golden-kot.json`, `app/scripts/golden-kot-from-flocafe.ts`, `app/stations/stations_test.go`, `app/kds.test.tsx`, `app/screens/Settings.tsx`, `app/screens/Role.tsx`, `lan/host/host_test.go`, `printer/README.md`, `docs/hardware-check.md` | Scrub | Replaced with RFC 5737 documentation addresses `192.0.2.x` in the tree, fixtures and goldens together. The prefix check in `app/hub/access.go:114` stays: it is product logic for private ranges. |
| 7 | gitleaks `generic-api-key` on `roundtrip-pay-1` and `roundtrip-exp-1` | `app/scripts/flocafe-inventory-expenses-reader.ts` (`2420dea7`, `982295ac`) | Keep, allowlisted | Not secrets: HTTP `Idempotency-Key` headers in a test script. `.gitleaks.toml` allowlists the exact values. |
| 8 | gitleaks `generic-api-key` on `bench-pass-123` | `seed/check-api.ts:52` (`48fa1451`) | Keep, allowlisted | Not a secret: the documented bench login password for the generated 1-year test DB (`seed/README.md`). `.gitleaks.toml` allowlists the exact value. |
| 9 | Commit author email `vivacarvajalito@gmail.com` in all commits | All commits | Keep | Owner decision: public commits keep the author `Pablo Carvajal <vivacarvajalito@gmail.com>`. |
| 10 | Test, demo and example emails | Many test files and fixtures | Keep | Fake addresses only (`owner@demo.local`, `priya@example.com`, `asha@example.com` and others). No real address. |
| 11 | Test network-namespace and Docker bridge addresses | `lan/netns-test.sh`, `docs/lan.md` | Keep | Fake addresses for a Linux network namespace test and a Docker bridge example. Not the owner's network. |
| 12 | `docs/img/*.png` screenshots (43 files, each under 120 KB) | Commits from 2026-12-16 to 2026-12-18 | Keep | Screenshots of the app with the FloCafe demo store (`Demo Cafe`). Not opened one by one for this audit; checked by file size and path only. |
| 13 | Golden files and fixtures generated from the FloCafe demo DB | `app/testdata/*.json`, `app/flows/testdata/*.json` | Keep | Demo data only (menu items, demo customer names, fake phones). They hold no real store data. |
| 14 | Update signing key | `app/updates`, docs | Keep | Owner fact: the update key is a test key only; no real key exists. |
| 15 | gitleaks `generic-api-key` on the updates verification key | `app/nsgo.yaml:45` (merge of `mvp-analysis`, updater slice `386dc3a`) | Keep, allowlisted | Public Ed25519 verification key placeholder from `nsgo keygen`; the secret was not saved (`docs/intent/updates.md:33`). Owner fact: the update key is a test key only. `.gitleaks.toml` allowlists the exact value. |
| 16 | The local FloCafe `flo.db` (the copy source for `app/scripts/copy-db.sh`) holds FloCafe cloud device keys and a JWT secret from local use | Not in git: `git log --all -- '*.db'` shows only the old `flo-v161.db` fixture; `*.db` is ignored; the copy lands at `app/testdata/flo.db` | Keep out, never commit | The export excludes `*.db`. Never commit `flo.db` or `app/testdata/flo.db`; keep the FloCafe checkout read-only and do not post its database. |

## Not found

- No PostHog project key (`phc_...`) in any blob or commit message.
- No cloud, WhatsApp, Google or Dropbox credential.
- No private key, no `ghp_`/`github_pat_`/`AKIA`/`sk-` token.
- No `/Users/` or `C:\Users\` path.
- No LAN address outside the private test ranges listed in rows 6 and 11.
- No commit message with a local path, IP address or email.

## Export rules

`scripts/export-public.sh <source-ref> <out-dir>` excludes:

- `docs/data/*.csv` (raw PostHog and scc CSV exports)
- `*.db`, `*.db-wal`, `*.db-shm` (demo DB copies and fixtures)
- `app/day-diff-write` (an old compiled binary path; the Go source in
  `app/scripts/day-diff-write/` stays)
- `.git` (a new repository is made)

The script runs `gitleaks git --config .gitleaks.toml --log-opts="--all"` on
the new repository and fails on any finding.
