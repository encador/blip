---
agent: drafter
files:
  - internal/search/search_test.go
---

Task 7 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, task 7) is implemented and green (commit 07d56cb: /config, preflight and probe bodies capped at 8 MiB via `readBounded`; engine name and every `ProbeResult.Error` capped at 500 runes). The reviewer (job 0279, `work/0279-doctor-bounds.reviewer/log.md`) found no defects but five composed uncovered cases. You transcribe them into pins — the implementation is already green, so these pins should pass on first run; if one does not, that is a real defect: report it, do not relax the case.

## Do

Add these five cases to `internal/search/search_test.go`, in the idioms of the 0277 pins that sit nearby (TestConfig*, TestPreflight*, TestProbe*, the `doctorCap`/`doctorEchoRunes` constants). Measure each fixture through the real pipeline before pinning — never assume a number:

1. A probe whose unresponsive reason is 600 runes of multibyte text (e.g. "é", 2 bytes each) on a 2xx body under the cap → `res.Error` is exactly the first 500 runes (1000 bytes, valid UTF-8). This is the rune-vs-byte edge of the echo cut.
2. A /config with two engines — engines[0] name 501 runes, engines[1] `{"brave", enabled:false}` → two entries in body order, [0].Name the 500-rune prefix, [1] unchanged.
3. A probe on a 2xx body over the cap (8 MiB+1KiB) that also lists the probed engine in `unresponsive_engines` with reason "Suspended" → not ok and the error names the 8 MiB cap, not "Suspended" (the body bound precedes the unresponsive decode).
4. Preflight and Probe on an exactly-8-MiB valid body (padded content, one result) → Preflight nil, Probe OK with Results 1 (the bound cuts, it does not error — the at-cap decode currently pinned only for Config).
5. A probe with a 600-rune engine name against a 2xx body listing `[name, "Suspended"]` in `unresponsive_engines` → not ok and `res.Error` exactly "Suspended" (matching uses the uncapped name; the echo cap touches only Error).

Every pin must pass before you finish; each one that fails is a finding, not a reword.

## Read

- `work/0279-doctor-bounds.reviewer/log.md` - the five cases
- `internal/search/search_test.go` - the 0277 pins and idioms
- `internal/search/instance.go` - the implementation under pin
- AGENTS.md

## Done when

- The five pins are in, all green, the project gate green, the tree carrying only the test file change and your log.

## Stop if
- A pin cannot be made green — report the measured failure; never relax a case.
