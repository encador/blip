---
status: done
---
## State
Done: all three review-0025 failures fixed and the flagged comment reworded.
`go test ./internal/cli/ -count=1` and `go test ./... -count=1` are fully
green (43 top-level cases in internal/cli: 19 search + 24 M1, all subtests
passing; 31 top-level cases in internal/search), `go build ./...`,
`go vet ./...` ok, `gofmt -l .` empty.
Blocked: -
## Work
- read: work/0026-fix-review-0025.worker/job.md - the task.
- read: internal/cli/cli.go - dispatch and the pre-dispatch top-level --url
  validation that had to move.
- read: internal/cli/search.go - search flagset, its own --url precedence
  block and the misleading "wins" comment the review flagged.
- read: internal/cli/search_test.go - the three failing cases
  (TestGlobalsAfterCommandWord, TestHelpWinsOverURLValidation,
  TestExternalBangNoLocation) and the green search cases that must not move.
- read: internal/cli/cli_test.go, internal/cli/config_test.go - the M1 pins
  (help-over-version, --url shapes, bad --url also for read, doctor exit 4).
- read: internal/search/search.go - the 3xx `KindExternalBang` branch.
- ran: `go test ./... -count=1` before any change -> 6 failures in
  internal/cli (the 5 TestGlobalsAfterCommandWord subtests, the second half of
  TestHelpWinsOverURLValidation, TestExternalBangNoLocation with
  "external bang redirect (status 0) not followed").
- changed: internal/cli/cli.go - moved the top-level --url validation out of
  the pre-dispatch path into the branch that owns the decision, so
  `--url=garbage search --help` is not validated before search parses its own
  `--help`; kept M1's order (url error before `no command given` /
  `unknown_command`) for the paths that have no flagset of their own. Added
  runStubCommand: `read`, `doctor` and `instance up|down` now parse their
  post-word arguments with a globals-only interspersed pflag FlagSet (--url,
  --help, --version), so M1's semantics are back after the command word:
  help -> usage exit 0, version -> version lines exit 0, unknown flag -> exit
  2 invalid_flag, changed --url validated by usableHTTPURL, then M1's flow
  (doctor resolves first via requireInstance -> exit 4 no_url when
  unconfigured, then the stub). Added checkURLFlag (shared validation +
  error) and writeVersion (the one --version payload) so the three sites
  cannot drift.
- changed: internal/cli/search.go - reused checkURLFlag/writeVersion and
  rewrote the flagged comment: a passed --url is validated in either
  position, a bad one in either position is exit 2 invalid_flag; only the
  value precedence (post-word replaces pre-word) is search-specific. The
  `internal/build` import went with the moved version lines. No behaviour
  change in this file: help/version were already checked before the --url
  validation here.
- changed: internal/search/search.go - one additive field on the 3xx branch:
  `Status: resp.StatusCode`, so a 302 without Location reports
  "external bang redirect (status 302) not followed". Nothing else in that
  branch or file touched.
- note: internal/search/search.go's `Error` doc comment still says "Status is
  set for KindHTTPError". That sentence is now incomplete (Status is also set
  for KindExternalBang), but the job allowed exactly one additive line in
  this file, so I left the comment alone rather than widen the diff. Flagging
  it for the architect rather than deciding.
- ran: `go build ./... && go vet ./...` -> ok, `gofmt -l .` -> no output.
- ran: `go test ./internal/cli/ -count=1 -run
  'TestGlobalsAfterCommandWord|TestHelpWinsOverURLValidation|TestExternalBangNoLocation' -v`
  -> all three PASS (5/5 subtests).
- ran: `go test ./internal/cli/ -count=1` -> ok (43 top-level cases, 57
  with subtests).
- ran: `go test ./internal/search/ -count=1 -v | grep -c '^=== RUN Test'`
  -> 31 top-level cases, all pass.
- ran: `go test ./... -count=1` -> all ok (cli, config, egress, search,
  state); no FAIL lines.
