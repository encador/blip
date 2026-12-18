---
agent: writer
mode: tests
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
  - internal/cli/cli_test.go
---

## Why

Separate tests-only correction before implementation: independently verified freeze red for required behavior. Review confirmed the advice keyword bags accept reversed exits and wrong metric definitions. Reduce duplicated checks while keeping all approved cases, including the existing mixed control.

## Do

Replace broad checkReadSizeAndStreamAdvice with concise, table-driven normalized phrase/semantic assertions on both surfaces, not synonym lists. The intended wording can use common clauses, e.g. `full_chars counts runes in the complete selected body before the cap`, `for a default read, rerun with --max-chars set to full_chars`, `--section needs extra budget for metadata`, `one successful URL returns a one-element JSON array on stdout`, `one failed URL leaves stdout empty and writes a JSON error to stderr with its specific exit status`, `multiple URLs return a JSON array on stdout in input order`, `check error.code on each failed entry`, and explicit paired clauses `exit 0 if any URL succeeds` / `exit 7 if all URLs fail`. Punctuation/technical formatting may be normalized simply; pin semantic associations, don't require a whole paragraph. Don't require a 3/4/5-only claim (per-URL exit 2 is possible). Record expected phrases for source.

Simplify the duplicated schema cases: section counting only needs a single layer; prefer building on the existing CLI section selection/cap table with the same reverse+duplicate args for roomy and metadata-does-not-fit rows, and use existing mixed success, array-only exact key sets, and no-section controls. No extra multi-URL case; existing mixed test's exact failure key check already covers absence. Preserve HTML/Markdown previews, exact raw cases and controls; trim redundant diagnostics/assertions/comments where evident. Decode the extraction full_chars field into an integer (reject missing/null/fraction), and rerun HTML using the actual reported size once checked against measured 178. Keep the final-LF exception control. No optional external scenarios. No product edits or commits. Preserve measured baseline outcomes. Offline only (GOPROXY=off GOSUMDB=off); scratch /tmp/0529/0532.

## Read

- The three allowed files; use the existing test idioms.
- work/0511-read-stress-followups.architect/job.md — only Task 3 and common smoke limits.

## Done when

Offline `task check` still builds and reports the same expected categories of reds, with no unrelated red; log exact advice constraints and measurements/results.

## Stop if

New tests cannot observe the approved behavior through the existing public surface.
