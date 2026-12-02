---
status: done
---
## State
Range: f9de63ad4717e0d8da076e94731cbcdfc4d925bb..bf8391eb5977a6431387f89a7cb931146daba04b
Blocked: - (no shell here, so the acceptance gate was not run by the reviewer)
## Work
- read: /tmp/0303/diff.patch
- read: work/0303-help-truth-review.reviewer/job.md, work/0303-help-truth-review.reviewer/log.md
- read: work/0299-help-truths.architect/job.md (task 1 contract, named by the job)
- read: internal/cli/help.go (whole file)
- read: internal/cli/search.go (150-225), internal/cli/read.go (255-275)
- read: internal/search/search.go (160-255)
- read: internal/read/fetch.go (172-188), internal/read/model.go (44-54)
- read: internal/cli/cli_test.go (1040-1380), internal/cli/search_test.go (196-221, 1380-1630), internal/cli/read_test.go (2015-2065), internal/cli/instance_test.go (975-1025)
- grep only: internal/cli/{instance,down,cli,doctor}.go, internal/instance/{instance.go,settings.yml}, internal/read/{fetch,extract}.go, internal/cli/instance_test.go (--image/down pins), internal/cli/search_test.go (external_bang pins)
## Findings
- internal/cli/help.go:152 - read's exit-5 line omits http_error, which read emits at exit 5: fetch.go:199 returns CodeHTTPError for a non-2xx final status and read.go:266 maps it to exitReadUpstream (5). The line names three causes and no help text may omit a cause its command emits.
- internal/cli/help.go:152 - "a body over the internal cap (too_large)" names one of two too_large triggers: extract.go:764-765 also returns too_large for a page with more than maxStartTags (50000) start tags, which is not a body size. The parenthetical reads as body-only.
- internal/cli/help.go:152 - "a refused cross-site redirect (redirect_blocked)" names one trigger of redirect_blocked: fetch.go:181 returns it for the sixth hop ("at most 5 redirects are followed"), and fetch.go:313-317 for a redirect with a missing or unparseable Location. Neither is cross-site.
- internal/cli/help.go:93 - the example `:de !so` rests on `so` resolving to stackoverflow, which no file in the repo pins: settings.yml has no shortcut key, and search_test.go:1551 asserts the mapping by name only. The stock shortcut is not verifiable from the files given; my unverified recollection is that stock SearXNG uses `st` for stackoverflow. If so, `!so` warns as an unknown bang on the managed instance, the defect this patch removes. Needs measuring against the pinned image.
- internal/cli/help.go:201 - down's exit line lists 0 and 4 only, yet down exits 2 for an unknown or refused flag such as `--image` (instance.go:93 via exitError; pinned by instance_test.go:443) and for unexpected arguments. The same section's --image line says down rejects it. up's line also omits 2 (instance.go:49, 55). The architect's contract (0/4) omits 2 as well, so this is the no-omitted-cause bar, not a contract mismatch.
## Uncovered
- `blip read https://<host>/r1` where r1..r6 are same-site 302 hops (each Location the next path): expected exit 5, error.code redirect_blocked, message "at most 5 redirects are followed", no stdout. read's exit-5 line names only the cross-site cause.
- `blip --help` 5-row says "blocked redirect" under 5. Then `blip search '!!g x'` against a 302 to a foreign host: expected exit 2 external_bang (search_test.go:214 pins the code, no test ties the header row to search's per-command mapping), and `blip read` of a cross-site 302: expected exit 5 redirect_blocked. The row is correct only for read; for search the same redirect is 2 or 4.
- `blip read <url>` where the page has 50001 `<i>` start tags and the body is well under 5 MiB: expected exit 5, error.code too_large, message "more than 50000 start tags", empty stdout. read's exit line says "a body over the internal cap" and does not cover this trigger; no CLI-level case found in read_test.go.
- `blip search ':de !so string formatting'` through a blip-managed instance (embedded settings.yml): expected a result envelope with query "string formatting", unknown_bangs empty, and no stderr warning. No test resolves the example's bang; the bang-to-engine step is a name mapping (search_test.go:1549-1577). Needs a live or pinned SearXNG.
- `blip search '!!g x'` against a 302 whose Location is the instance's own host: expected exit 4 unexpected_redirect, not exit 2. The `!!` sentence says exit 2 for a third-party 302 only, and the foreign-host case is the one pinned (search_test.go:214); the same-host branch (search.go:244-246) has no CLI-level pin for a `!!` query.
