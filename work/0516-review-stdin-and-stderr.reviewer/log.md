---
status: done
---
## State
Range: 35185408c90b57fb4a31e36d9b56aff2df801005..79433419aeae2b2c32c342f065d9168f6b710bde
Blocked: -
## Work
- read: /tmp/0512/pi-reviewer-0516-2byt0y2q/diff.patch
- read: main.go (review head)
- read: internal/cli/cli.go (review head)
- read: internal/cli/read.go (review head)
- read: internal/cli/search.go (review head)
- read: internal/cli/read_test.go (review head, lines 1-1418 of 3977; TestCLIStdinCancellation and the view/proxy pins were in range)
- read: internal/cli/search_test.go (review head)
- read: work/0516-review-stdin-and-stderr.reviewer/log.md (the stamped log)
- limitation: the readCappedStdin ordering, goroutine send ownership (buffered chan of 1, sends never block), and the named-return/shadowing are judged from the diff and cli.go; no race detector or run was available to me.
- limitation: the 150 ms mixed-case HTTP wait and the Go-log line in the loopback 304 cases. The patch touches no fetch code; only the log silencing in main.go is in the diff. Whether the 150 ms wait is removed is not evidenced by the patch or the read files (fetch code not in the read list). Judged only as far as log silencing goes.
- limitation: whether any internal package calls log.Fatal/log.Print to stderr (now silenced in main) is outside the read list; not judged.
- limitation: process-entry signals before signal.NotifyContext are judged from main.go alone; Go runtime startup behaviour before main was not consulted.
## Findings
- main.go:15-16 - signal.NotifyContext is installed after the process starts; a SIGINT/SIGTERM delivered before it runs takes Go's default action (process ends by signal, no stderr JSON, not exit 2), so the "SIGINT/SIGTERM at process entry -> exit 2, one invalid_flag line" contract is not met in that window. The diff does not narrow or close this window.
## Uncovered
- material: process-level run of `read` (or `search`) with a SIGINT/SIGTERM at entry, expecting exit 2, empty stdout, exactly one invalid_flag JSON line naming stdin; no test runs main or sends a signal, and TestCLIStdinCancellation only cancels a context in-process.
- material: process-level `read` of a loopback persistent HTTP/1.1 304 with an illegal redir body: expect exit 5, one http_error JSON line, empty stdout, and no Go log line on stderr. In-process tests cannot observe the log.SetOutput change in main.go, so a regression that restores the unsolicited Go line escapes every named test.
- material: process-level `read` with two URLs, the first a 304 as above and the second a success: expect exit 0, ordered stdout array, empty stderr; the log silencing is the only diff change on this path and no named test covers it.
- optional: in-process `read -` with stdin already carrying a finite list and EOF, with the context cancelled before the call, and an origin counter: expect exit 2 interrupted (or the list, if the read completes first) and zero origin hits; pins the documented scheduler-dependent ordering without asserting one winner.
