---
status: done
---
## State
Base: 7f9c409a79ef199a83e64279a0ee9d93051dc979
Done: all three review edges added to TestVersionAfterCommandWordIsAnUnknownFlag as rows 22-24, reusing wantJSONError/wantHelp; 24/24 rows green, gofmt clean.
Blocked: -
## Work
- read: work/0332-pin-cli-review-edges.drafter/job.md
- read: work/0332-pin-cli-review-edges.drafter/log.md
- read: internal/cli/cli_test.go
- read: internal/cli/cli.go
- read: internal/cli/search_test.go (isolate helper)
- changed: internal/cli/cli_test.go - appended the three green review-edge rows (typo --help --version; instance -- --version; instance --help up --version) to the existing argument table and reworded the freeze comment to say the first eight failed at the original base, not today's candidate.
- ran: go build -o /tmp/0327/blip . -> BUILD_OK (fixture lint through the real built CLI, isolated env: BLIP_SEARXNG_URL=, SEARXNG_URL=, XDG_STATE_HOME=/tmp/0327/state)
  - lint: `typo --help --version` -> exit 2, stdout empty, stderr `{"error":{"code":"invalid_flag","message":"unknown flag: --version"}}` (single line, names --version)
  - lint: `instance -- --version` -> exit 2, stdout empty, stderr `{"error":{"code":"unknown_command","message":"unknown command \"instance --version\": run 'blip --help'"}}` (names `instance --version` and `blip --help`)
  - lint: `instance --help up --version` -> exit 0, stderr empty, stdout 835 bytes byte-identical (cmp) to `instance --help`
- ran: go test ./internal/cli/ -run TestVersionAfterCommandWordIsAnUnknownFlag -count=1 -v -> PASS, 24/24 subtests (21 original + 3 new), baseline green per case
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean build/vet/gofmt, all packages ok
