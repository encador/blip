---
status: done
---
## State
Range: d459c2ca414f20e1315b4d252db5e51f8d218dc0..4167edb725e659dbdb20fd0ffcfef50bcf2c7277
Blocked: -
## Work
- read: work/0503-review-skill-help-freeze.reviewer/job.md
- read: /tmp/pi-reviewer-0503-38isceib/diff.patch (full)
- read: internal/cli/cli_test.go (full, review head)
- read: internal/cli/read_test.go (lines 2523-2673 at review head; hunk context only)
- read: internal/cli/search_test.go (lines 504-563 at review head; helper context only)
- read: work/0503-review-skill-help-freeze.reviewer/log.md (stamped range)
- grep: helper/line locations in internal/cli (*_test.go) for citations
- limitation: TestSkillShowGuide guide prose is checked against the Markdown guide source, which was not supplied; I cannot judge whether the window regexes are satisfied by the real guide or by incidental sentences.
- limitation: no implementation source (cli.go, skill/help code) was supplied; root help layout, menu/flag block parsing, and the exact message format for conflict/skip outcomes are judged from the tests only.
- limitation: menuLabels/globalFlags parsing against the real root help layout is unverified (no help source).
## Findings
- internal/cli/cli_test.go:1185-1187 (TestSkillConflictAndIO) - outcome check is `strings.Contains(msg, "installed"|"removed")`, which a message such as "claude: not removed" or "uninstalled" satisfies, so a wrong Claude outcome passes.
- internal/cli/cli_test.go:666 (TestSkillHelpOffline, leaf help) - requires partial-failure prose matching a regex over leaf help; this wording is not in the settled contract (leaf help must only be offline and plain), so any rewording of leaf help fails.
- internal/cli/cli_test.go:766 (TestSkillInvalidInvocations) - requires the unknown-subcommand message to contain "blip skill --help"; the hint text is not settled (only unknown_command is), so it overconstrains the message.
- internal/cli/cli_test.go:750 (TestSkillInvalidInvocations) - pins `skill --help=maybe` (menu, not a leaf) as invalid_flag; settled rule covers malformed leaf CLI only, and the root `--help=false` is pinned as usage in TestCommandErrors, so the menu-level code is unsettled.
- read_test.go:2608-2612 (TestReadHelpContent, per-URL content bound) - pins the literal "not a JSON size limit"; settled says the budget is not JSON-size, not this phrase; the regexp and the flags-row wantAny already cover the per-URL budget, so the literal is extra prose pin.
- internal/cli/cli_test.go:598 (wantSkillWrapper) - description check is substring `read`/`search`/`web` in frontmatter; "already" or "thread" satisfies the trigger check, so the trigger is not really verified.
- internal/cli/cli_test.go:703-723 (TestSkillShowGuide "each URL error even at exit 0") - each of errorEach, exitZero, errorAtZero is evaluated over the whole guide, so the fact passes when different sentences mention per-URL errors and "exit 0"; the guide need not teach the rule together.
## Uncovered
- material: install with shared absent and Claude executable present but ~/.claude/skills/blip a regular file: expect shared "installed" and Claude skill_io naming both paths and the shared outcome. Would catch a regression that stops processing or reports shared as not installed after a later Claude failure (partial mutation). Remove analogue: shared wrapper removed, then Claude wrapper foreign: expect shared "removed" in the conflict message. No existing case has shared mutate before a Claude failure.
- material: Claude-side forbidden destinations (Claude wrapper as symlink to outside file, Claude skill directory symlink, Claude wrapper as directory) for install and remove: expect skill_conflict, symlink and target bytes preserved, shared outcome named. Every conflict fixture currently touches only the shared path; an implementation that follows Claude-side symlinks would pass.
- optional: install where shared is byte-identical (unchanged) and Claude wrapper foreign: expect message with shared "unchanged" and Claude skill_conflict.
- optional: remove with shared absent and Claude foreign: expect shared "absent" in message and Claude skill_conflict with no deletion.
