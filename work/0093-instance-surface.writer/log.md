---
status: done
---
## State
Base: a5001a8e918bf0ad1e5436f15c74b3b6a7785f15
Done: `internal/search/instance.go` and `internal/testutil/testutil.go` implemented against the frozen job-0092 cases; all 13 frozen cases green (11 funcs), M1–M4 pins green, full gate green; only my two files plus this log written.
Blocked: -
## Work
- read: work/0093-instance-surface.writer/job.md; work/0093-instance-surface.writer/log.md; internal/search/instance.go (stubs); internal/search/search.go (searchURL/Do/rawEnvelope/resultsValue idiom); internal/testutil/testutil.go (recording wrapper, Respond, RespondSearch, SearchBody); internal/egress/egress.go (NewRequest, NewWithTimeout); internal/search/search_test.go (job-0092 section lines 765-1083, plus the M2 pin TestBaseWithPathPrefix at 361); work/0092-instance-surface-tests.drafter/log.md (measured 3xx/ctx/decode/recording facts); DESIGN.md §8 (budgets, probe semantics, doctor payload)
- read: internal/search/search_test.go lines 640-760 (`TestResultsKeyIsCaseSensitive`, null-results and trailing-junk pins) and 390-400 — beyond `## Read`'s cited sections, to be sure the probe's own raw decode would not contradict an existing usability pin; it does not (probe never reuses `Do`)
- read: internal/cli/search_test.go (grep of every `Respond`/`RespondSearch` call site, then lines 190-210, 435-475, 585-600) — beyond `## Read`, because moving `RespondSearch` onto per-path dispatch could break a CLI test that mixes a whole-fake `Respond` with `RespondSearch` on the same fake; no such mix exists (each installs on its own fake), and no test installs `Respond` after `RespondSearch` expecting a search answer
- changed: internal/search/instance.go — replaced the stubs with the real surface: `Healthz`/`Config`/`Probe` built on one shape (`instanceURL` → `egress.NewRequest` → `egress.NewWithTimeout(dial, total, hostname)` with `CheckRedirect: http.ErrUseLastResponse`); `/config` decodes only `version`, `limiter.enabled`, `public_instance`, `engines[].{name,enabled}` (raw-envelope pattern, extras dropped by not being decoded); `Probe` decodes the raw body itself (raw `results` counted via `[]json.RawMessage`, no `Do`, no 10 cap, never `time_range`) and renders the unresponsive reason verbatim; budgets healthz 1 s/5 s, config and probe 1 s/20 s as job constants
- changed: internal/search/instance.go — `transportMessage` unwraps the caller's ctx failure so a `*url.Error` deadline surfaces as exactly `context deadline exceeded` (the frozen case's pin) and other transport errors keep `err.Error()`
- changed: internal/testutil/testutil.go — added `paths map[string]http.HandlerFunc` + `respondPath`; `Start`'s handler (the recording wrapper untouched) falls back from the whole-fake `handler` to `pathHandler(r.URL.Path)`, keyed on the endpoint **suffix** so `/searx/search` still answers; `RespondSearch` now installs the `/search` slot (so `/healthz` and `/config` compose with it), `Respond` still the last-writer-wins whole-fake override; `ConfigBody` renders the four payload keys with `limiter` as `{enabled, botdetection}` plus top-level (`brand`, `default_locale`, `search`) and per-engine (`categories`, `tokens`, `paging`, `safe_search`) extras; `RespondHealthz`/`RespondConfig` install their slots
- changed: internal/testutil/testutil.go — the stub comment block ("compile stubs only") replaced with the real description; `strconv` added for JSON bools
- changed: both files — `gofmt -w`, alignment only
- ran: `gofmt -w internal/search/instance.go internal/testutil/testutil.go` -> clean
- ran: `go test ./internal/search/ -run 'TestHealthz|TestConfig|TestProbe' -count=1 -v` -> first run FAIL: `TestConfigDecode: config body is not a JSON object: invalid character '}' after array element` — my `ConfigBody` per-engine extras literal ended with a stray `}` before the engine's own closing brace; removed it
- ran: `go test ./internal/search/ -run 'TestHealthz|TestConfig|TestProbe' -count=1 -v` -> PASS, all 11 funcs / 13 cases (200, 404, asleep, decode, 404, malformed json, asleep, request shape, 15 raw results, unresponsive reason, 500, 302, asleep, latency both halves); `ok github.com/encador/blip/internal/search 1.531s`
- ran: `go build ./...` -> exit 0, empty output
- ran: `go vet ./...` -> exit 0, empty output
- ran: `gofmt -l .` -> exit 0, empty output
- ran: `go test ./... -count=1` -> exit 0; `ok internal/cli 0.034s`, `ok internal/config 0.005s`, `ok internal/egress 0.013s`, `ok internal/read 0.090s`, `ok internal/search 1.534s`, `ok internal/state 0.003s`; no failures
- ran: `find . -newermt '-45 minutes'` + `ls -l --time-style=full-iso` -> only `internal/search/instance.go` (20:09:09) and `internal/testutil/testutil.go` (20:09:15) postdate this job's creation (20:06:43); `internal/search/search.go` is 2026-11-24 10:51:55, untouched; `search_test.go` (20:03:17) predates the job

## Decisions the job left open (recorded, not contract)

- `Probe` on a **bad base URL** or on a 2xx body that does not decode as an object: not enumerated by the job (only non-2xx and transport errors are). Bad base → `Error` the builder's own text (`search: base URL …`); malformed 2xx → `OK false`, `Error "search: unusable /search response: <json error>"`. Neither is reachable from a frozen case; both keep `OK false`, so doctor task 2 reports the engine as failed rather than pretending it succeeded.
- `Config` returns a non-nil, empty (never nil) `Engines` slice when the body has none, mirroring `Envelope`'s never-null list convention so doctor's `engines` array is `[]`.
- A `context.Canceled` request failure renders as `context canceled` (the same unwrap as the pinned deadline text); every other transport error keeps the full `*url.Error` message, URL included.
- An `unresponsive_engines` entry with only the engine name and no reason yields `OK false` with an empty `Error` (the job pins the reason verbatim where there is one; a bare entry is still a failure, and `Result` zero-values are not invented).
- `RespondHealthz` sends the status with an empty body (the drafter's log records that the canned healthz body is unspecified) and does not guard `status == 0`.
