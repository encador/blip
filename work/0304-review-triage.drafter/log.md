---
status: done
---
## State
Base: 1dcebeeb131b4ee4752980257ff23a5254027b22
Done: both corrections transcribed in the two named files; exactly the two corrected tests red for the intended reasons, the rest of internal/cli green (215 pass / 2 fail), whole-suite green outside internal/cli, build/vet/gofmt clean. Not committed - the commit is the runner's step under this role's rules; the exact subject/body is ready in the report.
Blocked: -
## Work
- read: work/0304-review-triage.drafter/job.md (the contract: two corrections, stop-if on a shortcut/settings.yml contradiction)
- read: work/0303-help-truth-review.reviewer/log.md (the findings being triaged: help.go:93 `!so`, help.go:152 http_error omission)
- read: work/0304-review-triage.drafter/log.md (opened at status: working, Base stamped)
- read: internal/cli/search_test.go (1530-1640: case comment, bangEngines, keepsEngine, exampleBangs)
- read: internal/cli/read_test.go (2015-2052: case comment, causes table, pdf assertion)
- read: internal/cli/help.go (60-160: helpSearch's Common forms block, helpRead's exit-5 line)
- read: internal/instance/settings.yml (whole file: 12 keep_only entries, no shortcut keys - so no settings.yml contradiction with the measured map; the job's stop-if does not fire)
- read: internal/cli/cli_test.go (containsAnyFold, 1017-1024)
- read: internal/cli/read.go (29, 266-267: exitReadUpstream=5 covers CodeHTTPError)
- grep: DESIGN.md `http_error` -> line 469 "| `http_error` | non-2xx final status | 5 |", matching the fourth cause
- changed: internal/cli/search_test.go - replaced the hand-invented bangEngines map (gh/so/wp) with the measured upstream spellings (gh, st, su, ubuntu, mdn, br, pe, wci, goc; mankier has no shortcut; so and wp dropped), and rewrote both comments to cite the upstream master searx/settings.yml and to record that `:de !so` resolves to no engine while `:de !st` is the real shortcut. Assertion structure untouched.
- changed: internal/cli/read_test.go - added the fourth required cause `{name: "a non-2xx final status (http_error)", markers: []string{"http_error", "non-2xx", "status"}}` to the causes table and extended the case comment with the 0303 finding (read.go:266 maps read.CodeHTTPError to exit 5). Nothing relaxed: redirect/unsupported/PDF/too_large markers untouched.
- ran: `go test ./internal/cli/ -run 'TestSearchHelpExampleBangsAreKeptEngines|TestReadHelpExitFiveNamesItsDesignCauses' -v` before the edit -> both PASS (baseline), `!so` logged as resolving to stackoverflow true
- ran: same after the edit -> both FAIL for the intended reason; measured
  - search fixture lint: `runHelp(t,"search","--help")` -> example bangs `[gh images so]`; `internal/instance/settings.yml` keep_only -> 12 entries `[google cse google cse images github stackoverflow superuser askubuntu mdn mankier brave brave.images pexels wikicommons.images]`; `!gh`->github true, `!images`->images true, `!so`->"so" false -> "the query-syntax example bang !so resolves to engine \"so\", which the embedded keep_only set does not keep"
  - read fixture lint: `helpExitEntry(t,"read",<read --help>,"5")` -> `"5 policy error: a refused cross-site redirect (redirect_blocked), an unsupported media type led by pdfs (unsupported_type) or a body over the internal cap (too_large)"`; no `http_error`/`non-2xx`/`status` -> "read's exit-5 entry does not name a non-2xx final status (http_error)"
- ran: `go test ./internal/cli/ -count=1 -v` -> 215 `--- PASS`, exactly 2 `--- FAIL` (the two corrected cases), nothing else red
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no gofmt hits
- ran: `go test ./... -count=1` -> only `FAIL github.com/encador/blip/internal/cli`; config/egress/instance/read/runtime/search/state all ok
- noted: `work/0303-help-truth-review.reviewer/log.md` was already modified in the tree before this job started; I did not touch or commit it
