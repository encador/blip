---
status: done
---
## State
Range: not stated in job; patch at /tmp/0024/diff.patch
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0025-review-t0024.review/job.md
- read: /tmp/0024/diff.patch
- read: internal/cli/cli.go (patched tree, for hunk surroundings)
- read: internal/cli/search.go is the new file as shown in the patch
- read: internal/cli/search_test.go
- read: internal/search/search.go
- read: internal/testutil/testutil.go
- read: internal/cli/cli_test.go
- read: internal/cli/config_test.go
- not read: work/0024-cli-search-retry.worker/job.md (task job that produced the diff; excluded by the reviewer addendum although the review job's Read list names it)
- not read, outside boundary: config.Resolve; search.sanitiseResult, search.unknownBangs and the Truncated/humanised fields (other files in internal/search). Hunks depending on them are judged only on the call sites.
## Findings
- internal/cli/cli.go:131 - SetInterspersed(false) stops top-level parsing at the first word, so globals after a non-search command are no longer parsed: `blip read --help` gives not_implemented exit 2 (was usage, exit 0); `blip instance --help` gives unknown_command (was usage); `blip doctor --version` gives exit 4 no_url (was version); `blip doctor --url http://x` with nothing configured gives exit 4 (URL ignored; was stub exit 2); `blip read x --bogus` gives not_implemented, not invalid_flag. Breaks the M1 pins in the Do list (global --help/--version, doctor resolution-before-stub, unknown flag = invalid_flag); no frozen case passes a global flag after a non-search word.
- internal/cli/search.go:188 - the external-bang fallback prints se.Status, but search.Do returns KindExternalBang without setting Status (internal/search/search.go, Do). A 3xx with no Location yields "external bang redirect (status 0) not followed".
- internal/cli/cli.go:152 - the top-level --url check runs before dispatch (cli.go:163), so `blip --url=garbage search --help` and `blip --url=garbage search --version` exit 2 invalid_flag instead of printing text; search's own --help/--version are never reached. The Do list says `blip search --help` is always text.
- internal/cli/search.go:97-102 - the comment says the post-command --url "wins", but a bad pre-command --url is rejected at cli.go:152 before the override is considered. Comment and behaviour disagree.
## Uncovered
- `blip read --help`, `blip instance --help`, `blip doctor --url http://x` (nothing configured): expected M1 usage exit 0, usage exit 0, stub exit 2; no frozen case puts a global flag after a non-search command word.
- `blip --url=garbage search --help`: expected text on stdout, exit 0 (per "search --help always text"); patch gives exit 2 invalid_flag. Not pinned.
- `blip search --time-range "" x`: expected exit 2 invalid_flag (Changed, empty value rejected at search.go:109); only "hour" is pinned.
- `blip search "!!g" x` against an instance answering 302 with no Location: expected exit 2 external_bang naming the 3xx status; not pinned, and the patch prints "status 0" (search.go:188).
- Human mode, instance returns an unresponsive entry with one element, e.g. [["brave"]]: expected a warning for brave; patch prints "blip: unresponsive engine brave: " with a trailing ": " (search.go:217 joins an empty slice). Not pinned.
