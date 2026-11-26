---
agent: reviewer
files: []
---

## Why

Review of the task 1 diff (architect job 0091, M5 doctor): the instance
client surface `Healthz`/`Config`/`Probe` in `internal/search/instance.go`
and the fake's canned `/healthz` + `/config` support in
`internal/testutil/testutil.go`, against the frozen cases in
`internal/search/search_test.go`.

## Do

Read the patch at `/tmp/0094/diff.patch` (range `a5001a8e918bf0ad1e5436f15c74b3b6a7785f15..c2d35a4e2ad16bf15358cbf45f7a84fb6fe43186`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Contract the patch must satisfy (DESIGN §8 + the task 1 section of
`work/0091-m5-doctor.architect/job.md`): all three entry points built on
the egress client with the instance host as the only allowed host
(`egress.NewWithTimeout`, `egress.NewRequest`), redirects never followed
(a 3xx is `http 3xx` for the probe, an error for `/config`, false for
healthz); budgets healthz dial 1 s / total 5 s, `/config` and each
probe dial 1 s / total 20 s, constants in `internal/search`, caller's
ctx always honoured; `search.Do` frozen as-is; `Config` decodes only
version, `limiter.enabled`, `public_instance`, engines `[{name,
enabled}]` in body order; `Probe` counts raw results (never the 10-cap),
passes the unresponsive reason through verbatim, error `http <status>`
on non-2xx, the transport error's message on request failure; latency
the whole request's wall time. The fake: canned healthz by status,
`ConfigBody` with extra keys at top level and per engine and `limiter`
as the upstream object, per-path answers that compose with the canned
`/search`, `Respond` still the whole-fake override.

Measured library output a corner's constructibility depends on (job
0092's scratch probe, real egress client): a 3xx with
`CheckRedirect: http.ErrUseLastResponse` returns the response with a
nil error and one handler hit; a handler asleep 500 ms against a 50 ms
caller ctx returns in ~50 ms and the `*url.Error` unwraps to exactly
`context deadline exceeded`; encoding/json preserves array order and
drops unknown keys; the fake's recording wrapper records before the
handler runs, so aborted calls are recorded.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0094/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- `internal/testutil/testutil.go` - changed by the patch
- `internal/search/search_test.go` - the contract (the job-0092
  section at the end is this task's; the earlier sections are the M2
  pins the patch must not disturb)
- `internal/search/search.go` - the frozen client idiom the patch
  should follow (`searchURL`, `rawEnvelope` decode-with-dropping,
  `errBadScheme`/`errNoHost`)
- `internal/egress/egress.go` - `NewWithTimeout`, `NewRequest`
- `work/0092-instance-surface-tests.drafter/log.md` - the measured
  facts behind the frozen cases
- `DESIGN.md` §8 - budgets, probe semantics

## Done when
