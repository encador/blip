---
status: done
---
## State
Range: ef04b1c06b04e1f12274e5754282dff271a3567b..5db869edbc6e240f016fedb71c400f68ce3bb8b7
Blocked: -
## Work
- read: work/0483-review-final-url-help-pin.reviewer/job.md, work/0483-review-final-url-help-pin.reviewer/log.md, /tmp/pi-reviewer-0483-r2g6unph/diff.patch, internal/cli/read_test.go, internal/cli/cli_test.go, internal/cli/help.go
## Findings
- none
## Uncovered
- material: scratch read-help text containing `final_url is the resulting URL without userinfo` (and, in a second run, `..., userinfo redacted`); run `TestReadHelpContent/final_url`; expected pass on both regexps — help.go at head omits final_url so the row is red and no named test exercises the merged alternation's accept path, meaning a regression back to ANDing the two phrasings would be invisible.
- optional: scratch read-help text with `final_url` only in unrelated flag prose (no destination or userinfo phrasing); run the focused subtest; expected errors on both regexps, confirming the looser alternation admits no false positive.
- optional: scratch read-help text `final_url is the destination URL with userinfo stripped`; run the focused subtest; expected the merged regexp to match while the unchanged destination regexp errors, showing which half still constrains acceptable phrasings.
