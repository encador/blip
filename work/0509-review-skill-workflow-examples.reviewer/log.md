---
status: done
---
## State
Range: 7a78f0722c323dc894023d3ab284dfe4d507bd2e..ad9fd2150b1b5d5cbcd6b282d512182e9dfe3534
Blocked: -
## Work
- read: work/0509-review-skill-workflow-examples.reviewer/job.md
- read: /tmp/pi-reviewer-0509-qnt62dn0/diff.patch
- read: internal/cli/help.go
- read: internal/cli/skill.go
- read: internal/cli/cli_test.go (lines 1-146, 580-650)
- read: work/0509-review-skill-workflow-examples.reviewer/log.md
- limitation: read/search implementation not in the read list; the guide's example flag combinations (`--outline`/`--section`/`--links` each with `--max-chars`) are judged against the command help text in internal/cli/help.go only, not the parser.
- limitation: search-side rejection of `site:` is not verifiable from the named files; the finding below relies on the settled rule and the diff, not on observed behaviour.
## Findings
- internal/cli/skill.go (diff, guide "## Search" paragraph) - the old text "`site:` is not allowed" was replaced by a bare prohibition ("do not use `site:`"); the guide no longer states that site: inputs are rejected, which the settled guide rule requires. An agent reading the guide cannot tell that a site: query fails rather than being ignored.
## Uncovered
- material: `skill show` example lines (`blip read --outline --max-chars 8000 …`, `--section "Example Heading" …`, `--links --max-chars 8000 …`) are not parsed or run by any test; a later edit that makes an example illegal (e.g. combining two views) would pass TestSkillShowGuide. Input: extract each `    blip ...` line from `skill show` output; action: pass each through the CLI parser with an offline, non-network argument set; expected: none exits 2 with unknown_flag or mutually-exclusive errors.
- material: no test asserts the guide states that site: queries are rejected; TestSkillShowGuide "site rule" passes on "do not use site:" alone. Input: `skill show` output; action: inspect the Search paragraph; expected: it says site: input is rejected, matching the search help behaviour.
- optional: `blip read --section "Example Heading" --max-chars 8000 <url>` with a heading containing spaces and quotes is not exercised for quoting in the guide; a shell-quoting variation test would confirm the example survives `sh -c` word splitting as one argument.
