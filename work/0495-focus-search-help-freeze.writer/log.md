---
status: done
---
## State
Base: 65e41c885e8410eda09ab922d127909e828cc432
Done: Updated only internal/cli/search_test.go and internal/cli/cli_test.go: added mid-word argv `ab"cd`, restored the quote-free over-cap rows while retaining the quote-bearing rows and ordering cases, consolidated help wording checks in TestSearchHelpContent with direct warning-to-guidance adjacency, made invalid-input help compare against ordinary search help, and dropped duplicated composed-help wording checks while retaining the existing verbatim composition check. task check measured only intended reds; focused green controls all pass.
Blocked: -
## Work
- read: work/0495-focus-search-help-freeze.writer/job.md - job instructions
- read: work/0495-focus-search-help-freeze.writer/log.md - stamped base and working log
- read: AGENTS.md - project gate and test conventions
- read: internal/cli/search_test.go - scoped search tests to edit
- read: internal/cli/cli_test.go - scoped CLI/help tests to edit
- read: work/0491-reject-search-double-quotes.architect/job.md - Task 1 approved messages and help/shell/script wording
- read: work/0493-freeze-search-quotes-bare-help.writer/job.md and log.md (beyond ## Read) - confirmed prior freeze scope and base 7af9255 without running git
- read: work/0494-review-search-quotes-bare-freeze.reviewer/job.md and log.md (beyond ## Read) - confirmed material mid-word quote gap, duplicate help checks, and quote-free cap row restoration request
- read: internal/cli/help.go, internal/cli/search.go, internal/cli/cli.go (beyond ## Read) - inspected current pre-M27 help/validation output to verify red/green baseline reasons
- changed: internal/cli/search_test.go - added `ab"cd` single positional case to TestSearchDoubleQuoteRejected; restored quote-free `over 500 runes` and `oversized stdin` rows (64 KiB+1) beside the quote-bearing cap rows in TestSearchInvalidQueryBeforeHTTP; renamed/refocused TestSearchHelpWinsOverInvalidInput to compare invalid-input help byte-for-byte with ordinary search help; kept TestSearchSiteOperatorOrdering collision rows; consolidated search-help warning-own-line, direct-guidance adjacency, guidance count, and stale/obsolete checks in TestSearchHelpContent and removed duplicate top-level counts/composition assertions.
- changed: internal/cli/cli_test.go - removed duplicated warning/guidance/obsolete wording assertions from TestComposedHelp, retaining the existing Cut composition check that pins the search section verbatim once in top-level help plus header/read/retired/proxy checks.
- ran: `gofmt -l internal/cli/search_test.go internal/cli/cli_test.go` -> no output
- ran: `task check` (captured in /tmp/0495-focus-search-help-freeze.writer/task-check.txt) -> build/vet/format clean; cli package failed only intended reds: TestBareHelpMatchesHelpFlag (bare usage exit 2), TestSearchSiteOperatorRejected/* 13 rows (old site diagnostic), TestSearchDoubleQuoteRejected/* 7 rows incl. quote_inside_a_word (reached missing-pool diagnostic), TestSearchHelpContent (old site-only line present; new warning/guidance absent). egress/read/search packages ok.
- ran: `go test ./internal/cli -count=1 -run '^(TestSearchInvalidQueryBeforeHTTP|TestSearchSiteOperatorOrdering|TestSearchSiteOperatorPassedThrough|TestSearchProxySelectionCanceled|TestSearchProxyInvalidWinners|TestSearchProxyRetiredNamesIgnored|TestSearchProxyPerCallOverride|TestSearchProxyMalformedNoProxy|TestSearchHelpWinsOverInvalidInput|TestComposedHelp|TestVersionPrintsBuildInfo|TestCommandErrors|TestCharDeviceErrorIsJSON)$' -v` (captured in /tmp/0495-focus-search-help-freeze.writer/green-controls.txt) -> PASS all green controls, including both quote-free and quote-bearing cap rows, cap-ordering collision rows, pass-through, invalid-input help precedence, composed-help composition, proxy guards, bare-command error controls, and version/error output.
