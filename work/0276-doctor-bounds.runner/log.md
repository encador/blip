---
status: done
---
## State
Base: 5f0cd927028049f075bdef591f4b13be43886ccd
Task: 0221 task 7
Done: delivered — the three doctor instance reads cap at 8 MiB, both echoed engine fields cap at 500 runes; 12 pins (7 red + 5 reviewer-composed) green, the project gate green, no bare instance-body io.ReadAll under internal/search.
Blocked: -
## Work
- read: work/0276-doctor-bounds.runner/job.md, work/0221-m9-bounded-truths.architect/job.md (task 7 section), internal/search/instance.go, internal/search/search.go, internal/cli/doctor.go, internal/search/search_test.go, the sub-job logs
- dispatch: 0277 drafter -> red suite, 6 pins (over-cap /config, preflight, probe; 8 MiB engine name, unresponsive reason, transport-error URL echo; at-cap /config decode), measurements in its log (32 MiB /config 251,536 kB peak RSS, 64 MiB 416,604 kB vs 19,148 kB baseline; 8,388,733-rune transport echo today). Committed 9d50602.
- dispatch: 0278 writer -> green: readBounded (maxBodyBytes+1 pattern) at the three sites; capRunes(maxEchoRunes=500) on engines[].Name at decode and on every ProbeResult.Error via the named-return defer; wording "over the 8 MiB cap". Tree checked (exactly instance.go + log, zero commits); acceptance re-run by the runner, green; grep acceptance clean. Commit 07d56cb.
- dispatch: 0279 reviewer (diff 9d50602..07d56cb) -> no findings, five composed uncovered cases (work/0279-doctor-bounds.reviewer/log.md)
- dispatch: 0280 drafter -> the five cases pinned, all green on first run (multibyte 500-rune cut, two-engine order, over-cap precedence over the unresponsive reason, at-cap preflight/probe, uncapped-name match). Commit 9571e35.
- commits: 69ae1e3, 9d50602, 66cce45, 07d56cb, 68f6f3a, 177f2a4, 9571e35 (scaffolds, frozen red, implementation, reviewer, pins)
## Decisions
- All new pins went to internal/search/search_test.go (the contract's drafter file): the CLI-level mappings (config.unreadable, probe keys omitted, exit precedence) were already pinned in internal/cli/doctor_test.go, which the regression sweep keeps green — no cli test change was needed.
- The echo caps live inside the search package (Config caps the decoded name, Probe caps Error on the way out), so doctor.go needed no change and the writer's scope stayed exactly internal/search/instance.go as the contract named.
- The contract caps exactly engines[].name and engines[].error; version, limiter, public_instance and Results stay uncapped — the drafter pinned an 8 MiB version echoed whole (at-cap decode case), contract-faithful.
- Pin 3's cap-naming assertion checks structure (contains "8 MiB"), not the writer's prose; the writer chose "search: /search response body over the 8 MiB cap".
- The reviewer's five cases were all pinned rather than deduplicated: the multibyte cut and the over-cap-precedence edge are real (a byte-based cut or an unresponsive-first decode would pass the frozen suite), and each cost one small test.
- No second reviewer dispatch after the pins: the pin round changed only a test file already covered by the pins themselves; the implementation diff (07d56cb) was the reviewed range and is untouched since.
