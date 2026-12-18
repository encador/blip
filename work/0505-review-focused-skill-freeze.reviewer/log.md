---
status: done
---
## State
Range: 7dc18af3d20280a4c428757acb28ac947c22df70..19a211e0f942793d10da05cd43253056221bba8a
Blocked: -
## Work
- read: /tmp/pi-reviewer-0505-qdyrqnws/diff.patch (full)
- read: work/0505-review-focused-skill-freeze.reviewer/log.md (initial stamp only)
- read: internal/cli/cli_test.go lines 240-320 (wantHelpFactCases, runHelpFactCases, containsAnyFold, reason const)
- read: internal/cli/read_test.go lines 2590-2650 (per-URL content bound case, wantAny/regexps harness)
- read: internal/cli/search_test.go lines 515-555 (runHelp users, stale/warning checks)
- grep: internal/cli/*_test.go for helper definitions (containsAnyFold, runHelp, wantAny, clearReadProxyEnv)
- limitation: cli_test.go outside the diff hunks and the TestCommandHelp body (after line ~170) was not read in full; runHelp body (line 40) not read. Findings on those hunks rest on the diff alone.
- limitation: no test run (addendum). Runner-reported failures (TestRootHelpCompactIndex, seven TestSkill) were not re-verified; judged from the diff only.
- limitation: wrapper description check is single-line (`^description:[ \t]*(.+)$`); a valid multi-line YAML description would fail. Candidate wrapper content not inspected.
- limitation: ANSI and PTY behaviour out of scope per the job.
## Findings
- internal/cli/cli_test.go TestSkillShowGuide, fact "bounded read" - `Contains(lower,"read") && (Contains "bounded" || Contains "--max-chars")` is unanchored; a guide that mentions "read" and "--max-chars" in unrelated sections passes without teaching a bounded read. Previous proximity regex is gone.
- internal/cli/cli_test.go TestSkillShowGuide, fact "max-chars is not JSON size" - `anyParagraph` requires only some paragraph with "json" plus "not"/"never"/"rather than"/"instead of"; not tied to --max-chars, so an unrelated JSON-negation sentence satisfies it.
- internal/cli/cli_test.go TestSkillShowGuide, fact "stdout and stderr" - `hasAnyWordFold(out,"stdout") && hasAnyWordFold(out,"stderr")` over the whole output; passes when both words appear anywhere, with no explanation of either stream.
- internal/cli/read_test.go:2609-2613 (per-URL content bound, regexps second entry) - literal pin "not a JSON size limit" replaced by `(not|never|rather than|instead of)[^.]{0,120}json` in either direction; any "not" before "JSON" in the sentence run passes, so the frozen read-help pin is weaker than before.
## Uncovered
- material: TestSkillConflictAndIO mixed cases (`mixed conflict and IO/install|remove`) assert only that both paths appear in the message; no status is associated with either path. A message that names both paths without the conflict or io status passes.
- material: every failure case calls wantMessagePathStatus only for the other path. The failing path's own status is never asserted, including `claude parent regular file/install` (expects skill_io for the Claude path). A message dropping the failing path's status passes.
- material: forbidden-symlink conflict on the Claude side is covered only for remove (`claude symlink at wrapper/remove`). Input: install with no shared conflict, Claude wrapper replaced by a symlink to a regular file, sentinel claude present. Expected: skill_conflict, shared installed, symlink preserved and target untouched. Install's Lstat path for Claude is otherwise unpinned.
- optional: failure messages with the shared path skipped or conflicting while Claude is absent on remove (`claude` absent, shared foreign, op remove). Expected: remove reports shared conflict and claude absent with no skipped status.
- optional: help paragraph checks accept hedged text ("may", "might") for partial-success warning and safe retry in install/remove leaf help; a help text stating "retry may not be safe" passes the `retry`+`safe` co-occurrence check.
