---
status: done
---
## State
Range: c125d82..90d921b
Blocked: -
Verdict: frozen cases in internal/cli/read_test.go are satisfied by the patch; the boundary (readNamedURLs, the M3 URL trim, runRead ordering, the M3 and view-plumbing pins) is untouched. The diff touches only readView.
## Work
- read: /tmp/0089/diff.patch
- read: internal/cli/read.go
- read: internal/cli/read_test.go
## Findings
- none
## Uncovered
- `--for "   "` with a dead loopback target and `--allow-private` -> exit 2, invalid_flag, stdout empty; no existing test pins that the --for refusal precedes the fetch (TestReadSectionRefusalBeforeFetch covers --section only).
- `--for "   " --links` (or `--for "" --outline`) -> exit 2 with the "cannot be combined" message naming --for and --links; exclusion-wins is pinned only for --section.
- `--for "  service  "` on the readBodyPage -> exit 0, one section with id service, content prefixed "## Service"; the trimmed --for value on the selection path is never exercised (only the blank refusal is).
- `--section "  "` without --allow-private on a loopback page -> exit 2, error code invalid_flag (not blocked_target); the blank-value refusal is never pinned against the guard, only the valid-section case (TestReadViewDoesNotBypassGuard).
- `--for "   "` with two URLs (good, dead) -> exit 2, empty stdout, nothing fetched; the multi-URL blank refusal is pinned only for positional URLs and --section.
