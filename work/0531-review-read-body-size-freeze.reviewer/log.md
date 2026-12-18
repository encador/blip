---
status: done
---
## State
Range: 184fbc15ad2c0204eca43301dad1bdaa3e9685c7..d90af68b0c921970022e548d916c72b7098e8be7
Blocked: -
## Work
- read: work/0531-review-read-body-size-freeze.reviewer/job.md
- read: work/0531-review-read-body-size-freeze.reviewer/log.md
- read: /tmp/pi-reviewer-0531-fk0a2yas/diff.patch
- read: internal/cli/help.go (lines 94-135, read `--help` multi-URL and view text)
- read: internal/cli/cli_test.go (lines 300-314 containsAnyFold; 478-497 anyParagraph)
- read: internal/read/extract_test.go (lines 1552-1563 sectionView; 1852-1865 checkCapBound)
- grep: internal/read/fetch_test.go, internal/cli/read_test.go, internal/cli/cli_test.go (helper definitions); internal/cli/skill.go (guide wording)
- limitation: internal/read/extract.go and internal/read/views.go not opened; the cascade and full_chars measurements (18/41, 33/27, 12/11, 178/84, 345/172, 39) are taken from the job and the test comments, not re-derived. Passthrough and marker arithmetic was checked by hand for the 18, 33 and 27 rune bodies and the 39-rune marker.
- limitation: internal/cli/read_test.go helpers (wantReadDirectSuccess, wantReadEntryArray, wantReadSectionEntry) and internal/cli/cli_test.go runHelp were not opened; their assertion strength is assumed from their names and call sites.
- limitation: no tests were run (none permitted); red/green status is taken from the job.
## Findings
- internal/cli/cli_test.go (patch hunk @@ -495, checkReadSizeAndStreamAdvice) - the facts are keyword bags over one blank-line paragraph using substring matches, so wrong semantics pass: "full_chars counts emitted runes; the complete body is shown" satisfies the "original selected-body rune count" fact, and the "lone" token matches "alone".
- internal/cli/cli_test.go (patch hunk @@ -495, multi-URL fact) - the exit check is `digit "0" && digit "7"` plus "stdout", "error", "array" anywhere in the paragraph, so a doc saying partial failure exits 7 and all-failed exits 0 passes; the exit codes are not pinned.
- internal/cli/cli_test.go (patch hunk @@ -495, one-failure fact) - the specific-exit alternative `digit "3" || "4" || "5"` accepts any paragraph containing a standalone 3, 4 or 5, so "one failed URL keeps its own exit" is not pinned.
## Uncovered
- material: `read.Extract` on "line1\nline2\n" (text/plain) at cap 10 must cut the body and set truncated; the subtest only pins cap 11. A regression that extends the final-LF exception to any one-over-cap body would pass today's checks.
- optional: `runCLI read --max-chars <full_chars-1>` on a single-URL raw markdown body (not the HTML fixture) should return a truncated body, pinning the CLI rerun boundary.
- optional: a single-URL failure (empty stdout, JSON error on stderr) with no full_chars key in the stderr object; the new no-key assertion covers only the multi-URL bad entry.
