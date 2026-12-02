---
status: done
---
## State
Base: 71954e2cbe47de43f5e867e538fb4ffeade00c71 (dev)
Done: job delivered — task 1 (runner 0300) delivered and squashed
  (a652872); my closing re-audit clean: gate green, the byte-diff of
  all seven help outputs against the captured pre-fix texts shows
  only the six named lines changed, doctor untouched.
Remaining: —
Tree: dev, clean at the closing commit.
Blocked: —
## Work
- approval: job and log committed (4eebf46).
- task 1: runner 0300 on task/0300-help-truths; drafter 0301 (six red
  cases + freeze goldens), writer 0302, reviewer 0303 (5 findings),
  triage drafter 0304, writer 0305, slice reviewer 0306, drafter 0307
  (rep pin); delivered; squashed as a652872.
- closing re-audit: gate green; live byte-diff of all seven spellings
  before/after — the search exit-5 line, the !! sentence, the example
  line, read's exit-5 line, the header 5-row and the instance
  exit/--image lines are the only changes; every corrected claim
  re-read against DESIGN §5–§7/§9.
## Decisions
- task 1, outcome delivered: the runner measured my job's own example
  suggestion false — stock SearXNG's stackoverflow shortcut is `st`,
  not `!so` (upstream sear/settings.yml grepped); its `:de !st` choice
  accepted. The same lesson as the five defects: an unmeasured
  suggestion in the plan; caught by the loop this time.
- the runner's `http_error` addition to read's exit-5 line accepted —
  DESIGN §7 pins it, the CLI emits it, and the acceptance bar ("none
  omits a cause its command can emit") demanded it; extends, not
  contradicts.
- the reviewer's remaining findings closed by the runner with recorded
  reasons (codes named with triggers generalized under them; instance's
  exit 2 in the header's global row; the header 5-row an examples
  row); the slice review confirmed both changed lines.
