---
status: done
---
## State
Base: f320d4174dd0975d9aea4ccfaa317c72f5234457
Task: 0221 task 6
Done: delivered. The frozen suite is green, the gate passes at every
  close, the tree is clean, and the verification run's measured numbers
  (RSS 167–179 MiB body / 421 MiB stdin / 8 MiB echoes) cannot be
  reproduced (41.5 MiB / 21.0 MiB baseline-equal / capped at 500 runes).
Blocked: -
## Work
- read: work/0221-m9-bounded-truths.architect/job.md (task 6), DESIGN §5–§7, internal/search/{search,sanitise}.go, internal/cli/{search,read}.go, internal/read/views.go, internal/testutil/testutil.go, the three test files, internal/cli/cli.go, internal/cli/doctor.go
- dispatch: 0271 drafter -> red suite, 19 cases, committed 88c17b0 (measurements in its log: 32 MiB body 377 MiB peak RSS, 128 MiB stdin 293 MiB, 8 389 293 B title echo, 20 000 stderr lines)
- pin correction (in place, before the writer ran): TestResultsKeyIsCaseSensitive kept unreachable; DESIGN §6 sends every 2xx unusable body to invalid_response — reclassified. Commit 544b495.
- dispatch: 0272 writer -> blocked on run 1: pre-existing green pin TestExternalBangNoLocation (302 without Location -> external_bang 2) contradicts "external_bang only for an absolute foreign Location"
- decision on that block: a 3xx with no Location is the instance redirecting, not a bang -> the pin is corrected to unexpected_redirect (4) (renamed TestRedirectNoLocationIsUnexpectedRedirect). Commit 25f79d1.
- dispatch: 0272 writer run 2 -> all five source files changed, suite green, gate green; tree checked (exactly files: + log, zero commits); acceptance re-run by the runner, green. Commit d75b48c.
- dispatch: 0273 reviewer (diff 25f79d1..d75b48c) -> 4 findings, 2 composed uncovered case shapes (work/0273-search-bounds.reviewer/log.md)
- triage: no_section echo untruncated -> pin; --time-range/--query flag-value echoes -> one representative pin; mid-body read error classification -> kept (pinned by TestShortBodyIsInvalidResponse and DESIGN §6's "never unreachable"); unknown-bang warnings uncapped -> discarded (unknown bangs derive from the ≤500-rune query; the contract's cap names unresponsive warnings only)
- dispatch: 0274 drafter -> three red pins (single and 5-URL batch no_section echo, --time-range echo), committed 1208f75
- dispatch: 0275 writer -> echo truncation at both sites, green, tree checked. Commit 9f6aab0. Fix round self-verified against the reviewer's exact cases; no second reviewer dispatch (the diff is 40 lines, fully covered by the new pins, no new surface).
- measured (scratch /tmp/0270, removed): 32 MiB body -> exit 5 too_large, peak 41.5 MiB (was 167–179); 128 MiB stdin -> exit 2 invalid_flag, peak 21.0 MiB = baseline 20.9 (was 421; the fork-COW 148.9 reading was a parent-buffer artifact, re-measured with a file-backed stdin)
- commits: 55a1d8f (job scaffold), 0feefc5 (dispatch 0271), 544b495 (frozen red + Results-case pin correction), 25f79d1 (no-Location pin correction), d75b48c (writer's implementation), 1208f75 (echo pins), 9f6aab0 (echo fix) — plus dispatch commits for 0272/0273/0274/0275 folded into the same subjects
- final gate: green, tree clean
## Decisions
- TestResultsKeyIsCaseSensitive reclassified to invalid_response: the contract's "never unreachable: the instance answered" covers the Results-case fixture; the drafter's keep-list reading was wrong.
- A 3xx without a Location (or with an empty/unparseable one) is unexpected_redirect (4), and the pre-existing external_bang pin was corrected in place — external_bang only ever answers an absolute foreign Location. The writer surfaced the conflict before any source change and stopped cleanly.
- internal/read/views.go added to the writer's file list beyond the architect's four: the no_match echo is built there, and §6's echo rule belongs at its source. Recorded for the architect to fold into the contract's file list.
- Host-based redirect classification (a same-host different-port Location is unexpected_redirect, not external_bang): defensible under "absolute foreign Location"; matches the egress rule's host keying and the bang's meaning (a third-party site). Reviewer judged no finding.
- Mid-body read failures (transport lie, stall, timeout) classify invalid_response ("body could not be read"), consistent with the frozen TestShortBodyIsInvalidResponse and §6's "never unreachable" sentence; KindUnreachable covers dial/transport failures only.
- Unknown-bang warnings stay uncapped: they derive from the echoed query, which the 500-rune query cap bounds; the contract's warning cap names unresponsive warnings only. Reviewer finding discarded.
- 8 MiB-field fixtures ride at 8 MiB − 64 KiB so the body stays under the body cap (a literal 8 MiB field is the too_large case) — the drafter's measurement, accepted.
- `--query -` over 64 KiB was already exit 2 via the 500-rune cap firing after an unbounded read; the pin makes the 64 KiB cap itself the refusal reason, which is what bounds memory.
- The echo-fix round (0275) was verified against the reviewer's composed cases without a second reviewer dispatch: 40-line diff, new pins cover it exactly, no new uncovered surface.
