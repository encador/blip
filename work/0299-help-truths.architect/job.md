---
agent: architect
milestone: M10 defect fix (names job 0287)
files:
---

# 0299 — help-text truths: the exit-code lines and false claims (fixes 0287)

## Why

A post-close audit of M10's help outputs (2026-12-02, asked by the
user: "check the help outputs", then "do a deep check to make sure
there are no other issues") measured **every claim** in
`internal/cli/help.go` against the contract, the code, and live
behavior. Five claims state things the spec or the implementation say
are false; everything else checked clean (header framing, global-flag
placement, configuration precedence and the live no_url hint, the
streams split, bounding, search's flags and their defaults/shorthand,
read's array and multi-URL semantics, doctor's whole section,
instance up/down contracts).

1. `search`'s exit-5 line (help.go:106) reads "(403 html-only
   instance, paywall, blocked cross-site redirect)". DESIGN §6 answers
   search's exit 5: `too_large` (8 MiB body), `format_refused` (403),
   `invalid_response` (2xx unusable). `paywall` is reserved — never
   emitted in v1 (DECISIONS 2026-11-24) — and is no search concept; a
   cross-site redirect in search is `external_bang` (2) or
   `unexpected_redirect` (4), never 5. Two impossible causes named,
   the two real ones omitted.
2. `instance`'s exit line (help.go:199) reads "4 no runtime or
   backend failure · 5 state mismatch" for the merged section. DESIGN
   §5 pins `instance down` as 0/4 — down never exits 5, and the line
   implies it can. Up's 5 covers `adopt_refused`, `state_mismatch`,
   `settings_write` (§9 registry), so "state mismatch" alone
   under-describes. Related: `--image` (:193) is shown unscoped
   though `down` rejects it (a 0288-era pin).
3. The query-syntax block (:97) claims `"!!" external bangs are
   refused **before the request**`. Measured in `redirectError`
   (internal/search/search.go:236): `external_bang` is classified
   from the instance's 302 response — the request is made; what blip
   refuses is following the redirect, exactly M2's pin ("302 → exit 2
   `external_bang` naming the target, redirect never followed"). The
   text claims a client-side pre-scan that does not exist.
4. `read`'s exit-5 line (:150) reads "5 policy error" with no causes,
   and `unsupported_type` appears nowhere in any help text — while
   read emits it for every PDF and other non-media types (exit 5,
   the 2026-11-27 DECISIONS row). By this job's acceptance bar — no
   help text omits a cause its command can emit — read's line must
   name redirect blocked / unsupported media type / body too large,
   and the header's 5-row examples gain "unsupported media type".
5. The query-syntax example `:fr !wp Wau Holland` (:19) teaches an
   engine dropped from the embedded settings — `keep_only` in
   internal/instance/settings.yml has no wikipedia, and the M8
   fold-in records "`!wp` degrades to the unknown-bang warning". The
   syntax demo is valid on a user-configured external instance, but on
   the blip-managed instance — the path the header itself advertises —
   the documented example warns. Swap to a kept bang.

The flaw is the architect's, three ways: 0287's task-2 fact list
pinned "exit codes each named" without per-cause truth (defects 1, 2,
4); it pinned "`!!` refused" without saying where the refusal happens
(3); and it copied the M2-era `!wp` example verbatim without
re-checking the M8 pruning (5) — that one verbatim mine. This job
tightens the cases, not the runner's work.

## Do

One task. Drafter files: `internal/cli/cli_test.go`,
`internal/cli/search_test.go`, `internal/cli/read_test.go`,
`internal/cli/instance_test.go`. Writer files:
`internal/cli/help.go` only.

Contract decisions:

- `search`'s exit-5 parenthetical names exactly the §6 causes — 403
  html-only instance (`format_refused`), an unusable 2xx body
  (`invalid_response`), the 8 MiB body cap (`too_large`) — in prose or
  codes, and names neither `paywall` nor any redirect cause.
- The `!!` claim states the truth: the request is made, SearXNG
  answers with a 302 to a third-party engine, and blip **refuses to
  follow it** — exit 2 `external_bang` naming the target. No
  "before the request".
- `read`'s exit-5 line names its §7 causes: a refused cross-site
  redirect (`redirect_blocked`), an unsupported media type
  (`unsupported_type`, leading with PDFs), a body over the internal
  cap (`too_large`). The header's 5-row examples gain "unsupported
  media type".
- The `instance` section's exit codes are stated per subcommand: `up`
  0/4/5 (4: no runtime, pull, start or backend failure; 5:
  adopt_refused, state_mismatch, settings_write), `down` 0/4
  (best-effort; never 5). The `--image` line says up-only.
- The language-bang example uses only engines in the embedded
  `keep_only` set — e.g. `:de !so string formatting` (stackoverflow
  kept, measured in settings.yml); `!gh` and `!images` examples stand
  (github and the images engines are kept).

Cases:

1. `blip search --help` exit-5 line names the three §6 causes and
   contains neither "paywall" nor any redirect cause.
2. `blip search --help` states the `!!` refusal as the unfollowed
   302/redirect and does not contain "before the request".
3. `blip read --help` exit-5 line names redirect, media-type and
   body-cap causes; `blip --help`'s 5-row contains "unsupported
   media type".
4. `blip instance --help` states up's 5 as adopt/state/settings and
   down's codes as 0/4 with no 5 near down; `--image` is scoped to
   up.
5. Every bang named in `blip search --help`'s query-syntax examples
   is in the embedded `keep_only` set (checked against
   internal/instance/settings.yml, the list read at test time or
   pinned from it — drafter's choice).
6. The frozen fact pins contradicted by 1–5 are corrected in place
   (the 0287 stop-if rule); every other 0288/0294 pin stays green
   byte-for-byte — only the exit lines, the `!!` sentence, the 5-row
   examples and the one example line change.

Acceptance: the project gate, plus my re-audit: every claim in every
help output re-measured against DESIGN §4–§9, the code paths the texts
describe, and live behavior — no help text names a cause the contract
says cannot happen, none omits a cause its command can emit, and no
example teaches a spelling that warns on a blip-managed instance.

## Read

- DESIGN §5 (per-command code registry), §6 (search's instance-facing
  taxonomy), §7 (read's taxonomy incl. `unsupported_type`), §8
  (doctor), §9 (instance registry); DECISIONS 2026-11-24 (paywall
  reserved), 2026-11-27 (content-type branch, M8 fold-in: the dropped
  wikipedia and the kept engine set), 2026-11-28 (search bounds).
- `internal/cli/help.go` lines 19, 65, 97, 105–107, 150, 193,
  198–200 — the offending lines; `internal/search/search.go:236`
  (`redirectError` — where `external_bang` is actually classified);
  `internal/instance/settings.yml` (`keep_only`).
- The four test files' 0294/0298 fact pins the cases must correct in
  place.

## Done when

The task's cases green; the gate green; my re-audit clean: every
claim in the seven help outputs re-measured against the contract, the
code and live behavior — the five defects gone, nothing else changed
byte-for-byte beyond the named lines.

## Stop if

- A frozen pin proves a case cannot hold without weakening another
  0288/0294 pin — report it; the correction is made in place, never
  silently.
- The fix seems to need any file beyond `internal/cli/help.go` and
  the four test files — refused: the defects are six text lines.
