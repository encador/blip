---
status: done
---
## State
Range: 0036 patch at /tmp/0036/diff.patch (one file, internal/cli/cli.go, hunk @@ -74,7 +74,10 @@)
Blocked: -
## Work
- read: /tmp/0036/diff.patch
- read: internal/cli/cli.go
## Findings
- internal/cli/cli.go:80 - the fallback drops the caller's `message` and prints the fixed text "blip internal: error rendering failed"; the removed line printed `message`. The branch is unreachable (errorPayload/errorBody hold two strings, so json.Marshal cannot fail), so no live output changes, but the message content of that branch changed and the patch does not say so.
- internal/cli/cli.go:80 - `%q` yields valid JSON only while `code` is printable ASCII without quotes or backslashes. The comment's invariant ("the code is one of the constants above") is enforced by convention: failAs takes any string, and the current callers (fail, checkURLFlag, requireInstance, notImplemented) pass constants. Latent, not reachable today.
## Uncovered
- failAs(w, 2, codeUsage, "bad \xff byte") -> json.Marshal replaces the invalid UTF-8 with U+FFFD and succeeds; expected output is one JSON line from the payload branch, not the fallback. Shows the fallback is reached by no input, so its output can only be checked by reading.
- Point 2 "no test touched": the patch names no test file, and the job names no test, so I cannot check which tests exercise the reachable messages. The patch alone shows no test file changed.
