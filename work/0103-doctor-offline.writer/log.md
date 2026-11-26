---
status: done
---
## State
Base: fa068202ba2bddc6ab3726e2c2173427d8ed4cca
Done: `internal/cli/doctor.go` written and the doctor branch in `internal/cli/cli.go` moved off `runStubCommand`; gate green (build/vet/gofmt/test), all 19 frozen `doctor_test.go` cases and both `search_test.go` doctor pins pass.
Blocked: -
## Work
- read: work/0103-doctor-offline.writer/job.md
- read: internal/cli/doctor_test.go (the 19 frozen cases, fixtures and helpers)
- read: internal/cli/cli.go (Run's doctor branch, checkURLFlag, usableHTTPURL, requireInstance, fail/failAs, notImplemented, exit constants, msgNoURL)
- read: internal/cli/search.go (runSearch's flagset, post-word --url precedence, single-line payload idiom, exitUpstream)
- read: internal/cli/search_test.go (lines 1-400, 500-800: TestGlobalsAfterCommandWord's doctor pins, TestHelpWinsOverURLValidation, TestStubCommandURLPrecedence — the "Commands" constraint, TestUnknownWordStillHonoursGlobals)
- read: internal/search/instance.go (Healthz and the instance request shape)
- read: internal/config/config.go (Resolve's flag/env/state precedence, its never-errors contract)
- read: internal/state/state.go (Instance's five json keys, Load's three error cases, DefaultPath)
- read: DESIGN.md §4, §5, §8 (precedence, exit codes, doctor's payload/problems/exit order)
- read: work/0102-doctor-offline-tests.drafter/log.md (measured facts: started_at round trip, pflag CSV split, Resolve vs the fixtures, Healthz recording)
- read: internal/cli/config_test.go (isolateConfigEnv, the pre-existing TestDoctorWithoutURLExits4WithHint) — beyond `## Read`, needed to confirm the pre-existing doctor pin's expectations
- read: internal/cli/cli_test.go (runCLI, decodeErr) — beyond `## Read`, to confirm how the frozen cases invoke Run
- read: internal/cli/cli.go line 221-region only via edit, the runStubCommand doc comment naming doctor
- changed: internal/cli/doctor.go — new file: `runDoctor` (own interspersed flagset `--probe/--engines/--all-engines/--url/--help/--version`, help/version text first, post-word `--url` precedence + `checkURLFlag`, probe-set argument rules, positional rejection, `--probe` `not_implemented` stub, then the state read → Resolve → single conditional dial → payload → exit order); `readDoctorState` (os.Stat absence vs state.Load error vs unusable URL); `doctorPayload`/`doctorProblem` in the frozen field order; `doctorUsage` (names `--probe`, `--engines`, `--all-engines` and carries a `Commands:` section).
- changed: internal/cli/cli.go — `case "doctor"` now calls `runDoctor(ctx, positional[1:], *url, fs.Changed("url"), stdout, stderr)` with a comment explaining the own-flagset order; the `runStubCommand` doc comment no longer lists doctor (read and instance up|down still use the stub).
- ran: `go build ./... && go vet ./... && gofmt -l .` -> build OK, vet OK, gofmt printed nothing (no hits)
- ran: `go test ./... -count=1` -> ok config, egress, read, search, state and internal/cli; no test files in build/testutil/main; all green
- ran: `go test ./internal/cli/ -count=1 -run 'TestDoctor|TestStubCommandURLPrecedence|TestGlobalsAfterCommandWord' -v` -> every case/subtest PASS, including TestDoctorOfflineHealthyViaFlag (byte-exact payload), TestDoctorSourceState, TestDoctorStateURLNotAURL, TestDoctorNothingConfiguredMalformedState, the seven TestDoctorArgumentErrors subtests, TestDoctorHelp, TestGlobalsAfterCommandWord/doctor_honours_a_post-word_--url, TestStubCommandURLPrecedence/post-word_bad_url_does_not_hide_help
- ran: live smoke with a scratch-built binary in /tmp/0103-doctor-offline.* (malformed state + `--url http://127.0.0.1:1`, unusable state url + flag, `--probe`, `--probe --engines ' a , b '`) -> malformed+flag: exit 4, payload with both the dialled answer and state.invalid (DESIGN §8 composition); unusable state url+flag: exit 5, no dial; `--probe`: exit 2 not_implemented; trimmed engines accepted at the rule stage and reach the stub
- ran: no test file was created, edited or removed; only the two `files:` paths and this log were written (`search.Do`, `internal/search`, `internal/testutil` untouched)

## Decisions the job left open

- **Probe stub placement and message**: after the argument rules (positional rejection included) and before the state read / Resolve / dial, as the job's default suggests; body is `notImplemented(stderr, "doctor --probe")` → `{"error":{"code":"not_implemented","message":"doctor --probe is not implemented yet"}}`, exit 2. Task 3 replaces it wholesale.
- **Problem messages** (not pinned by any case): `state.Load` failures use the loader's own text verbatim (it already names the path and whether the file is unreadable/malformed/url-less); the loaded-but-unusable-URL case is `state: <path> records a url that is not a usable http(s) URL: "<value>"`.
- **Probe-only fields**: left out of the payload struct entirely (the job's second option), so offline bytes cannot carry them and task 3 adds `version`/`limiter`/`public_instance`/`engines` between `instance` and `problems` with whatever nullability DESIGN §8 needs (a plain `bool` + omitempty would have silently hidden a probed `limiter:false`).
- **`url`/`source`**: `*string` with no omitempty, set only when `config.Resolve` reports ok; null otherwise, matching the frozen case 11.
- **Unusable state url blocks the dial even when a flag/env resolved another base** (literal reading of the job's "dial unless the state problem already decided reachable:false (the unusable state url)"); observed above as exit 5 with no dial. Not frozen by a case; recorded in case task 3 or the architect wants the opposite composition.
- **DefaultPath error** (no locatable state path) is treated as "no state file": not a problem, instance nil. The job's absence/unusability split is about the file, and no case exercises it.
- **Exit order implemented**: `ok` → 0; dialled and unreachable → 4 (wins over problems, payload carries both); otherwise problems → 5; otherwise (resolved but not a usable base, no problems) → 4. The exit-4 hint case (nothing configured, no state problem) is emitted before any payload, exactly `failAs(stderr, exitNoConfig, codeNoURL, msgNoURL)`.
- **`state.invalid` code** is a doctor-local constant `codeStateInvalid`; the existing exit constants (`exitNoConfig` 4, `exitUpstream` 5, `exitError` 2) are reused unchanged, not renumbered.

## Done-when evidence

- Gate: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` → green, gofmt empty, every package ok.
- Frozen acceptance: all 19 cases in `internal/cli/doctor_test.go` pass (verbose run above), plus `TestGlobalsAfterCommandWord/doctor honours a post-word --url`, `.../doctor unconfigured`, `.../doctor --version` and `TestStubCommandURLPrecedence/post-word bad url does not hide help` (the "Commands" pin) stay green.
- Untouched as required: no test file changed; `search.Do`, `internal/search` and `internal/testutil` not written.
- Nothing found unsatisfiable.
