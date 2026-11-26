---
status: working
---
## State
Base: fc83c3f1fd29c89e637c5f5709b97557fe92182a
Milestones: M1–M4 done; M5 in flight (this job); M6 remaining
Done: phase 0 contract edits (42105ff); task 1 accepted — drafter 0092 (fixtures measured through the real pipeline, freeze-honesty lint), writer 0093, review 0094 (4 findings, 5 uncovered), pins 0095; escalations resolved (ddd9c68)
Remaining: task 1b fix (config usability + riding comments); task 2 (doctor offline); task 3 (--probe, incl. the preflight-usability case); closing run + live smoke
Tree: clean
Blocked: -
## Work
- commit: da61807 job and log opened (Base fc83c3f)
- commit: 42105ff phase 0 — DESIGN §8 pins (findings-payload, ok/exit order, problem registry, probe semantics, set selection, budgets), three DECISIONS entries, PLAN M5 row restated; baseline gate green
- dispatch: task 1 runner from 42105ff — drafter 0092 (ceb4fc0 tests frozen + a5001a8), writer 0093 (c2d35a4 + 22b7cce), review 0094, pins 0095 (cbd2298); 17 pins green, gate green, scope exact (instance.go new, testutil.go, search_test.go)
- audit: own gate run green; implementation read against the pins (budgets 1/5 and 1/20, request-level ok, raw uncapped count, unresponsive-by-name, reason verbatim, 3xx never followed); drafter log spot-checked — every fact measured, value-stub lint fails all 13
- triage 0094 escalations: probe body usability kept request-level (the preflight owns it); config 2xx shapeless body accepted as a defect (engines key required); comment corrections to ride the fix
- commit: ddd9c68 usability rules pinned — DESIGN §8 + DECISIONS entry
## Decisions
- T1-D1: probe ok stays request-level even on a shapeless 2xx body — the composed flow's preflight (a Do-shaped call with M2's usability rules) aborts before any probe, so the hole is unreachable in doctor itself; per-engine body checking would re-ask the ground-truth question the pin exists to avoid (review 0094, escalation 1; ddd9c68)
- T1-D2: review 0094's config finding accepted — a 2xx `{}` decoded as a clean bill; /config now requires `engines` as a non-null array (the probe candidates, M2 results-key precedent), scalars decode as found; fix job before task 3 (escalation 2; ddd9c68)
- T1-D3: the runner's two discards endorsed — finding 4 (Respond shadowing) matches the frozen last-writer-wins wording with no frozen case ordering them, and the reviewer's shapeless-probe-uncovered case is the T1-D1 pin restated, not a gap
