---
status: done
---
## State
Range: 7af92558dbde41c0fd7a6369cc226420d22c7348..8026e88c6972a877e834ffad7e7d0cbebc3537f4
Blocked: -
## Work
- read: /tmp/pi-reviewer-0494-gnm96nhw/diff.patch
- read: work/0494-review-search-quotes-bare-freeze.reviewer/job.md
- read: work/0494-review-search-quotes-bare-freeze.reviewer/log.md
- read: internal/cli/cli.go (review head)
- read: internal/cli/search.go (review head)
- read: internal/cli/help.go (review head)
- read: internal/cli/cli_test.go (lines 150-229, TestCommandErrors and helpers; diff hunks at top)
- read: internal/cli/search_test.go (lines 1-375 and 315-355; diff hunks through the ordering and pass-through tests)
- read: internal/cli/read_test.go (lines 1-60, shared helper context only)
- limitation: search_test.go lines 375-end (TestSearchSiteOperatorRejected tail, ordering, help content) read only via the diff hunks; no unchanged cap rows elsewhere in that tail were inspected.
- limitation: the shell-quoting guidance and single-line warning cannot be judged against implementation (help.go is pre-patch and red by design); judged from test text only.
- limitation: shell parser acceptance is out of scope for Go tests and was not run (no execution by reviewer).
## Findings
- none
## Uncovered
- material: a literal quote in the middle of a word, e.g. argv `ab"cd` or stdin `don"t`, expected exit 2, empty stdout, invalid_flag with the doubleQuoteMsg. Every quote row starts or ends with a quote, so a regression that only checks leading or trailing quotes would pass the table.
- optional: quote-free over-cap inputs (501 runes of é with no quote; 64 KiB+1 of stdin with no quote). The diff replaced these rows rather than keeping them, so the 500-rune and 64 KiB messages are now pinned only with a quote present.
- optional: `search -- '"x"'`, a literal quote after the flag terminator, expected exit 2 with doubleQuoteMsg and empty stdout.
- optional: stdin of exactly 64 KiB whose final byte is `"` (not overflow), expected exit 2 with doubleQuoteMsg, showing the cap boundary does not reject it as too large.
