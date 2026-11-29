---
agent: reviewer
files: []
---

## Why

Task 7 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, task 7): doctor's three instance-facing reads (/config, preflight, per-engine probe) cap their response bodies at 8 MiB, mapping to the existing unusable-body findings (Config error → the CLI's `config.unreadable`; `KindUnreachable` for the preflight; not-ok with a cap-naming error for a probe), and the two echoed engine fields (`engines[].name` from /config, every `ProbeResult.Error`) cap at 500 runes. Order, precedence and probe budgets unchanged; no total deadline.

The contract's edge for your composed cases: the bound cuts, not errors (an at-cap usable body decodes); the echo cap is applied on the way out of `Probe` via the named-return defer, so it covers every failure path including the transport error that embeds the engine name in the URL; the version/limiter/public_instance scalars and the raw result count stay uncapped by contract; Healthz reads no body. The CLI consumer (`internal/cli/doctor.go`) and its Fake suite are outside the patch and must stay green.

## Do

Read the patch at `/tmp/0279/diff.patch` (range `9d50602674f27582a102d20e3be70f4724bffbeb..07d56cb24b70e1a499f05a69235fd6b9184f537e`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0279/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- internal/search/search_test.go - the contract


## Done when
