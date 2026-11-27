---
status: done
---
## State
Base: b845f693a6bef36670126386eba639a2f4e4fd18
Task: 0123 task 5
Done: delivered — the short-id comparison fix is committed, reviewed, coverage-pinned, gate green; the live fixture for the architect's re-smoke is untouched
Blocked: -
## Work
- read: work/0123-m6-instance.architect/job.md (task 5), internal/instance/instance.go, internal/runtime/fake.go, internal/instance/instance_test.go, internal/runtime/nerdctl.go (list parsing), work/0160-short-id-compare.writer/log.md, work/0161-short-id-review.reviewer/log.md
- dispatch: 0159 drafter -> three cases frozen red for the intended reasons (short listed vs full recorded; full listed vs short recorded; non-prefix short id stays 5) + the Fake's ShortIDs fixture mode, default-neutral, every existing pin green (commit 6eb9fd6)
- dispatch: 0160 writer -> sameContainer prefix-equal comparison in decide's labelled loop; writer left its change uncommitted per its role, runner verified and committed 3db947a
- run: acceptance gate myself after the writer — fully green
- dispatch: 0161 reviewer (range 6eb9fd6..3db947a) -> no findings; three uncovered cases raised
- triage: empty listed id and length-blind prefix collision discarded as unreachable by real input (nerdctl.go:49 skips blank list lines; docker lists JSON ids; real daemons guarantee ps -q short-id uniqueness and prefix resolution is the CLI's own semantics); stopped-container-under-short-listing pinned as the one real composition
- dispatch: 0162 drafter -> TestUpStoppedShortListedIDRecreateUsesFullID pinned green (recreate uses the full Inspect id, never the listed 12-char one)
- commit: 9c32978 0158 m6-short-id-fix: reviewer log + short-id recreate coverage pin
## Decisions
- The drafter's scope was extended beyond the contract's `instance_test.go` to include `internal/runtime/fake.go` for the short-id fixture mode: the contract's own freeze rule (fixtures through the real pipeline, red for the intended reason) is unatisfiable without the mode existing first — a non-compiling package is not "everything else green". The mode is default-neutral (verified: every existing pin green, no fixture changed), so the writer's real scope stayed the comparison alone.
- The Fake's prefix-resolving `Inspect` is always on, not gated by ShortIDs: the "recorded short, list answers full" case requires default-mode listing with a short recorded id, so gating would make the case unconstructible as specified. Verified no existing fixture pairs ids in a prefix relation; whole suite green.
- Reviewer's empty-listed-id case discarded: unreachable by real input (nerdctl list skips empty lines at nerdctl.go:49; docker lists JSON ids); only a hand-seeded Fake `ID: ""` produces it. The writer's empty guard stays as harmless defense.
- Reviewer's length-blind prefix case (`seeded-1` vs `seeded-10`) discarded: constructible only with the Fake's variable-length ids; real daemons list 64-hex ids and keep ps -q short ids unique (docker extends length on collision), and prefix matching is the daemon CLI's own id semantics.
- The drafter sub-jobs made their own commits (0159) per the dispatch instruction; the writer's change was committed by the runner after verification, per its role. One commit per change throughout; no branch operations.
- The live blip-searxng-501 container and the failed smoke's state file were never touched; the architect's re-smoke fixture is intact for the closing acceptance.
