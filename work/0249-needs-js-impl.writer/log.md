---
status: done
---
## State
Base: ad5a9bb5b41b7a17899634b2d5c287b1e984a999
Done: the needs_js contract is implemented - a below-threshold scripted body with more than 20 plain runes returns normally with `needs_js: true` on the document; an empty or ≤20-rune shell body with scripts keeps the needs_js error; the empty-no-script path stays empty; the fixed key is present and false on every URL object. The frozen suite and the full project gate pass.
Blocked: -
## Work
- read: work/0249-needs-js-impl.writer/job.md — the task, file scope and acceptance
- read: work/0249-needs-js-impl.writer/log.md — the stamped Base and empty log
- read: work/0221-m9-bounded-truths.architect/job.md — task 4, the contract and case list
- read: work/0247-needs-js-returns.runner/job.md — the runner job
- read: work/0248-needs-js-cases.drafter/log.md — the measured fixtures (A/B article 305 plain runes, loader 7, shell 20, stub 23, link-heavy 311) and the frozen case expectations
- read: internal/read/extract.go — buildExtraction's threshold block, plainBody, extractionFailure, articleMarkdown, document
- read: internal/read/model.go — Document, the new fixed key's home
- read: internal/read/views.go — defaultPayload and the shared views, confirming document() is the one payload shell every view fills
- read: internal/cli/read.go — the single/multi flow and exit mapping, confirming no change was needed
- read: internal/read/extract_test.go — the frozen needs_js/empty/taxonomy cases and the 20/23-rune boundary pair
- read: internal/cli/read_test.go — the frozen CLI needs_js cases, multi-URL shape and key-presence assertions
- read: DESIGN.md §7 — payload example (`needs_js`) and taxonomy row
- read: DECISIONS.md — the 2026-11-28 needs_js entry
- changed: internal/read/model.go — added `NeedsJS bool \`json:"needs_js"\`` to Document with no omitempty, and the comment naming it a fixed bool key
- changed: internal/read/extract.go — added `shellMaxRunes = 20` with its measured provenance; added `needsJS` to extraction; rewrote the threshold block so empty/shell scripted bodies keep the error, empty unscripted bodies stay empty, and a below-threshold scripted body with content returns flagged; document() stamps the flag on every view
- changed: work/0249-needs-js-impl.writer/log.md — this log
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> green: build and vet clean, gofmt no hits, all packages ok (cli, read, search, egress, instance, config, runtime, state)

## Notes
- No measured value was assumed beyond the drafter's pipeline measurements quoted above; the shell cut is inclusive at 20 plain runes, matching the frozen 20-error / 23-return boundary.
- Per the writer job's no-git rule, no git command was run and no commit was made; the commit and tree check remain the runner's.
