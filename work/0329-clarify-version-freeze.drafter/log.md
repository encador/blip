---
status: done
---
## State
Base: bd264014b4fa0a820177110e48d8aec316603683
Done: 8 red / 13 green rows unchanged; comments corrected; raw one-newline JSON check; `absent` field and assertion removed; gofmt clean.
Blocked: -
## Work
- read: work/0329-clarify-version-freeze.drafter/job.md
- read: work/0329-clarify-version-freeze.drafter/log.md
- read: internal/cli/cli_test.go (TestVersionAfterCommandWordIsAnUnknownFlag, neighbouring helpers decodeErr/runCLI, TestSubcommandVersionIsInvalidFlag)
- read: go.mod
- changed: internal/cli/cli_test.go - corrected the two comments that claimed help wins over a post-word --version (doc comment + help-rows comment: help wins over a bad --url, the successful help/version pairing is top-level, a post-word --version stays invalid_flag even after --help); replaced the TrimSpace/Count JSON check in wantJSONError with a raw `strings.CutSuffix(raw, "\n")` check (one non-empty line, no other newline, so blank lines are not trimmed away); removed the `absent` struct field, its case value and its assertion loop (names:["--version"] already distinguishes the URL error)
- ran: `go test ./internal/cli -run TestVersionAfterCommandWordIsAnUnknownFlag -count=1 -v` -> 8 FAIL / 13 PASS, same rows as before the edit:
  red: instance --version; instance --version up; instance --version down; instance typo --version; typo --version; typo --url=garbage --version; instance --help --version up; typo --version=false
  green: search --version; read --version; doctor --version; instance up --version; instance down --version; typo -- --version; --version; --url=garbage --version; --help --version; instance --url=garbage --help up; instance typo --url=garbage --help; --url=garbage typo --url=http://ok.example; --url=http://ok.example instance --url=garbage up
- ran: `gofmt -l .` -> no output (clean)
- ran: `go build ./...` -> ok; `go vet ./...` -> no output
- ran: `go build -o /tmp/0329-blip . && /tmp/0329-blip search --version` -> exit 2, stderr 70 bytes ending `}}\n` with no leading blank line (raw one-line check measures what it claims)
- ran: `go test ./... -count=1` -> internal/cli FAIL; other packages ok. cli failures: TestVersionAfterCommandWordIsAnUnknownFlag (this table, by design) plus pre-existing base reds TestHelpUntouchedRegionsStayByteForByte, TestReadHelpContent, TestInstanceSubcommandWithGlobalsBeforeWord, TestInstanceBranchLocks — untouched by this draft, all fail on version-registration behaviour that predates it.
