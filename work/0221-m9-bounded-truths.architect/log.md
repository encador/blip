---
status: working
---

## State

Base: 13b7dcd (branch dev)
Done: approval; job committed; phase 0 contract edits committed
(7a706f8) — DESIGN §3/§6–§9/§11 revised, eleven DECISIONS entries, PLAN M9
row open; the project gate green at the phase-0 tree.
Remaining: tasks 4–8 (needs_js → egress/creds → search → doctor →
instance), milestone close.
Tree: clean at base (the untracked `blip` binary predates the job);
integration branch dev; no instance running.
Blocked: nothing yet.

## Work

- 2026-11-28: job drafted from the verified stress-test + two deepseek
  verification runs; approved; committed.
- 2026-11-28: phase 0 — the contract edits, the DECISIONS entries, the
  PLAN M9 row; gate green; committed 7a706f8.
- 2026-11-28: task 1 delivered (0222, two review rounds, gate green) and
  folded: f96aad5. The 398 KB bar is dead (<2000 B at cap 1).
- 2026-11-28: task 2 delivered (0230) and folded: 2b73549. Its reviewer
  measured the span-toggle defect and deferred it to task 3 — confirmed in
  task 3's scope.
- 2026-11-28: task 3 delivered (0238) and folded: 9ed1947. Two notes for
  the closing run: the CRLF fence fix (reviewer-found, pinned), and the
  recorded-not-dispatched capBlocks/cascade interplay (pre-existing M4
  behaviour, outside the task's scope).

## Decisions

- Budget model: shared payload cap, navigation-first (user decision,
  overriding my per-field recommendation — the flag's assumed behaviour
  won).
- needs_js: return content with a flag, error only for shells (user
  decision; the flag is the future chromedp escalation hint).
- Lean cut line: setext, h1-level, base-href, image-links, no total
  read/probe deadlines — documented limitations, no code.
- Task 1 audit: the runner's zero-remainder links corner (`links: []` +
  whole-links marker) and entry-weight formula are its pins — accepted,
  not re-triaged.
