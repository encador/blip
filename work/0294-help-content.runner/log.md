---
status: done
---
## State
Base: ce221d9da26eca6db190e669cde5239910308bd5
Task: 0287 task 2
Done: task 2 delivered — the fact sweep green across the header and all five sections, the project gate green at every close, the tree clean
Blocked: -
## Work
- read: work/0287-agent-help.architect/job.md (task 2, the contract), work/0294-help-content.runner/job.md, internal/cli/help.go, internal/cli/cli.go (routing branch), internal/cli/cli_test.go (helpFactCase harness), DESIGN.md §3/§5/§6/§8
- dispatch: 0295 drafter help-content-facts -> 26 fact rows frozen (21 red at HEAD, 5 measured-green regressions; the `instance --help up` case corrected in place — it lives in search_test.go, not instance_test.go); commit fc832dc
- dispatch: 0296 writer help-content-texts -> all texts rewritten in internal/cli/help.go; blocked on two rows: an unsatisfiable frozen regexp (case-sensitive `SEARXNG_URL` vs the harness's lowercased scope) and the routing fix needing cli.go (outside its files:); both judged mine
- commit: 1614c61 test correction — helpFactCase regexps match a case-preserving scope (wrong frozen case, corrected after dispatch, so a new test commit)
- commit: 7e6ad50 routing fix — `instance --help up` prints the instance section (two-line edit, not re-dispatched; the contract's own in-place pin correction, "no other file changes unless a routing case demands it")
- dispatch: 0297 reviewer help-content-review -> 5 findings + 5 uncovered cases
- dispatch: 0298 drafter help-content-pins2 -> 5 rows (1 red: search exit 5; 4 green mutation pins on already-correct text); commit 977d683
- commit: fc13467 content fix — search exit 5 = upstream-or-policy per DESIGN §5, --allow-private ranges parenthetical restored
- final: gate green (build, vet, gofmt, all tests), composed document read end to end
## Decisions
- The drafter's `instance --help up` case lives in search_test.go, not instance_test.go as the drafter job said; corrected in place per the contract's "corrected in place, never relaxed silently".
- The writer's unsatisfiable configuration row was a wrong frozen case (case-sensitive regexp on a lowercased scope), not a content defect: the harness now runs regexps against a case-preserved flattening; want/absent stay case-insensitive contains. Corrected after dispatch, so committed as its own test commit.
- The `instance --help up` routing fix was made by the runner directly (two lines in cli.go's pre-word branch): the writer's files: were help.go only, but the contract names cli.go as the exception "unless a routing case demands it", and a dispatch for two lines is waste. The shape: `--help` in the pre-word parse prints helpInstance; unknown-word `--help` still prints the complete document.
- Reviewer finding "doctor/instance exit blocks omit code 2": discarded. DESIGN §5's per-command registry pins doctor 0/4/5, instance up 0/4/5, down 0/4, and the task's fact lists mirror it; the header's global table already names 2 as bad-flag for every command, so no fact is lost.
- Reviewer finding "search exit 5 says problems found": accepted — §5/§6 define 5 as upstream-or-policy for search (403 html-only, paywall, blocked redirect); fixed and pinned.
- Reviewer finding "doctor's 5 problems found": kept — §8 defines doctor's 5 exactly so.
- Reviewer findings on the two weak rows (down's stdout clause, header's `instance up` prose) and the read views-cap composition, byte-identity routing cases: accepted, pinned by 0298 as green mutation pins (the facts were already correct at HEAD; weakening them to force a red would be manufacturing failure).
- The reviewer's fourth uncovered case (assert every section names exit 2) discarded with the code-2 finding above.
