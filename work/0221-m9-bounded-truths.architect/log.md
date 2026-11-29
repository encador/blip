---
status: done
---

## State

Base: 13b7dcd (branch dev)
Done: the whole milestone. Phase 0 (7a706f8) and tasks 1–8 delivered,
folded, closed: shared budget f96aad5; passthrough 2b73549; splitter
9ed1947; needs_js a65badb; guard/creds f320d41; search 5f0cd92; doctor
90d1528; instance 3d66380. The closing run green on every bar.
Remaining: nothing — the log is the final record.
Tree: clean; scratch removed; the machine left with no instance
running (settings.yml remains by design).
Blocked: nothing.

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
- 2026-11-28: task 4 delivered (0247) and folded: a65badb.
- 2026-11-28: task 5 delivered (0255, three review rounds) and folded:
  f320d41.
- 2026-11-28: task 6 delivered (0270) and folded: 5f0cd92.
- 2026-11-28: task 7 delivered (0276, clean review) and folded: 90d1528.
- 2026-11-28: task 8 delivered (0281, live smoke clean) and folded:
  3d66380.
- 2026-11-28: the closing run, blip alone, every bar green — the
  details in `## Decisions`' closing entry; scratch removed; the closing
  commit: PLAN M9 row done, this log done.

## Decisions

- Budget model: shared payload cap, navigation-first (user decision,
  overriding my per-field recommendation — the flag's assumed behaviour
  won).
- needs_js: return content with a flag, error only for shells (user
  decision; the flag is the future chromedp escalation hint). The
  runner's measured shell cut: plain prose ≤ 20 runes.
- Lean cut line: setext, h1-level, base-href, image-links, no total
  read/probe deadlines — documented limitations, no code.
- Task 1 audit: the runner's zero-remainder links corner (`links: []` +
  whole-links marker) and entry-weight formula are its pins — accepted,
  not re-triaged.
- Task 6 audit: the runner pinned a 3xx with no `Location` as
  `unexpected_redirect` (external_bang only ever answers an absolute
  foreign Location) and `internal/read/views.go` into the writer scope
  for the echo truncation — both accepted.
- Task 7 audit: `version` echoes uncapped (the contract caps exactly
  `engines[].name`/`engines[].error`; bounded by the 8 MiB body cap) —
  contract-faithful, noted, no action.
- Closing run (2026-11-28, measured): 5000-heading fixture
  `--links --max-chars 1` → 328 B, `truncated: true`, honest
  outline-entries marker (was 398 035 B); 60-section `--outline` at the
  default cap → 60/60 (was 5); the needs_js A/B → both articles
  returned, the scripted one `needs_js: true`; text/plain markdown →
  outline `rootless-mode/install/usage` (was `[]`); the fence/span
  fixtures → no fake entry, the hidden section present; a credentialed
  hop → payload `url` stripped, `final_url` stripped; relative 302 →
  `unexpected_redirect` 4 (was `external_bang` 2); 403 → the conditional
  message; 200 `{}` → `invalid_response` 5 (was `unreachable` 4); a
  32 MB instance body → `too_large` at 42 MB peak RSS (was 167 MB);
  128 MB stdin → `invalid_flag` at baseline RSS (was 421 MB); CGNAT,
  the Alibaba metadata endpoint, benchmarking, 192.0.0.0/24, 240/4 and
  multicast → `blocked_target` 2 (all dialled before), `--allow-private`
  permitting; live smoke — up → search (10 results) → a typo'd
  `--image` pull-failing **without touching the healthy container** →
  search still green → `doctor --probe` 11 s (≤ 25 s; pexels timed out
  once upstream and answered green on retry) → down → idempotent up
  (same URL) → down, the machine left clean.
