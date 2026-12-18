---
agent: writer
mode: source
files:
  - internal/cli/help.go
  - internal/cli/skill.go
---

## Why

Fix two measured public help/guide discrepancies before delivery. `task check` was green at last implementation, but isolated built-candidate root advertised `text for help, skill, and version` despite install/remove JSON and included a separate Streams section outside the compact index contract. The guide's displayed command `blip read --max-chars 8000 <url>` fails `/bin/sh -n -c` with status 2 because the angle placeholder is parsed as redirection. Other guide read-view examples also use angle metacharacters.

## Do

- Root: delete the extraneous Streams block only. Keep usage, the same three labels/descriptions, existing global flags, and pointers; search/read command references keep their useful stream and exit details.
- Guide: demonstrate user-copyable CLI syntax with an illustrative HTTPS URL (say substitute the result URL) rather than literal angle metavariables in shell examples. Show `--max-chars` for the default read and view examples (`--outline` then `--section` with an illustrative quoted heading or id, `--links` separately). Keep the rest of the approved facts (quote/site distinction, per-URL content budget not JSON-size, truncation, preserve status, stderr JSON errors and partial successful output). Clarify that `final_url` is checked on entries that produced content and failed entries have `error`; remove redundant phrasing in query/exit guidance without losing those facts. Show syntax that can be checked offline (`/bin/sh -n`), never run example commands against the network.
- No ownership/dispatch/color implementation or test changes; test freeze remains and runtime will pin compact root and valid guide examples independently.

## Read

- `internal/cli/help.go`: `helpDocument` only; `internal/cli/skill.go`: `skillGuide` only.
- `internal/cli/cli_test.go`: guide and root freeze, read only. `AGENTS.md`: gate.

## Done when

- `task check` green; root no separate Streams block; every shown successful workflow example is valid shell syntax, not an angle-redirection placeholder; no changed paths outside these source files and this job's log. Record results.

## Stop if

- Contract or scope prevents the existing frozen suite from passing; do not rewrite tests.
