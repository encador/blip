---
status: done
---
## State
Range: ad5a9bb5b41b7a17899634b2d5c287b1e984a999..ff9d0af1967e05c015c38defdf8cb8604b1017d1
Blocked: DECISIONS.md 2026-11-28 and DESIGN.md §7 not opened: the reviewer addendum forbids them although the job's Read list names them; the contract is taken from the job's Why and work/0221 task 4. Nothing else stopped the run.
## Work
- read: /tmp/0250/diff.patch
- read: work/0250-needs-js-review.reviewer/job.md
- read: work/0221-m9-bounded-truths.architect/job.md
- read: internal/read/extract.go
- read: internal/read/model.go
- read: internal/read/extract_test.go (grep, then offsets 196-235 and 566-605)
- read: internal/cli/read_test.go (grep, then offsets 125-175, 289-378)
- grep: internal/read/extract.go for line numbers of the thresholds, shell message and plainBody
## Findings
- internal/read/extract.go:141 - the shell branch returns "the page has almost no text; its content is built by scripts" for a body blip did extract (<=20 runes, e.g. the pinned "Waiting for the app." in TestReadNeedsJSPlaceholderShellStaysError); the frozen rule says the message never claims script-built text for an extracted body. The empty branch (line 135) has no extracted body, so it is not the defect.
- internal/read/extract.go:809 - plainBody's strip set omits '-' and '=', so thematic breaks, table delimiter rows and list dashes count as prose; a scripted body made only of such syntax above 20 runes (e.g. eight <hr>s rendering "--- --- ..." = 31 runes) passes the shell cut at line 140 and returns exit 0, needs_js true, with syntax as content, against the comment at line 132 that syntax carries no text. Judged from the code, not run.
## Uncovered
- Scripted article (the needsJSArticlePage(true) fixture, 305 runes). Action: read --outline, then read --links, then read --section "Version 2.4". Expected: exit 0 on each; every view payload carries "needs_js": true alongside its own view fields. Pinned today only on the default view (TestReadNeedsJSReturnsContent); the job's case 6 shape assertion covers the default view only.
- Passthrough body: Content-Type text/plain; charset=utf-8, body "Release notes are plain text." (no script possible). Action: read, then read --outline. Expected: exit 0, content verbatim, "needs_js": false present on both. No test checks the key on the passthrough payload (TestReadNeedsJSKeyPresentAndFalse is HTML only).
- Scripted page (script src) whose article holds eight <hr> elements and no text. Action: read. Expected under the rule that syntax carries no text: exit 3 needs_js, not exit 0 with flagged dash content. Measure through the pipeline before pinning (html2md output for <hr> is unverified); this is the finding's case.
- Page with an inline script only (no src): <div id="root">Loading</div><script>render()</script>. Action: read. Expected: exit 0, content "Loading", "needs_js": false. Pins that the flag and the shell error key on script src alone; no test covers an inline-only script. Honest only as the contract's src rule; not a defect of this patch.
- Scripted page whose only article text is one unbroken 21-rune token (no spaces, no markup). Action: read. Expected: exit 0, needs_js true, the token as content. Pins the rune-count cut at its upper side; the existing boundary pins use spaced prose.
