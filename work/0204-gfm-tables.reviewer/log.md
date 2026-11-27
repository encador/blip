---
status: done
---
## State
Range: ad01bb43997b5e0e1d198c0f9b7e587c894d03ad..6590d458df428c2eb6a80b04996ec5e86acc8b29
Verdict: frozen cases judged covered by the named tests (static read, nothing run); two findings below for runner triage.
Blocked: -
## Work
- read: /tmp/0204/diff.patch
- read: work/0204-gfm-tables.reviewer/job.md
- read: internal/read/extract.go, internal/read/rank.go (full)
- read: internal/read/extract_test.go (top 1-1306; 1360-1380; 4960-5380: the 0201/0202 block and forView)
- read: work/0201-gfm-tables.drafter/log.md, work/0202-fence-atomic.drafter/log.md
- read (third-party, in scope): html-to-markdown/v2@v2.5.2 convert.go, converter/convert.go, converter/escape.go, converter/register.go (EscapedChar, UnEscaper), plugin/table/table.go, 2_collect.go, 3_render.go, plugin/commonmark/commonmark.go (list at 155), plugin/commonmark/handle_render.go, render_break.go, plugin/base/base.go (handleTextTransform, postRenderUnescapeContent)
## Findings
- internal/read/rank.go:165 - the row rule keys on line shape, not table-block membership: a prose line starting with a raw pipe is split as a row. Stock output keeps a prose '|' raw (base.go postRenderUnescapeContent drops the escape placeholder; escape.go has no handler for '|'), so `<p>Pick one:<br>| a | b |<br>| c | d |</p>` becomes three --for units where it was one; the contract scopes rows to a table block. Extract content is unchanged. Static reading, not measured.
- internal/read/extract.go:565-569 - the table plugin keeps its default NewlineBehaviorSkip (table.go collectTableContent returns nil on a newline; 3_render.go returns RenderTryNext), so a table with a multi-line cell (`<br>`, two `<p>`), a list, heading, hr, blockquote or nested table, or role="presentation", falls to the tr fallback (table.go renderFallbackRow): rows become blank-line-separated paragraphs with cells run together, no GFM line. The comment at extract.go:558-561 says a table renders as GFM; D6's collapse persists for these tables and no frozen case covers them.
## Uncovered
- Single row over the cap: a table whose one body row has a 1000-rune cell, --for on a word in that row: the row is one whole passage over 900 runes, never cut mid-line, and neighbouring rows pack separately. The frozen rows are all ≤184 runes.
- Fenced block with pipe rows: a `<pre>` whose content has `| a | b |` lines around a blank line, --for on a word in the block: the block is one atomic unit, the blank line and pipe lines are content. No frozen fixture carries a pipe inside a fence.
- Headless table page: no heading, a table of eight long rows, --for on a word in them: passages come from packParagraphs with an empty heading, each starts with a whole row, each ≤900 runes, no heading line prepended.
- role="presentation" layout table, default view: Extract content has no `|` line for it; each row is its own paragraph with cell text run together. Nothing pins this output; the expected shape is unstated by the contract.
- Table with a caption: `<table><caption>Totals</caption>` followed by rows, --for on "totals": the caption renders after the last row as its own paragraph unit, not joined to the last row line.
