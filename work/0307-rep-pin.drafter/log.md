---
status: done
---
## State
Base: d66d0a01900fbd9ca37a161993122f90cdbc4c3b
Done: the representative CLI pin is added and green; full suite and gate green; tree left uncommitted (drafter role forbids git)
Blocked: -
## Work
- read: work/0307-rep-pin.drafter/job.md
- read: work/0307-rep-pin.drafter/log.md (opened at working)
- read: internal/cli/read_test.go (lines 1-400, 401-800, 1980-2053)
- read: internal/cli/cli_test.go (lines 1-60: runCLI, decodeErr, single-line stderr idiom)
- read: work/0306-review-fix-slice.reviewer/log.md (## Uncovered #1)
- grep: internal/cli helpers, http_error emitters, 404 fixtures, single-line stderr idiom
- grep: internal/cli/read.go exit mapping, internal/cli/help.go exit-5 row, internal/read/fetch_test.go 404 pins

- changed: internal/cli/read_test.go - added readPageStatus helper (httptest, explicit status, existing fixture idiom) and TestReadHTTPErrorExitFive (404 short text/html -> exit 5, error.code http_error, stdout empty), with 0306-review provenance comment

- ran: go build -o /tmp/0307-rep-pin/blip . && python3 404 fixture server && ./blip read --allow-private http://127.0.0.1:<port>/missing
  -> exit=5; stdout=[] ; stderr=[{"error":{"code":"http_error","message":"http://127.0.0.1:54217/missing: status 404"}}] (fixture lint: exit 5, http_error, empty stdout all measured)
- ran: gofmt -l internal/cli/read_test.go -> no output
- ran: go test ./internal/cli -run TestReadHTTPErrorExitFive -count=1 -v -> PASS
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all packages ok; vet clean; gofmt no hits (gate green)

## Not done here
- Commit: drafter role forbids git ("No git, at all"); the runner commits with subject
  `0307 rep-pin: ...` and body `Log: work/0307-rep-pin.drafter/log.md` on
  task/0300-help-truths.
