---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 4 of work/0173-m8-defects.architect/job.md owns rank.go, and its
## Why names one pre-existing surface: `splitParagraphs` toggles fences on
any ``` prefix, blind to four-backtick blocks. Measured by the runner
(scratch probe, this task): a section carrying an oversize
four-backtick fence (opened by ```` because the code contains an inner
``` line and a blank line, >900 runes) is split mid-fence by `--for` —
the returned passage opens on the fence's inner tail with no opening
fence. The fix (runner decision): splitParagraphs tracks fences by
length via the existing `fenceStart`/`fenceEnds` helpers, so a
four-backtick block is atomic like a three-backtick one.

## Do

Add one failing test case to `internal/read/extract_test.go` only,
joining the 0201 block's idiom:

`TestExtractForFourBacktickFenceAtomic` — a page whose single section
carries an oversize (well over 900 runes) fenced code block that
renders as a four-backtick fence (code content containing an inner ```
line and a blank line forces html2md to the longer run — measure it),
plus a short trailing paragraph carrying the query term.

Assert, from a measured post-fix run (run the article through the same
stock converter the writer will use if needed, but the fix here is pure
rank.go — you can reason it: with `fenceStart`/`fenceEnds` tracking,
the whole fence is one split unit):

- the `--for` result never contains a passage that opens mid-fence: no
  returned passage's first line is a fence-body line (pin what the
  buggy run actually returns so the failure today names the leak);
- the whole fence stays one unit: the passage carrying it contains
  both the fence's opening and closing delimiter lines and the inner
  ``` line (still inert), even though it exceeds passageRunes — a
  fence stays atomic;
- the trailing-paragraph passage stays separate from the fence.

Measure the fixture first (rendered content shape, what `--for`
returns today) and pin assertions that fail for exactly this reason
today and pass with the length-matched fix. Keep the fixture
constructible: html2md may prefix the fence body's first line with a
``` run when the code contains a bare ``` line (measured) — pick code
content whose render is clean, or pin the render as measured either
way. Do not commit.

## Read

- `internal/read/rank.go` — splitParagraphs (the buggy toggle),
  fenceStart/fenceEnds (the length-matched helpers, with their exact
  semantics)
- the 0201 block in `internal/read/extract_test.go` — fixtures and
  the `forView` idiom
- AGENTS.md pipeline traps

## Done when

- the case is pinned from a measured run and fails today for the
  fence-split reason alone
- the rest of the package stays exactly as the 0201 freeze (4 intended
  reds, all else green) and nothing outside the test file changed

## Stop if

- the fixture cannot reach the buggy path (e.g. html2md will not emit
  a clean four-backtick fence) — report the measured renders you tried
