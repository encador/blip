---
agent: writer
mode: source
files:
  - internal/read/slug.go
  - internal/read/views.go
  - internal/read/extract.go
  - internal/cli/help.go
  - internal/cli/skill.go
---

## Why

Source-only follow-up to reviewed interim implementation. The offline gate is green after the two intentional older assertion corrections. The HTML default path currently allocates a second chunks slice and walks the same runes twice to get the count assemble already measured. The guide still says unconditionally that Read prints an array and errors go to stderr, before listing exceptions; read help repeats shape/single-failure advice. Correct these without changing output semantics beyond the text edits.

## Do

Keep existing cap/cascade/joins/marker behavior, but reuse assemble's computed uncapped joinedTotal for HTML (e.g. return it alongside content/truncation from the internal helper; raw previews ignore that total). No new count algorithm, no unnecessary extra traversal or rendered body. Raw exact/preview and section paths retain their settled behavior. Fix nearby stale source comments describing defaultPayload and its data keys (current comment inverts the cascade use). Stream advice: remove the guide's unconditional `Read prints one array...` sentence, scope stderr advice to the appropriate cases, and clearly distinguish after argument validation single success (array), single failure (empty stdout and JSON stderr; the process returns the specific exit), and multi (one entry per URL, errors inline; 0 partial/success, 7 all failed). Keep each frozen clause in TestSkillShowGuide/TestReadHelpFullCharsAndStreams, phrased in natural text, without a duplicate account of the same single/multi decisions or examples not needed for guide usage. Mention exact/complete unchanged default content at the full_chars cap and extra --section metadata budget; keep existing matrix of view keys and charges in help. Rendering/runtime otherwise unchanged, including skill wrapper and operations. No test edits, no commits. Offline `GOPROXY=off GOSUMDB=off task check`.

## Read

- The five allowed source files; tests `internal/cli/{cli,read}_test.go` for frozen text priorities.
- work/0511-read-stress-followups.architect/job.md — Task 3 only.

## Done when

The gate is green and changes solve only these confirmed review/runner issues.

## Stop if

The correction would require a test edit or work outside scope; log evidence.
