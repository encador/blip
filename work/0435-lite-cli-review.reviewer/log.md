---
status: done
---
## State
Range: 24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6
Blocked: -
## Work
- read: work/0435-lite-cli-review.reviewer/job.md, work/0435-lite-cli-review.reviewer/log.md, /tmp/pi-reviewer-0435-hrot1kyz/diff.patch (full), internal/cli/cli.go, internal/cli/help.go, internal/cli/search.go, internal/cli/cli_test.go, internal/cli/search_test.go, Taskfile.yml, AGENTS.md, go.mod, go.sum, internal/cli/read_test.go (shared-helpers and help-content regions)
- limitation: internal/cli/search.go (runSearch/failSearch) - internal/search's Error.Kind set, Error.Reason, Envelope schema and Do's transport are neither in the read list nor in the patch; the kind-to-exit mapping, the fixed invalid_response structural message and the non-null [] invariant are judged from the job's measured facts, not from that source
## Findings
- none
## Uncovered
- material: valid organic DuckDuckGo Lite response through a local transport fixture, run `blip search nerdctl` - expect exactly one request, one stdout line with the exact query/results keys (title, url, snippet, truncated), quiet stderr, exit 0; no named test exercises a successful search, so an output-schema or extra-dial regression escapes.
- material: a recognized no-result organic response, run `blip search <query>` - expect exit 3, one stdout line with non-null `"results":[]` and empty stderr; the empty-success branch is untested.
- material: one run each with a 500/501 status, a 302, an 8 MiB body, a structural 200 challenge page and a cancelled/closed transport - expect exit 5 with respectively http_error/unexpected_redirect/too_large/invalid_response (status only, the fixed structural challenge message, no query/body/Location) and exit 4 unreachable for transport; every failSearch branch is untested.
- material: `--help`, `--version`, `search --help` and `read --help` with BLIP_SEARXNG_URL and other obsolete/ambient settings pointing at a counting trap - expect zero hits, byte-exact output and empty stderr; the no-dial rule for help/version is only asserted outside the named tests.
- material: exactly 500 runes, and stdin of exactly 64 KiB with padded Unicode/whitespace around the query, plus positional words including `-` (`alpha - beta`) - expect acceptance with one request echoing the literal or trimmed query; only 501 runes and 64 KiB+1 are pinned, so `>=` caps or treating an interior dash as stdin escapes.
