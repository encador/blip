---
status: working
---
## State
Base: 8923965 (m7-single-runtime closed, tree clean at open)
Done: phase 0 (contract edits, 97f2afa); task 1 — absolute cap (runner 0174, squashed 06863ae)
Remaining: tasks 2–7 (content-type branch, heading unwrap, tables, browser-shaped reads, search envelope, engine pruning); milestone close
Tree: clean, dev
Blocked: none
## Work
- approved and opened: log to `status: working`, Base 8923965; job and log committed 85a8e6c
- phase 0: contract set for M8 committed 97f2afa — DESIGN §5/§6/§7/§8/§11/§13 (absolute cap, content-types block with `unsupported_type`, browser-shaped read headers with the pinned Chrome UA, six-key envelope with hostless-URL drops, engine pruning pins, PDF and uTLS deferrals), DECISIONS 2026-11-27 ×9, PLAN M8 row open
- task 1: runner 0174 dispatched on task/0174-abs-cap; delivered (drafter 0175/0178/0181/0183, writer 0176/0179/0182, reviewers 0177/0180); audit green (tree clean, gate run by me, commits match log); squashed 06863ae, branch deleted
## Decisions
- task 1 (absolute cap): delivered — one cascade, no per-view variant survived review; outline entries drop whole, never cut; links cut text-first with the URL kept whole; composed markers are two lines (whole-item form first, tail cut last); the at-cap item-fit convention resolved to the pre-existing M3 charged-terminator pin (0182's block was my runner's own mis-derived pin, corrected without code change); rank.go `splitParagraphs` four-backtick blindness is pre-existing `--for` chunking surface — noted for task 4's fold-in, which owns rank.go
