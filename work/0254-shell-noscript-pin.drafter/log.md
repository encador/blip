---
status: done
---
## State
Base: e3dc811325e01cc897012d4c299fb0ef504be8e9
Done: pinned the unscripted 20-plain-rune placeholder case in internal/cli/read_test.go; measured fixture through the real pipeline; full gate green.
Blocked: -
## Work
- read: work/0254-shell-noscript-pin.drafter/job.md
- read: work/0253-shell-message-fix-review.reviewer/log.md
- read: internal/cli/read_test.go (lines 1-460: readPage/runCLI/decodeReadArray helpers and all needs_js cases)
- read: internal/cli/cli_test.go (lines 1-40: runCLI, decodeErr)
- read: internal/read/extract.go (lines 100-200: body thresholds and the placeholder-shell branch)
- changed: internal/cli/read_test.go - added TestReadNeedsJSPlaceholderNoScriptReturns after TestReadNeedsJSPlaceholderShellStaysError: the same "Waiting for the app." article with no script tag anywhere -> exit 0, needs_js false, content carries the placeholder, chars 21, no error key, empty stderr.
- ran: go run . read --allow-private http://127.0.0.1:8754/wait.html (fixture served by python3 http.server from /tmp/0254/www) -> exit 0, one entry, `"needs_js":false`, `"chars":21`, `"content":"Waiting for the app.\n"`, title "Wait", no error key.
- ran: go run . read --allow-private http://127.0.0.1:8754/waitscript.html (the same body plus `<script src="/app.js">`) -> exit 3, `{"error":{"code":"needs_js","message":"the page has almost no text; its content is likely built by scripts"}}` — confirms the A/B: the shell error keys on the script src alone.
- ran: go test ./internal/cli -run 'TestReadNeedsJSPlaceholder|TestReadInlineScript|TestReadNeedsJS' -count=1 -v -> PASS, 11 cases, including the new pin.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all green, no gofmt hits, exit 0 (internal/instance 14.1s, cli 0.173s).

## Measured fixture
`<!doctype html><html><head><meta charset="utf-8"><title>Wait</title></head>
<body><article><p>Waiting for the app.</p></article></body></html>`
Real pipeline output: exit 0; content `Waiting for the app.\n`; chars 21; needs_js false; no error. Matches the 0253 case line (exit 0, needs_js false, content "Waiting for the app."); no blocked case.
