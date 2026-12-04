---
status: done
---
## State
Range: 9f8d1209bb39416f3d6b8fbc48226a43ea6ce115..19b83006c6adf51f6da18fd3da5ac900ba525a70
Blocked: no shell, so the acceptance gate was not run; build, vet and gofmt were judged by reading only. work/0287-agent-help.architect/job.md was not opened, since the reviewer boundary excludes the task job that produced the diff; the contract was judged from the frozen pins in the test files and the "Why" summary in job.md.
## Work
- read: /tmp/0291/diff.patch
- read: work/0291-help-surface-review.reviewer/job.md
- read: work/0291-help-surface-review.reviewer/log.md
- read: internal/cli/cli.go
- read: internal/cli/search.go
- read: internal/cli/instance.go
- read: internal/cli/doctor.go
- read: internal/cli/read.go
- read: internal/cli/help.go (new file, read through the patch; working tree not opened)
- read: internal/cli/cli_test.go
- read: internal/cli/search_test.go (lines 1-60, 550-1100; other hunks grepped)
- read: internal/cli/read_test.go (lines 640-760; other hunks grepped)
- read: internal/cli/doctor_test.go (lines 1-1329; rest grepped)
- read: internal/cli/instance_test.go
## Findings
- internal/cli/cli.go:149-162 - `blip instance --url garbage up --help` (and `down`) exits 2 invalid_flag with no help: the pre-word parse is SetInterspersed(false), stops at `up`, so preHelp never sees the post-word --help, and checkURLFlag (:162) fails first; breaks "help wins over a bad --url at every level" (cases 6/11), which the sweep misses because it only prefixes `--url garbage` before whole spellings. Ordering is pre-existing; the patch edits this branch and leaves it.
## Uncovered
- `search --help --version` and `read --help --version`: pflag rejects the removed --version before the help check, so the outcome is exit 2 invalid_flag with stdout empty and no help text (pre-patch printed help). No test pins which wins.
- `instance down --image x --help`: exit 2 invalid_flag, stdout empty, although `instance down --help` prints the merged section that lists `--image`; the advertised flag is refused by down and no test pins the pair.
- `blip --url garbage` (no command): exit 2 invalid_flag naming the URL, not code usage and not the "run 'blip --help'" message; TestBareBlip covers only the no-URL case.
- `frobnicate --url=garbage --help`: expected exit 0 with the complete document on stdout and empty stderr; pinned only for --version after an unknown word, not for --help.
- `instance up --url garbage --help`: expected exit 0 with the instance section (post-word help beats a bad URL on up's own flagset); the sweep covers only URL-before-spelling forms.
