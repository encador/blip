---
status: done
---
## State
Base: 7a706f86ab5f00c0359d61abe98dbf29581da234
Task: 0221 task 1
Done: delivered - the shared payload budget (navigation-first allocation, entry-weight draws, field markers) and the explicit-false view fix are implemented and pinned; both review rounds clean; the project gate is green at close and the tree is clean
Blocked: -
## Work
- read: work/0221-m9-bounded-truths.architect/job.md (task 1, phase-0 DESIGN §7 blocks), work/0222-shared-budget.runner/job.md, internal/read/{views,slug,extract}.go, internal/cli/read.go, internal/read/extract_test.go, internal/cli/read_test.go, the existing M8 cap pins
- dispatch: 0223 drafter -> 10 cases written (7 library + 3 CLI), 18 existing pins re-measured and corrected with measurements, 25 red at freeze; committed 114ce25
- dispatch: 0224 writer -> budget type in views.go (drawEntries/compose), defaultPayload, readView keyed on values, one sanctioned delegating extract.go edit; 24/25 green, blocked on one contradictory pin
- commit: e9a72ea writer impl + the in-place correction of the drafter's transcription slip (TestExtractOutlineViewSmallCap's noun line, restored to the drafter's own recorded correction)
- dispatch: 0225 reviewer (114ce25..e9a72ea) -> 1 finding (phantom {"text":"","url":""} link at zero remainder) + 5 uncovered
- dispatch: 0226 drafter -> pins: the phantom-link corner (red) + section-entries marker (green) + --for entry-draw empty path (green); case 1's first wording was self-contradictory (exact whole-outline fill has no outline marker), corrected in place to the cut-outline variant; committed eb33d83
- dispatch: 0227 writer -> linksPayload three-way switch, non-positive remainder drops all links with the whole-links marker; gate green; committed 752a0c0
- dispatch: 0228 reviewer (eb33d83..752a0c0) -> no findings, 4 uncovered
- dispatch: 0229 drafter -> representative pin for the silent zero-remainder (nothing to drop, green), 3 cases triaged away with reasons; committed f6a2cc7
- commit: 114ce25 (pins frozen red), e9a72ea (impl), eb33d83 (review pins), 752a0c0 (fix), f6a2cc7 (fix-round pin) - each with its job scaffold
- verify: final gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` exit 0; every task bar pinned through the real pipeline (5000-heading `--links --max-chars 1` < 2000 B today vs 398 035 B; 60/60 outline entries at cap 20000; `--outline=false --links` exit 0); scratch removed
## Decisions
- **Entry weight**: `runeCount(id) + runeCount(title) + decimal digits of level + decimal digits of chars` - the contract's "own serialized chars (id, title, level, chars)"; pinned in the tests as the same formula.
- **Sections-metadata draw**: the full candidate entry list is fitted before the main field (the contract's fixed allocation order), so a fitted-but-then-dropped passage still charged its entry; the drafter's pins encode this reading.
- **Marker composition**: field markers append after the main field's cascade content, outline entries first, one per line; the marker alone is the content when the outline is the whole payload; the order between a field marker and a nothing-produced main field is not contract-pinned and is asserted by containment.
- **Writer scope**: extract.go is task 4's file, but the default view's cap composition lives in Extract there, so the writer was sanctioned exactly one strictly-delegating edit (Extract's assemble/document tail -> defaultPayload in views.go); nothing else in extract.go moved.
- **Pin corrected in place (pre-fix)**: TestExtractOutlineViewSmallCap's marker-noun line kept the old `sections` noun while the drafter's log recorded `outline entries (48 chars)` - a transcription slip; restored to the recorded correction, never a silent relaxation.
- **Drafter case corrected in place (pre-fix)**: 0226's zero-remainder case first demanded an exact whole-outline fill and an outline marker together - mutually exclusive; corrected to the cut-outline variant (cap 15, first entry exact, remainder 0) the drafter had already measured.
- **Zero-remainder links shape** (reviewer 0225's finding): a cut within zero chars produces nothing, so nothing is emitted - `links: []` with the whole-links marker counting every link; positive remainders keep the pinned cut-within behaviour.
- **Triage, round 1**: reviewer 0225's both-markers/section-emitted/link-below-outline-weight cases discarded as pure compositions of individually pinned rules (recorded in 0226's log).
- **Triage, round 2**: negative cap unreachable through the real pipeline (CLI refuses `--max-chars < 0`, pinned); exact-fill and five-link variants are permutations; the silent nothing-to-drop corner pinned as the representative (green).
- Removed the stale untracked root `blip` build binary (regenerable; not tracked).
