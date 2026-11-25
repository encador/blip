---
status: done
---
## State
Range: d9a341c..362163c
Blocked: -
Verdict: the frozen cases are satisfied (TestReadSectionEmptyValueRefused traced: `--section ""` gives sections [""], the trimmed loop refuses with invalid_flag and exit 2). The boundary is untouched: the patch changes only the readView comment and a new loop in readView; no other hunk.
## Work
- read: /tmp/0087/diff.patch
- read: internal/cli/read.go
- read: internal/cli/read_test.go
## Findings
- internal/cli/read.go:170 - the refusal trims, but the accepted value is not: `--section " service "` passes the padded string to the selection (read.go:180, `Sections: sections`). Whether it selects the service section or exits 3 no_section is decided by read.ExtractView, which I was not given, so this is unsettled. Positional URLs and stdin lines are trimmed before use, which suggests the same here.
## Uncovered
- `read --allow-private --section "" <dead URL>`: expect exit 2 invalid_flag, not 4 unreachable (refusal precedes fetch). TestReadSectionEmptyValueRefused uses a live page, so it cannot tell a pre-fetch refusal from a post-fetch one.
- `read --allow-private --outline --section "" <page>` (and `--section "" --links`): expect exit 2 with the "cannot be combined" message naming --outline and --section, not the empty-value message. Exclusion tests cover only outline+links.
- `read --allow-private --section service --section "   " <page>`: expect exit 2 invalid_flag, stdout empty. A blank among valid repeats.
- `read --allow-private --section " service " <page>`: outcome unpinned (selects service, or exit 3 no_section). Ties to the finding above.
- `read --allow-private --for "   " <page>`: not refused (the --for check tests only ""), so it ranks against blanks; no test pins exit 2 or exit 3 no_match. read.go:98 says "empty" for both --for and --section, but only --section trims.
