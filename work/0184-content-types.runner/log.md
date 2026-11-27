---
status: done
---
## State
Base: 1ef24851c5328e8be6c73ef0e5585c8596f6388b
Task: 0173 task 2
Done: delivered — the content-type branch is landed, every frozen case green, the project gate and the task's own acceptance greps green
Blocked: -
## Work
- read: work/0184-content-types.runner/job.md, work/0173-m8-defects.architect/job.md (task 2), DESIGN.md §7 content-types block + taxonomy row, DECISIONS 2026-11-27, internal/read/{extract,model,slug,views,fetch}.go, internal/cli/read.go, internal/read/extract_test.go
- dispatch: 0185 drafter -> 11 cases frozen (8-case list + threshold corners), 7 failing for the intended reason; follow-up pinned octet-stream refusal + unrecognized-header HTML regression; second follow-up pinned the for-view headless-passage defects; third follow-up corrected the single-newline for-pin to the uniform cascade
- commit: 2104764 frozen case suite (8 intended failures)
- dispatch: 0186 writer -> buildExtraction branches on declaredMediaType before html.Parse; buildPassthrough (decodeBody, no guard, no thresholds, empty body empty); text/markdown feeds splitSections; CodeUnsupportedType in model.go; exit-5 wiring in cli/read.go — tree matched scope exactly
- run: acceptance myself — gate green, branch precedes html.Parse (extract.go:66 vs :85), 5 MiB cap untouched in fetch.go
- commit: 9e1f8c2 the branch
- dispatch: 0187 reviewer -> 6 findings, 5 uncovered; measured: outline null (real), #-first-line plain body over cap vanishes (real), cut-path blank-line insertion after a # line (real); nested-fence section split and charset meta-sniff and markdown preamble indent = pre-existing machinery shared with the HTML path (discarded)
- commit: 24b74ab review pins (3 failing + 1 green normalization pin)
- dispatch: 0188 writer -> buildPassthrough initializes outline []; capCutOne takes headed, only the section-item path splits a heading line
- commit: b41bbd2 review fixes
- dispatch: 0189 reviewer (fix slice) -> HTML-neutral claim upheld; one new finding: forPayload's headless preamble passages still got the guard (measured: --for on text/plain, #-first-line passage over cap vanishes to the marker alone)
- commit: 32912ec for-view pins (2 failing + 1 green composition pin)
- dispatch: 0190 writer -> capCascade routes firstHeaded; passage carries headed; writer added a fill variant, recorded as a deviation
- judgment: the fill is the per-view cap variant the architect's stop-if refuses (task-1's frozen case 2 pins the line-boundary cut; one cascade) — the drafter's pin that demanded it was a wrong case after dispatch, corrected in place per the triage rule
- commit: c56f7c8 corrected pin (uniform line-boundary cascade)
- dispatch: 0190 writer amendment -> fill removed, firstHeaded kept; gate green
- commit: a2e562e heading guard follows item nature, one uniform cascade
- dispatch: 0191 reviewer (fix2 slice) -> no defects: all findings are compositions of pinned rules (fence-shell, whole-passage drops, exact-fit boundary) or cosmetic join artifacts; discarded per the composition rule
- run: final acceptance — gate green, acceptance greps green, tree clean
## Decisions
- Scope extension, twice: the fix rounds needed internal/read/slug.go (the shared cascade) beyond the architect's named writer files — the defects live in the cascade the passthrough rides and the contract demands the cascade work for passthrough bodies; recorded here rather than escalated, the change is HTML-neutral by measurement.
- "Unrecognized types keep today's pipeline" (DESIGN) read as: a Content-Type value with no "/" is not a media type — HTML pipeline; a valid media type outside html/text/json (application/octet-stream measured) refuses unsupported_type. Both pinned.
- Reviewer corners discarded, with evidence: the nested-fence section-split defect (```` outer holding ```go) is identical on the HTML path today (measured: HTML analogue yields a `comment` section from inside a fence) — a latent splitSections defect shared by both branches, out of task-2 scope, "fences atomic as ever" holds; the charset meta-sniff (a text body quoting <meta charset> in its first 1024 bytes with no charset parameter transcodes) is decodeBody's pre-existing machinery and the contract's "charset-decoded" names the pipeline's decoder; the markdown preamble indentation trim is splitSections' pre-existing shape. All three are noted here for the architect's audit; none is a task-2 regression.
- The drafter's for-view single-newline pin froze a fill-into-the-next-line cut that contradicts the task-1 frozen cascade and the one-cascade rule; corrected in place as a wrong case after dispatch (new test commit), and the writer's fill variant removed — the writer's honest deviation record is what surfaced it.
- Final reviewer findings (0191): the headless oversize-fence passage keeps a zero parent entry while its content is marker-only — the shell-less analogue of the pinned headed passage cut to its heading-only shell, an honest marker, discarded; the remaining corners are pure compositions of already-pinned rules, covered by the existing representative pins.
