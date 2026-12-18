# Publish steps and checks

The public repository is `carvalab/flocafe-native`. The repository is public
from the first push, so every check runs before that push and again after it.

## Before the push

1. Run the merge check from the worktree root. It must print `CHECK_OK`.
2. Build the export in a clean directory and keep the output:

   ```sh
   bash scripts/export-public.sh HEAD /tmp/flocafe-native-dry
   ```

   The script makes a new repository, 15 to 25 commits, and fails on any
   gitleaks finding. It prints `git log --oneline`, `du -sh .git` and the
   gitleaks result.

3. Check the file cap, the largest blob and the gitleaks scan result on the
   new repository. `du -sh .git` must be under 20 MB and `git-sizer` must
   report no blob over 1 MB.

4. Push the exported `main` branch to the new public repository. Never push
   this development repository.

## After the push: scan a fresh clone

Run this one command on a fresh clone of the public repository. It scans the
full history with the same config and the same gitleaks version as CI
(v8.30.1):

```sh
git clone https://github.com/carvalab/flocafe-native /tmp/flocafe-native-clone &&
cd /tmp/flocafe-native-clone &&
gitleaks git --config .gitleaks.toml --log-opts="--all" --no-banner .
```

Exit code 0 with `no leaks found` is the pass. Install gitleaks v8.30.1 with
`GOBIN=$HOME/go/bin go install github.com/zricethezav/gitleaks/v8@v8.30.1`
or from the GitHub release archive.

## CI

`.github/workflows/ci.yml` runs on every push and pull request:

- `gitleaks` job: checks out with `fetch-depth: 0`, downloads the pinned
  gitleaks v8.30.1 release binary, checks its SHA-256, and runs
  `gitleaks git --config .gitleaks.toml --log-opts="--all"`.
- `testdb` job on ubuntu: clones `FreeOpenSourcePOS/FloCafe` at `d38df0e8`
  into `FLOCAFE_DIR`, runs `npm ci`, builds the v162 test DB with FloCafe's own
  `initDatabase` and demo seed, runs `app/scripts/copy-db.sh`, and uploads
  `app/testdata/flo.db` as the `flo-db` artifact.
- `build` job on ubuntu, windows and macos: downloads `flo-db` (the Go tests
  read it), then sets up Go from `app/go.mod`, and runs `CGO_ENABLED=0 go vet`,
  `CGO_ENABLED=0 go test`, `go tool nsgo check` and `go tool nsgo test`.
- `oracle` job on ubuntu: downloads `flo-db`, clones FloCafe at `d38df0e8`
  and runs `npm ci`, then runs the oracle scripts and `day-diff.sh`, and checks
  the README generated blocks.
