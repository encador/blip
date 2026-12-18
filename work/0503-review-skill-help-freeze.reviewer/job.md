---
agent: reviewer
files: []
---

## Why

M28 test-freeze review, not source. Baseline `task check` passed. Runner's uncached gate at the freeze built/vetted/formatted successfully, all unrelated tests passed, and only TestRootHelpCompactIndex and seven TestSkill methods failed at existing composed root or missing dispatch; root bare/help/unknown-with-help equality and command reference controls stayed green. Review the assertions and fixtures for contract, false positives, overconstraints, and substantial accidental complexity; for this larger freeze prioritize the new public-boundary cases and whether simpler representative fixtures can keep the protection.

Settled outcomes: root bare/--help/unknown --help are the same compact help with search/read/skill, only --help and --version globals and command-help/skill-show pointers. Search/read keep useful command details including output, exit/partial, proxy/targets, quote and bound; shared pipeline/workflow moves to the Markdown guide. Skill and skill --help match an index; leaf --help operates on neither filesystem nor network. Help and guide are plain in capture with no HOME or valid proxy. Malformed/extra leaf CLI returns exit 2 JSON invalid_flag; unrecognized skill subcommand unknown_command. Guide covers search → choose → bounded read, query rules, view choices, budget not JSON-size, truncated/final_url, stdout/stderr/status and per-entry errors at exit 0. Wrapper name/trigger and fixed full-output/no-filter instruction. Install shared then Claude only if executable detected (never invoked); remove both; exact regular wrapper ownership, both forbidden symlinks/nonregular/foreign preserved, no rewriting identical; filesystem errors take precedence; errors name both paths and each outcome, including partial mutation or exact skip reason. No tests may touch the actual home/network or depend on a new dependency. ANSI color is tested in required artifact PTY acceptance outside this Go freeze. Contract does not require arbitrary layout/prose beyond exact wrapper instruction, two menu surfaces, and user-specified literals/statuses.

## Do

Review `d459c2ca414f20e1315b4d252db5e51f8d218dc0..4167edb725e659dbdb20fd0ffcfef50bcf2c7277` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0503-38isceib/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
