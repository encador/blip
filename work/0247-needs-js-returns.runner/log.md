---
status: done
---
## State
Base: 9ed194720dbb0f53fced5a99e7c171b393c500f5
Task: 0221 task 4
Done: delivered - below-threshold scripted content returns normally with `needs_js: true` (fixed bool key on every URL object, false default, flows through every view and the passthrough); the hard error keeps only empty and placeholder-shell bodies (plain prose ≤ 20 runes) while scripts exist, its message hedged for the shell branch; the empty-no-script path stays `empty`; the A/B fixture returns the same content with and without the script tag; the full project gate is green and the tree clean
Blocked: -
## Work
- read: work/0247-needs-js-returns.runner/job.md, work/0221-m9-bounded-truths.architect/job.md (task 4), internal/read/extract.go, model.go, views.go, internal/cli/read.go, read_test.go, extract_test.go (pins and idioms), DESIGN §7 taxonomy row + payload example, DECISIONS 2026-11-28 row, work/0238-splitter-truths.runner/log.md (dispatch idioms)
- measured: shell candidates through the real pipeline (/tmp/0247 probe): loader/interstitial bodies 0/7/12/14 plain runes, "Please enable JavaScript…" 43, shortest real stub 65; html2md renders `<hr>` as `* * *` (plainBody-stripped, plain 0), readability drops an empty-cell table (md ""), a literal `---` lands in a code fence — the reviewer's syntax-as-prose corner is unreachable
- dispatch: 0248 needs-js-cases drafter -> delivered; all six contract cases plus the boundary pair frozen, case 8 pin correction recorded (link-heavy prose is content under the contract, not an error); vet red only on the not-yet-existing NeedsJS field, as a draft must be
- commit: ad5a9bb tests frozen - the contract cases red for their intended reasons
- dispatch: 0249 needs-js-impl writer -> delivered; extract.go carries the threshold split and the flag, model.go the Document key, cli/read.go needed no change; gate green on the runner's own run
- commit: ff9d0af the implementation
- dispatch: 0250 needs-js-review reviewer -> two findings, five uncovered cases
- commit: 7cfe994 review pins - the honest shell message red, view/passthrough/inline-script guards green (0251 drafter)
- dispatch: 0252 shell-message-fix writer -> delivered; the shell branch's message hedged, the empty branch and extractionFailure untouched
- commit: e3dc811 the hedged shell message
- dispatch: 0253 shell-message-fix-review reviewer -> clean on behaviour, one comment-only defect, three uncovered cases (two already pinned, one transcribed)
- dispatch: 0254 shell-noscript-pin drafter -> delivered; shell-shaped body without a script src returns unflagged, green today
- commit: d4dbe9f the guard pin
- ran: the project gate at every close and now: build, vet, gofmt clean, all packages ok
## Decisions
- Placeholder shell, operationalized (the task left it to measure and pin): plain prose ≤ 20 runes on a scripted page. Measured clearance both sides - shells 0/7/12/14 ("Loading", "Just a moment…", "Redirecting…", empty), the shortest real stub 43 - so 20 separates the loader class from any sentence-length content. Pinned at the cut: 20 -> exit 3, 23 -> exit 0 flagged.
- Writer scope extended with internal/read/model.go: the contract's writer files name extract.go and cli/read.go, but Document - where the needs_js key must live - is in model.go. The one-field addition is the task's necessary change, not a contract deviation; the reviewer's file set covers it.
- cli/read.go needed no change: exit codes are unchanged and a flagged URL returns through the existing single/multi flow; the file stayed in the writer's scope but untouched.
- Review finding 2 (plainBody's `-`/`=` gap letting thematic breaks count as prose) discarded, measured: html2md emits `* * *` for `<hr>` (already stripped, plain 0), an empty-cell table is dropped by readability, a literal `---` in `<pre>` lands in a fence - no real input reaches the claimed path. The reviewer judged from code with an assumed `---` render.
- Review finding 1 kept and fixed: the shell message claimed script-built text as fact for a body blip did extract - hedged to "likely built by scripts"; the empty branch (no body) and extractionFailure (no article) keep the unhedged wording, both honest by the clause's own terms and pinned.
- Pin correction (case 8, forced not silent): TestExtractNeedsJSPlainTextThreshold's link-heavy page - 311 plain runes measured, not the ~220 estimated - is content under the contract; rewritten from expects-error to expects-flagged-content, recorded in 0248's log and the test comment.
- 0253 review, comment-only defect (the shell branch's comment says "only the empty branch above states script-built text as fact" - extractionFailure also does): behaviour correct and both message pins green; recorded and closed per the cycle, no dispatch.
- 0253's other two uncovered cases skipped as already pinned: the shell cut's upper side (0248's 23-rune stub) and the inline-script guard (0251).
- The drafter/writer git split varied between dispatches (0248's drafter committed, 0251/0252/0254 left the tree for the runner); the runner verified and committed each time, so the record is consistent either way.
- Scratch removed: /tmp/0247, /tmp/0248, /tmp/0250, /tmp/0251, /tmp/0253.
