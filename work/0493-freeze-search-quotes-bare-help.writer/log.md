---
status: done
---
## State
Base: 7af92558dbde41c0fd7a6369cc226420d22c7348
Done: Extended internal/cli/search_test.go and internal/cli/cli_test.go to pin M27 quote/site diagnostics, pass-through, cap ordering, search/top-level help wording, bare help identity, and explicit false/-- usage; task check measured intended reds with all green controls passing. No source changes, no commits.
Blocked: -
## Work
- read: work/0493-freeze-search-quotes-bare-help.writer/job.md - job instructions
- read: work/0493-freeze-search-quotes-bare-help.writer/log.md - existing log/stamped base
- read: work/0491-reject-search-double-quotes.architect/job.md - Task 1 exact messages and help/shell/script wording
- read: AGENTS.md - project gate and test conventions
- read: internal/cli/cli.go - dispatch, help/version/usage paths
- read: internal/cli/search.go - current query validation order and diagnostics
- read: internal/cli/help.go - current search/top-level help text
- read: internal/cli/search_test.go - existing boundary tables/helpers to extend
- read: internal/cli/cli_test.go - existing help/command-error tests to extend
- read: internal/cli/read_test.go (partial, beyond ## Read) - inspected existing clearReadProxyEnv/readProxyPool/newReadSOCKS helpers before reusing them
- read: Taskfile.yml (beyond ## Read) - verified task check stages and that it does not rewrite bin/blip (bin/blip mtime remained 09:35 before the 09:40 gate)
- changed: internal/cli/search_test.go - updated siteOperatorMsg to revised site diagnostic and added doubleQuoteMsg; added quote rejection table (positional variants and padded multiline stdin) with single-line JSON/fixed-message/exit assertions; added both-triggers site case; added quoted-query+bad-pool search help cases; added quote-bearing inputs to rune/stdin cap cases; added test/don't/typographic/plain-stdin pass-through cases; pinned new warning line/own-line count/shell-script guidance in search and top-level help.
- changed: internal/cli/cli_test.go - replaced siteHelpLine with searchWarningLine and shell/script guidance constants plus exact-line helper; updated TestComposedHelp for the new warning once on its own line and approved examples; added TestBareHelpMatchesHelpFlag byte identity with --help (exit 0/empty stderr, missing pool env); replaced nil usage row in TestCommandErrors with --help=false, --version=false, and -- usage cases while retaining version/unknown flag/unknown command guards.
- ran: `gofmt -l internal/cli/search_test.go internal/cli/cli_test.go` -> no output (clean)
- ran: `task check` -> build/vet/format clean; test stage failed only intended red cases (evidence /tmp/0493-freeze-search-quotes-bare-help.writer/task-check.txt): TestBareHelpMatchesHelpFlag (bare exit 2 usage instead of help), TestComposedHelp and TestSearchHelpContent/query_warning_and_shell_guidance (old help lacks new warning/examples, keeps old site-only line), TestSearchSiteOperatorHelpWins/site_query, quoted_query, site_and_quote (same old help), TestSearchSiteOperatorRejected/* including both_site_and_quote (old site-only message instead of revised diagnostic), TestSearchDoubleQuoteRejected/* all six cases (reached missing-pool diagnostic instead of quote diagnostic). Other packages ok.
- ran: `go test ./internal/cli -count=1 -run '^(TestSearchInvalidQueryBeforeHTTP|TestSearchSiteOperatorOrdering|TestSearchSiteOperatorPassedThrough|TestSearchProxySelectionCanceled|TestSearchProxyInvalidWinners|TestSearchProxyRetiredNamesIgnored|TestSearchProxyPerCallOverride|TestSearchProxyMalformedNoProxy|TestVersionPrintsBuildInfo|TestCommandErrors|TestCharDeviceErrorIsJSON)$' -v` -> PASS all green controls (incl. blank/quote-caps, quoted+site cap ordering, test/don't/typographic/plain stdin pass-through, --help=false/--version=false/-- usage, proxy guards/help wins)
