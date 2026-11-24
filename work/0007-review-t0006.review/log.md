---
status: done
---
## State
Range: 08d008b..b59f898
Blocked: -
## Work
- read: work/0007-review-t0006.review/job.md
- read: /tmp/0006/diff.patch
- read: internal/cli/config_test.go
- read: internal/cli/cli.go
## Findings
- internal/cli/cli.go:201 - `u.Host != ""` accepts `http://:8080` (Host is ":8080", Hostname() is ""), so a port-only URL passes validation as "can name an instance" and reaches requireInstance/notImplemented instead of exit 2 invalid_flag, contradicting the hunk's own comment.
- internal/cli/cli.go:193 - `hasHTTPScheme` is deleted; the patch shows no other reference, but callers outside cli.go are not in the patch or named files, so a remaining caller would break the build. Unverifiable from what I was given.
## Uncovered
- `--url=http://:8080 search x`: expected exit 2 invalid_flag; with this patch it passes validation and exits 2 not_implemented (requires Hostname(), not Host).
- `--url=https:///search x` (empty host, path only): expected exit 2 invalid_flag; no test pins the empty-host path beyond `http://`.
- `--url=garbage --version` (and `--help`): help/version return exit 0 before validation runs; no test pins that a bad --url is ignored there.
- `--url=garbage read x`: validation runs before dispatch, so exit 2 invalid_flag even though `read` never resolves a URL; untested against the "read is direct egress" comment.
- `--url=http://[::1 search x`: url.Parse error path; expected exit 2 invalid_flag with a single-line JSON error; untested.
