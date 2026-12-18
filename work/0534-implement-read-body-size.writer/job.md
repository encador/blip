---
agent: writer
mode: source
files:
  - internal/read/extract.go
  - internal/read/model.go
  - internal/read/slug.go
  - internal/read/views.go
  - internal/cli/help.go
  - internal/cli/skill.go
---

## Why

Task 3 only: exact decoded pass-through defaults when they fit; full_chars distinguishes emitted from uncapped selected body; read help/guide accurately teach budget and streams. Test freeze reviewed through b024c55. Runner gate measured expected reds only; source must turn them green without edits to tests.

## Do

Reuse extraction/defaultPayload and cap paths. Retain the decoded pass-through string alongside the existing normalized chunks, distinguish from HTML using its guaranteed nonempty body, count original decoded runes, and if <= maxChars attach that original byte-for-byte (including CRLF and missing final LF). Keep decoding/BOM stripping, whitespace-only empty, JSON invalid UTF-8 replacement, markdown sniff, IDs/fences/views, caps and all preview assembly/omission markers. If pass-through goes through preview, set truncated when the existing cascade reports omission or the result differs from original; keep the existing last-LF overshoot when the cascade returned the entire body unchanged, not a new budget exception. HTML preview and exact render must not change. Reuse joinedTotal/join rules to report the full assembled HTML count with terminator, without rendering a second body or duplicating the join count; keep counting linear. In sectionPayload count selected chunks (deduplicated, document order, no preamble or unselected sections) before drawEntries/content allocation, then fit exactly as before. Add `full_chars` as int to the existing optional contentData so it is present on success even marker-only or zero, absent in outline/links/failures. `chars` remains emitted runes including markers. No new CLI policy, budget field, or non-Task-3 changes.

In helpRead and skillGuide explain full_chars and normal exact rerun for unchanged content, --section requiring extra metadata budget; never suggest reading stdout for a single failure or claiming only 3/4/5 (blocked target can be 2). A successful URL includes array-only or marker-only results, and multi-URL wording applies after argument validation. Use the following pinned clauses (case, wrapping, backticks not significant): `full_chars counts runes in the complete selected body before the cap`; `for a default read, rerun with --max-chars set to full_chars`; `--section needs extra budget for metadata`; `one successful URL returns a one-element JSON array on stdout`; `one failed URL leaves stdout empty and writes a JSON error to stderr with its specific exit status`; `multiple URLs return a JSON array on stdout in input order`; `check error.code on each failed entry`; `exit 0 if any URL succeeds`; `exit 7 if all URLs fail`. Avoid suggesting the JSON object is sent with an exit status: connect the final clause to the failed invocation in context. Can share identical stream clauses if that reduces drift; keep read reference vs guide distinct, preserve existing relevant help facts, and leave skill operation behavior/wrapper alone.

Run `GOPROXY=off GOSUMDB=off task check` offline. Scratch under /tmp/0529/0534. No commits; do not touch frozen tests.

## Read

- work/0511-read-stress-followups.architect/job.md: Task 3 contract only.
- The six allowed source files, relevant frozen cases in `internal/read/extract_test.go` and `internal/cli/{read,cli}_test.go`.

## Done when

Green offline gate with unchanged frozen tests; report changes/check results in log.

## Stop if

The scoped public contract cannot be met without another source path or changing a frozen test; document what failed, do not expand scope.
