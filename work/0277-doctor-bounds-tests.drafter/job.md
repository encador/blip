---
agent: drafter
files:
  - internal/search/search_test.go
---

## Why

Task 7 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, read in full, task 7's section) bounds doctor's instance-facing work. The contract decisions are settled (DESIGN §8, revised 2026-11-28): the /config, preflight and per-engine probe response bodies cap at 8 MiB, mapping to the existing unusable-body findings (`config.unreadable` for /config; the preflight's existing `KindUnreachable` → doctor's `search.unavailable` — a body over cap is one more way a 2xx body is unusable; the engine's `error` for a probe); `engines[].name` and `engines[].error` echo capped at 500 runes. Order, precedence and the probe budgets are unchanged; no total deadline across engines.

You write only the failing tests — red is the deliverable. Run the project gate first and confirm it is green before you start. All pins go in `internal/search/search_test.go`, alongside the existing instance-facing tests (TestConfig*, TestPreflight*, TestProbe*, roughly lines 848–1300); the CLI mapping (`config.unreadable`, probe keys omitted) is already pinned in `internal/cli/doctor_test.go` and stays out of your scope.

## Do

Write the tests for these cases, in the existing files' idioms. Measure every fixture through the real pipeline (the testutil SearXNG fake, or a loopback httptest server for shapes testutil cannot express) before pinning an assertion — never assume a number. The 8 MiB cap constant is `maxBodyBytes` in `internal/search/search.go` (8 << 20); task 6's `TestBodyOverCapIsTooLarge` is the precedent for the over-cap fixture shape (cap + 1 KiB is fine for speed; measure the real 32 MiB one manually once with `/usr/bin/time -v` and record the peak-RSS evidence in your log — the test pins the classification, the log carries the memory evidence).

Cases:

1. A /config body over the cap → `Config` returns an error (the doctor maps it to `config.unreadable`); pin the error and that it is not a success. Peak RSS of a real over-cap /config measured manually and recorded in your log (the verification run measured 355 MiB for a 64 MiB body before the cap; the pin wants bounded memory).
2. A preflight body over the cap → `Preflight` returns `KindUnreachable` (today it reads the whole body and fails the results-key check into the same kind — the pin is the kind, the memory is the change; measure and log).
3. A per-engine probe body over the cap → the probe is not ok, its `Error` names the cap. The wording is the writer's; pin the structure — not ok, and the error message names the cap (e.g. contains "8 MiB"), not full prose.
4. An 8 MiB engine name in /config → `Config` echoes the name capped at 500 runes. Pin: the returned name is exactly the first 500 runes of the upstream name. Measure today's uncapped behaviour first.
5. An 8 MiB unresponsive reason in a probe response → `Probe`'s `Error` capped at 500 runes. Pin: `res.Error` is exactly the first 500 runes of the reason.
6. A probe whose transport error embeds a huge engine name in the URL (a name near or over the cap, unreachable instance) → `res.Error` bounded at 500 runes, so the double echo cannot reach stdout (the verification run measured 16 MB of stdout for an 8 MiB name; the search-level pin is the bounded error).
7. The bounds cut, not error: a usable body exactly at the cap (8 MiB) still decodes — pin that an at-cap usable /config succeeds (one fixture; a minimal valid /config padded to exactly 8 MiB, e.g. a long string field, measured through the real pipeline first).
8. Regression, already green, must stay green: the existing instance surface tests (decode, usability, probe shapes, 302s, preflight kinds) and the whole package suite.

Update any existing pin that today asserts uncapped behaviour — none is known, but check before assuming.

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 7, the contract
- DESIGN §8 (revised 2026-11-28)
- `internal/search/search.go` — `maxBodyBytes`, the cap+1 read pattern, `TestBodyOverCapIsTooLarge`'s fixture idiom
- `internal/search/instance.go` — the three reads and the echo sites
- `internal/search/search_test.go` — the existing idioms
- AGENTS.md

## Done when

- The new cases are pinned, each failing for its intended reason, the rest of the package and the project gate otherwise green (the new cases red), the tree carrying only the test file change and your log.

## Stop if
