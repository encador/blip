---
status: done
---
## State
Done: `--url` validation in `internal/cli/cli.go` now keys off flag presence and requires a parseable http(s) URL with a non-empty host; both frozen cases pass and the whole suite is green.
Blocked: -
## Work
- read: work/0006-fix-url-validation.worker/job.md - the task.
- read: internal/cli/cli.go - current validation and flag handling.
- read: internal/cli/config_test.go - the two frozen cases and neighbours.
- read: internal/cli/cli_test.go - beyond `## Read`: needed to check that tightening validation (e.g. empty `--url`, host requirement) does not regress task 1's flag cases such as `TestGlobalFlagBeforeCommandAndBareInstance` (`--url=http://x`, host `x`, must stay valid).
- read: `ls work/` and `grep -rn "hasHTTPScheme\|invalid --url"` over the tree - beyond `## Read`: to confirm there is no other caller or copy of the validation helper outside `internal/cli`.
- changed: internal/cli/cli.go - validation gate is now `fs.Changed("url") && !usableHTTPURL(*url)`, so an explicitly passed empty `--url=` is invalid instead of falling through to env/state, while an absent flag is still unvalidated and resolves from env/state.
- changed: internal/cli/cli.go - replaced `hasHTTPScheme` with `usableHTTPURL`, which additionally requires a non-empty host, so `http://`, `http:`, `https:x` and `garbage` are rejected. Hint text, error code `invalid_flag` and exit 2 are unchanged; validation stays global, before command dispatch, and env/state sources remain unvalidated.
- ran: `go build ./...` -> clean (BUILD_OK, no output)
- ran: `go test ./...` -> ok github.com/encador/blip/internal/cli, ok .../internal/config, ok .../internal/state (build + no-test-files lines for the root and internal/build)
- ran: `go test ./internal/cli/ -run 'TestURLFlagWithoutHostIsInvalidFlag|TestEmptyURLFlagIsInvalidFlag|TestBadURLFlagBeatsEnv|TestGlobalFlagBeforeCommandAndBareInstance' -v -count=1` -> all four PASS
- ran: `go test ./... -count=1` -> ok internal/cli, internal/config, internal/state (whole suite, no regressions)
