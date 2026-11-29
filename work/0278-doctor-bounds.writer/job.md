---
agent: writer
files:
  - internal/search/instance.go
---

## Why

Task 7 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, read in full, task 7's section): doctor's instance-facing work is unbounded and its payload echoes whatever the instance says, whole. The red suite is frozen in commit 9d50602 — run it first, confirm every failure is an intended case, and make it green without relaxing a single assertion. The contract decisions are settled (DESIGN §8, revised 2026-11-28): the /config, preflight and per-engine probe response bodies cap at 8 MiB, mapping to the existing unusable-body findings (`config.unreadable` for /config — any Config error; `KindUnreachable` for the preflight; the engine's `error` for a probe); `engines[].name` and `engines[].error` echo capped at 500 runes. Order, precedence and the probe budgets are unchanged; no total deadline across engines (stated, not enforced).

## Do

Make the frozen cases in `internal/search/search_test.go` green by changing exactly `internal/search/instance.go`. Contract:

- **Body cap, three sites:** Config, Preflight and Probe read their response body bounded — the same pattern search.Do uses (`io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))`, the constant already in the package's search.go; never a bare `io.ReadAll` on an instance body again) — and a body over `maxBodyBytes` maps to the existing finding: Config → an error (any wording, the CLI folds it into `config.unreadable`); Preflight → `KindUnreachable`; Probe → not ok with an `Error` that names the cap (your wording; it must contain "8 MiB" — the pin checks that). An at-cap usable body still decodes: the bound cuts, it does not error. Healthz reads no body and is untouched.
- **Echo caps, 500 runes:** the engine name decoded from /config caps at 500 runes (`InstanceConfig.Engines[].Name`), and every `ProbeResult.Error` caps at 500 runes — the unresponsive reason, the "http <status>" and transport-error messages included, so a transport error embedding a huge engine name in its URL cannot echo it. `capRunes` in sanitise.go is the package's existing rune-cap helper if it fits. Nothing else is capped: the version, limiter and public_instance scalars and the raw result count pass through as today (the contract caps exactly the two echoed engine fields).

Do not touch any test file, any other source file, or the probe budgets, precedence or order of the three calls. Do not relax or reword a frozen assertion; if one seems unsatisfiable, stop and report it.

The acceptance gate, run as written, is your close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 7, the contract
- DESIGN §8 (revised 2026-11-28)
- `internal/search/search_test.go` — the frozen red cases (run them first)
- `internal/search/search.go` — `maxBodyBytes`, the cap+1 read pattern; `internal/search/sanitise.go` — `capRunes`
- `internal/cli/doctor.go` — the consumer of Config/Preflight/Probe errors (do not break it; its Fake suite is your regression)
- AGENTS.md

## Done when

- The frozen suite is green, the gate passes, the tree is clean.
- Your log records the cap-error wording you chose and anything you had to decide that the job left open.

## Stop if
- A frozen assertion cannot be satisfied within `internal/search/instance.go` alone — report it with the measurement; never relax or reword a pin.
