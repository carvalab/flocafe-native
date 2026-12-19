# Draft issue for nsgo-dev/setup-nsgo (not sent)

**Title:** Fails in a container job: `resolve.sh: No such file or directory`

**Body:**

`setup-nsgo@v1` (c010c60) fails when the job runs in a container. We hit it in a job that runs in your own CI image (`ghcr.io/nsgo-dev/ci-linux`):

```
bash "/home/runner/work/_actions/nsgo-dev/setup-nsgo/v1/scripts/resolve.sh"
bash: /home/runner/work/_actions/nsgo-dev/setup-nsgo/v1/scripts/resolve.sh: No such file or directory
##[error]Process completed with exit code 127.
```

Run: https://github.com/carvalab/flocafe-native/actions/runs/50494639771 (job `gallery-linux`). The same step works on the plain `ubuntu-latest`, `macos-latest` and `windows-latest` jobs of that run.

`action.yml` builds every script path from `${{ github.action_path }}` (lines 67, 78, 103, 117, 127, 137, 151, 156). In a container job that expression holds the host path, while the action is mounted at `/__w/_actions/...` (actions/runner#716). The `GITHUB_ACTION_PATH` environment variable has the container path, so this works in both cases:

```yaml
run: bash "$GITHUB_ACTION_PATH/scripts/resolve.sh"
```

and on Windows `& "$env:GITHUB_ACTION_PATH\scripts\resolve.ps1"`.

Not checked: whether the install step then works in the container (it may need `curl` or `tar` in the image).
