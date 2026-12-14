---
status: done
---
## State
Base: cbf3c6f9410c97f2647ec2236d0661fc8cbd7ee4
Task: 0443 task 1
Done: delivered — acceptance green (task check plus all controlled cases on the built candidate); review triage closed
Blocked: -
## Work
- read: work/0444-site-and-proxy-failover.runner/job.md, log.md
- read: work/0443-site-and-proxy-failover.architect/job.md (task 1 section, edit scope, acceptance)
- read: DESIGN.md §6 (frozen site: rules), DECISIONS.md 2026-12-14 M24 entry
- read: internal/cli/{search,search_test,help,cli_test,cli}.go, internal/cli/read_test.go (helpers), internal/proxyconfig/config.go (diagnostics)
- freeze: new tests in internal/cli/search_test.go (rejection, ordering, pass-through) and TestComposedHelp assertions in internal/cli/cli_test.go; verified red-for-the-right-reason (rejection cases surfaced the missing-pool proxy diagnostic or a canceled search attempt; pass-through/ordering already green), commit c943d59
- implement: internal/cli/search.go one removable check (`hasSiteOperator` after the size checks, before `resolveProxy`) + internal/cli/help.go one composed search-help line; gate green; commit efb3605
- verify: controlled CLI cases on the freshly built ./bin/blip (task build; `--proxies` before `--`): all rejection forms exit 2 with the fixed diagnostic and empty stdout; `website:`/URL-with-`site:`-path reach the missing-pool proxy diagnostic; both help spellings exit 0, empty stderr, limitation line exactly once; help wins over invalid proxy values with no secret leak
- dispatch: 0445 reviewer (agentScope both) -> no defects; 3 material coverage gaps, 2 optional cases; log at work/0445-site-reject-review.reviewer/log.md, records committed 05bf1a0
- fix: pinned the three material gaps as test-only additions (exactly-once help line, two-dash boundary, help wins over site-tainted query); gate green; commit 08f04fc
- commit: c943d59 freeze tests; efb3605 implementation; 08f04fc review edge pins; 05bf1a0 review dispatch records
## Decisions
- Tests frozen first and committed separately (c943d59 red, efb3605 green); the source change did not rewrite its acceptance.
- One shared check (`hasSiteOperator`) for argv and stdin: both feed one joined query string, so one code path serves both, per the contract's "same test" rule.
- Field test is `strings.Fields` + strip exactly one leading `-` + case-insensitive `site:` prefix; bare `site:` matches by prefix. Two leading dashes are outside the frozen rule ("one leading `-`") and pass — pinned after review.
- Ordering pinned by exact-message assertions: a missing winning pool gives the query diagnostic (proves the check runs before proxy resolution); a usable trap pool gives the same rejection with zero trap accepts (proves no SOCKS/DNS/HTTP); the rune-cap and 64 KiB diagnostics still win over the site check.
- Help wording: `Specifying a site with site: is not supported.` — one composed line in helpSearch; the composed top-level document carries it verbatim (pinned exactly once after review).
- Reviewer's optional cases closed with evidence, not new dispatches: stdin+dash composes the same single check path already pinned by separate stdin-field and one-dash cases; `--no-proxy` composition adds nothing over the usable-pool cases, which already prove rejection fires when proxy resolution succeeds.
- Tester skipped: the changed behavior is local query validation with no egress in any scripted path; an exploratory pass could only replay the same controlled rejections and help checks, and acceptance forbids live provider traffic.
- Operator-error incident during smoke (recorded for honesty): the first built-candidate smoke ran a stale ./bin/blip (`task check` builds with `go build ./...`, which does not refresh bin/blip) and I misplaced `--proxies` after `--`, so the exclusion case became a direct live DuckDuckGo query that returned exit 0. No user pool was touched and no code change resulted; all controlled acceptance runs used the freshly built binary with flags before `--` and involved no network. The stale-binary result incidentally confirms the pre-change binary lacked the rejection.
- Bin/ artifacts are untracked (ignored); tree clean at delivery.
