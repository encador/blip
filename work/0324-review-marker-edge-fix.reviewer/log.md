---
status: done
---
## State
Range: 1c97b7fc70a45214064692240dbeaf4b521dbc27..cdc3a01e78b962f69003693587159ebf82e2b71c
Blocked: -
## Work
- read: /tmp/pi-reviewer-0324-bazlsw4k/diff.patch
- read: internal/read/extract.go (full, at review head; blockText/markerShape at 502-560, fenceOpen/fenceClose/fenceIndent)
- read: internal/read/extract_test.go (lines 1-1278, 7210-7290, 7340-7660, 7990-8300; greps for fence/indent/CRLF/pin names)
- read: internal/read/slug.go (lines 640-870: capCutOne, capBlocks, hasFence)
- read: internal/read/rank.go (lines 60-320: packParagraphs, firstLine, splitParagraphs, rankingText)
- limitation: none of the two-pin fixtures' measured numbers were re-run; the finding below is derived by hand from fenceIndent/fenceOpen and capCutOne's rune cut, not measured.
- limitation: the patch touches no test file; pins TestExtractForFenceMarkerProseTrim and TestExtractCapIndentedInlineSpanKeepsIndent are read at review head only.
## Findings
- internal/read/extract.go:539 (markerShape branch of blockText) - the keep-indent rule is justified by a rune cut inventing a fence, but it only protects indents fenceOpen refuses (4+ spaces). With 1-3 leading spaces, `" ```long inline text ... ```"` (text/markdown or a headingless body) at cap 15 is cut by capCutOne (slug.go) to `" ```long inline"`, which fenceOpen accepts as an opener. Base emits `"```long inline"`, also an opener, so this is unfixed rather than a regression.
## Uncovered
- Headed section: `"## Head\n\n    ```long inline text ...```\n"` at a cap whose rune cut lands after `"```long"` - heading kept, span line keeps its four spaces, no emitted line is fenceOpen-accepted.
- --for view: `"    ```npm install``` installs it.\n\nTail text\n"` with ForQuery "install" - the passage keeps the four-space indent on the span line, "Tail text" is a separate passage, no line reads as a fence.
- Headingless body `"    ```long inline text ...```\n"` at cap 4 - the kept prefix is whitespace only and trims to empty; content is the marker alone, no fence-shaped line, truncated true.
- --for view on CRLF `"    Keep this.\r\n```\r\ncode\r\n```   \r\n\r\nTail\r\n"` with ForQuery "code" - the passage's first prose line is trimmed, the CRLF opener and the closer with trailing spaces stay byte-for-byte, and "Tail" is its own passage.
