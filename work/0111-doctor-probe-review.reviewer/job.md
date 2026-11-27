---
agent: reviewer
files: []
---

## Why

Review of the `blip doctor --probe` implementation (architect job
0091, task 3): `search.Preflight` added to `internal/search/instance.go`
and the `--probe` stub replaced in `internal/cli/doctor.go`. The
contract is restated below so nothing outside this job is needed;
the frozen cases in `internal/cli/doctor_test.go` (the 18 `--probe`
cases, job 0109) are its transcription.

## Do

Read the patch at `/tmp/0111/diff.patch` (range `d2d0db389ad005bdc4d2991f8be8bcc268418cbe..34cb7b8a824ed5a8a9b84b405a17bffc60fe118e`). Judge the change
against the contract below; every finding with evidence, up to five
composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

**The contract the patch must satisfy.** Probe order: `/healthz`
(unreachable → payload `reachable:false`, exit 4, nothing else
dialled, the four probe-only keys absent) → `/config` via
`search.Config` (failure → problem `config.unreadable`, exit 5, the
four keys omitted) → `--engines` name validation against the **full**
`/config` candidate list, trimmed values, unknown name → exit 2
`invalid_flag` naming it, before any `/search` request → the preflight
via `search.Preflight` (`GET /search?q=blip-doctor&format=json`, no
engines param, probe budgets dial 1 s / total 20 s, redirects never
followed; 403 → `settings.formats`, every other failure →
`search.unavailable`; `engines: []` present with the three scalars,
exit 5, no probe requests) → per-engine probes via `search.Probe`,
sequential in `/config` order. Selection: candidates = the `/config`
engine list in order; default = enabled only; `--all-engines` = all;
`--engines` = the named ones from the full list regardless of
enabled; both flags → the named set wins. Payload: the frozen
output order `ok, url, source, reachable, instance, version,
limiter, public_instance, problems, engines` — the four probe-only
keys pointer-with-`omitempty`, present iff `/config` was read (an
empty `version`, a false `limiter` and an empty `engines` list still
emit; `engines` is never null); a per-engine entry is exactly
`{name, enabled, ok, results, error, latency_ms}` with `error` JSON
null when ok. `ok` = reachable ∧ problems empty ∧ every probed
engine ok. Exits: 0 healthy; 4 unreachable wins over problems; 5
problems found or a probed engine failed — including an offline
problem riding a healthy probe; 2 argument errors. Offline bytes
are unchanged (the byte-exact offline pin
`TestDoctorOfflineHealthyViaFlag` and the M1 pin
`TestStubCommandURLPrecedence` must stay green). `search.Do`,
`resultsValue`, `usableResults`, `Healthz`, `Config`, `Probe` and
every test are frozen. The unconfigured exception keeps its place:
nothing resolved and no state finding → the exit-4 `no_url` hint on
stderr, no payload.

Measured facts a corner's constructibility depends on (the drafting
job's scratch probe): `search.Config` against a fake decodes the
three-engine fixture in order; a `/config` body `{"engines": []}`
is usable with zero candidates; `search.Do`-shaped preflight
requests are recorded with `q=blip-doctor`, `format=json`, no
`engines` param; `search.Probe` records `engines=<name>`. Offline
precedent pins that stay green: unconfigured + malformed state file →
exit 5 (no dial, the state finding is the diagnosis); a state url
"not a url" as the resolved base → exit 5, zero requests.


## Read

- `/tmp/0111/diff.patch` - the patch under review
- `internal/cli/doctor.go` - changed by the patch
- `internal/search/instance.go` - changed by the patch
- internal/cli/doctor_test.go - the contract


## Done when
