---
status: done
---
## State
Base: 7cfe994cf21275cedb1c936ea92b92335de0de1f
Done: the shell branch's `needs_js` message is hedged to "the page has almost no text; its content is likely built by scripts"; the empty branch keeps the unhedged wording; the frozen pin `TestExtractNeedsJSShellMessageHedged` passes, its unhedged sibling still passes, and the full gate is green.
Blocked: -
## Work
- read: work/0252-shell-message-fix.writer/job.md — the task and its files list
- read: work/0252-shell-message-fix.writer/log.md — the stamped header, left as opened
- read: work/0251-needs-js-review-pins.drafter/log.md — the frozen pin's own measurement: both threshold branches returned the unhedged string today, and the shell fixture's clean twin measures 20 plain runes
- read: internal/read/extract.go — the threshold block's two message sites (line 135 empty branch, line 141 shell branch) and the comment above them
- read: work/0221-m9-bounded-truths.architect/job.md — task 4, the contract ("The message never claims script-built text for a body blip actually extracted")
- read: internal/read/extract_test.go — grep around the two pins only, to confirm which branch each one asserts (`Hedged` scripted "Waiting for the app." shell vs `EmptyMessageUnhedged` empty article); no other part of the file needed
- changed: internal/read/extract.go — shell branch message at line 141 hedged with "likely", plus the two-line comment saying why (a body was extracted, so only the empty branch states it as fact); the empty branch at line 135 and `extractionFailure` at line 685 are untouched
- ran: go test ./internal/read -run 'TestExtractNeedsJSShellMessageHedged|TestExtractNeedsJSShellEmptyMessageUnhedged' -count=1 -v -> PASS both pins (hedged and unhedged)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build clean, vet silent, gofmt no hits, every package ok (cli, config, egress, instance, read, runtime, search, state)

`extractionFailure` (line 685) also carries the unhedged string, but it is
outside `buildExtraction`'s threshold block and the job scopes the change to
the shell branch there, so it was left alone; no pin in the job's read list
asserts it.
