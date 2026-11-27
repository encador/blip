---
status: working
---
## State
Base: 8923965 (m7-single-runtime closed, tree clean at open)
Done: phase 0 (contract edits, 97f2afa); task 1 — absolute cap (06863ae); task 2 — content-type branch (d148731)
Remaining: tasks 3–7 (heading unwrap, tables, browser-shaped reads, search envelope, engine pruning); milestone close
Tree: clean, dev
Blocked: none
## Work
- approved and opened: log to `status: working`, Base 8923965; job and log committed 85a8e6c
- phase 0: contract set for M8 committed 97f2afa — DESIGN §5/§6/§7/§8/§11/§13 (absolute cap, content-types block with `unsupported_type`, browser-shaped read headers with the pinned Chrome UA, six-key envelope with hostless-URL drops, engine pruning pins, PDF and uTLS deferrals), DECISIONS 2026-11-27 ×9, PLAN M8 row open
- task 1: runner 0174 dispatched on task/0174-abs-cap; delivered (drafter 0175/0178/0181/0183, writer 0176/0179/0182, reviewers 0177/0180); audit green (tree clean, gate run by me, commits match log); squashed 06863ae, branch deleted
- task 2: runner 0184 dispatched on task/0184-content-types; delivered (drafter 0185, writer 0186/0188/0190, reviewers 0187/0189/0191); audit green (gate run by me, branch-before-parse and the upstream 5 MiB cap verified); squashed d148731, branch deleted
## Decisions
- task 1 (absolute cap): delivered — one cascade, no per-view variant survived review; outline entries drop whole, never cut; links cut text-first with the URL kept whole; composed markers are two lines (whole-item form first, tail cut last); the at-cap item-fit convention resolved to the pre-existing M3 charged-terminator pin (0182's block was my runner's own mis-derived pin, corrected without code change); rank.go `splitParagraphs` four-backtick blindness is pre-existing `--for` chunking surface — noted for task 4's fold-in, which owns rank.go
- task 2 (content-type branch): delivered — a header value with no `/` is HTML pipeline, a valid media type outside html/text/json refuses `unsupported_type` (both pinned); the drafter's for-view fill-into-next-line pin was the per-view variant my stop-if refuses, corrected in place and the writer's fill removed; the runner's slug.go scope extension is accepted (the defects lived in the shared cascade, measured HTML-neutral); three discarded reviewer corners are pre-existing machinery, not regressions — the latent nested-fence `splitSections` defect (identical on the HTML path) is worth folding into a later task that owns slug.go
