---
status: working
---

## State

Base: 13b7dcd (branch dev)
Done: approval; job committed; phase 0 contract edits committed
(7a706f8) — DESIGN §3/§6–§9/§11 revised, eleven DECISIONS entries, PLAN M9
row open; the project gate green at the phase-0 tree.
Remaining: phase 0 commit, tasks 1–8 (budget → passthrough → splitter →
needs_js → egress/creds → search → doctor → instance), milestone close.
Tree: clean at base (the untracked `blip` binary predates the job);
integration branch dev; no instance running.
Blocked: nothing yet.

## Work

- 2026-11-28: job drafted from the verified stress-test + two deepseek
  verification runs; approved; committed.
- 2026-11-28: phase 0 — the contract edits, the DECISIONS entries, the
  PLAN M9 row; gate green; committed 7a706f8.

## Decisions

- Budget model: shared payload cap, navigation-first (user decision,
  overriding my per-field recommendation — the flag's assumed behaviour
  won).
- needs_js: return content with a flag, error only for shells (user
  decision; the flag is the future chromedp escalation hint).
- Lean cut line: setext, h1-level, base-href, image-links, no total
  read/probe deadlines — documented limitations, no code.
