---
agent: writer
files:
  - internal/cli/help.go
---

# Write the help content (0287 task 2)

## Why

The composed help surface exists (`internal/cli/help.go`: header +
five section constants + compose) but the texts are the old thin
ones; the fact pins are frozen and red in the five `internal/cli`
test files (commit fc832dc on this branch). This job writes the real
content: every fact from task 2 of
`work/0287-agent-help.architect/job.md` (read that task section in
full — it is the contract; its fact lists name every fact). The
wording is yours; the facts are not.

## Do

Rewrite the texts in **`internal/cli/help.go` only** so every frozen
case goes green. In short:

- **Header**: what blip is (agent-facing search on a SearXNG instance
  configured via `--url`/env/`blip instance up`; web-page reads to
  markdown; one short-lived process per call; stdout carries JSON
  payloads); the bounding rule — bound output with `search
  --limit`/`--urls` and `read --max-chars`, never pipe through
  `head`/`wc`, one envelope is the whole output, a pipeline reports
  the last stage's exit code; the stream rule — stdout only
  payloads, stderr text warnings and single-line
  `{"error":{"code":"…","message":"…"}}`; an exit-code table, one
  line per code 0/2/3/4/5/7 (DESIGN §5 semantics: 0 success · 2 bad
  arguments · 3 bad URL · 4 unreachable or unconfigured · 5 problems
  found · 7 no content); configuration precedence `--url` >
  `$BLIP_SEARXNG_URL` (alias `SEARXNG_URL`) > `instance.json`,
  nothing configured → exit 4 with a hint naming both fixes; the
  pointer `blip <command> --help`.
- **search**: keep usage forms and flags; add query syntax (`!gh`,
  `!images`, `:fr !wp`, matched bang stripped from the echoed query,
  unconsumed `!`/`:` → stderr warning + `unknown_bangs`, `!!` refused
  exit 2 `external_bang`); its bounding line; exit codes 0/2/3/4/5.
- **read**: fresh content — URLs positional repeatable, `-` reads
  the URL list from stdin; output one JSON array, one object per URL
  in order; flags `--max-chars` (default 20000, the whole-payload
  budget, 0 → default), `--outline`/`--section`/`--for`/`--links`
  mutually exclusive composing with the cap, `--allow-private`;
  multi-URL semantics — a failed URL is an entry
  `{"url","error":{code,message}}`, exit 0 if at least one URL
  produced content, 7 if none, a single URL keeps its own 3/4/5,
  check `error.code` per entry; the bounding line; redirects only
  within the named site's registrable domain, ≤ 5 hops, no silent
  destination change; exit codes 0/2/3/4/5/7.
- **doctor**: fold existing text; add findings-are-the-payload
  (stdout JSON on failing diagnoses too); exit codes 0/4/5.
- **instance**: merged up/down; `up` prints only the URL line to
  stdout (`SEARXNG_URL=$(blip instance up)`), progress and warnings
  on stderr; `down` best-effort, prints nothing on stdout;
  `--image`; exit codes (up 0/4/5 per DESIGN §5, down's a subset).

**One place per fact, text level**: the global flags `--url`,
`--help` are listed once, in the header only — remove the per-section
`--url`/`--help` flag lines (sections list only their own flags);
`--version` appears once, top-level only; no section carries another
command's content; no help text points at any document outside blip.

Structural invariants held by existing green cases (do not break):
each section begins `Usage: blip <command>`, each section's exact
bytes appear verbatim inside the complete document, help texts carry
no ANSI escapes, every text ends with exactly one newline (compose
joins with one blank line), `blip read --help`'s output has no
`Commands:` block and the instance section has none either.

Check the failing cases for the exact marker idioms before writing
(they are regexps over the real CLI output): e.g. search's bounding
line must put `head` within 240 chars of `--limit`; read's within
300 chars of `--max-chars`; "heading" must not satisfy read's
`\bhead\b`; the header's `configuration` row expects `SEARXNG_URL`
as a standalone token; `TestHelpCompositionKeepsGlobalFlagsInTheHeader`
counts `--url`/`--help` listings across the whole document.

## Acceptance

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` green
- only `internal/cli/help.go` changed (plus your log); no test edits, no
  other files

## Report

- the gate's measured output
- any fact you could not place and why
