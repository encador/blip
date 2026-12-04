---
agent: drafter
files:
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
  - internal/cli/doctor_test.go
  - internal/cli/instance_test.go
---

# Draft the help-content fact pins (0287 task 2)

## Why

Task 2 of `work/0287-agent-help.architect/job.md` pours the content into
the composed help surface built in task 1. The sections exist and route
(`internal/cli/help.go`), but they still carry the old thin texts: read's
section has none of the multi-URL semantics, the header is a stub, and
the golden rules (bounding never `head`, the stdout/stderr split, the
exit table, configuration) live nowhere. This job freezes the cases:
one behavioural test per pinned fact, so the writer can then write the
texts. Read the task 2 section of
`work/0287-agent-help.architect/job.md` in full first — it is the
contract: its fact lists (header, search, read, doctor, instance) name
every fact a case must pin.

## Do

Write table-driven cases in **these five files only**, joining each
file's existing idioms (existing `--help` cases from task 1 show the
harness: build/run the real CLI binary, capture stdout/stderr and
exit). Every case runs a real spelling against the built CLI and
asserts markers in its actual help output — a case must run the
pipeline, not string-match source. Measure each fixture through the
real pipeline before pinning; never assume.

Cases to add — one per fact named in the task section:

**cli_test.go** (header, `blip --help`):
- what blip is: markers for agent-facing search, web-page reads to
  markdown, stdout carries JSON payloads
- the bounding rule: the header names the `head`/`wc` trap, says one
  envelope is the whole output, that a pipeline reports the last
  stage's exit code, and names `search --limit`/`--urls` and `read
  --max-chars` as the bounding flags
- the stream rule: stdout only payloads; stderr text warnings and
  single-line `{"error":{"code":"…","message":"…"}}` objects
- the exit-code table: one line per code 0/2/3/4/5/7
- configuration: `--url` > `$BLIP_SEARXNG_URL` (alias `SEARXNG_URL`) >
  `instance.json`; nothing configured → exit 4
- the pointer: `blip <command> --help`
- also correct the existing `instance --help up` case in
  instance_test.go: it currently pins the complete document; it must
  pin the instance section (uniform routing, no exceptions)

**search_test.go** (`blip search --help`):
- usage forms including `--query -`
- flags `-n, --limit` default 10, `--time-range
  day|week|month|year`, `--urls`
- query syntax: `!gh`, `!images`, `:fr !wp`; matched bang stripped
  from the echoed query; unconsumed `!`/`:` token → stderr warning +
  `unknown_bangs`; `!!` refused exit 2 `external_bang`
- the bounding line naming its own flags
- exit codes 0/2/3/4/5 each named

**read_test.go** (`blip read --help`):
- usage: URLs positional, repeatable, `-` reads the URL list from
  stdin
- output: one JSON array, one object per URL in order
- flags: `--max-chars` default 20000 the whole-payload budget, 0 →
  default; `--outline`/`--section`/`--for`/`--links` mutually
  exclusive; `--allow-private`
- multi-URL semantics: a failed URL is an entry `{"url",
  "error":{code,message}}`; exit 0 if at least one URL produced
  content, 7 if none; a single URL keeps its own 3/4/5; check
  `error.code` per entry
- the bounding line naming `--max-chars`
- redirects: followed only within the named site's registrable
  domain, ≤ 5 hops, no silent destination change
- exit codes 0/2/3/4/5/7 each named

**doctor_test.go** (`blip doctor --help`):
- the existing diagnosis content folded in
- findings-are-the-payload: stdout JSON on failing diagnoses too
- exit codes 0/4/5

**instance_test.go** (`blip instance --help`):
- `up` prints only the URL line to stdout (`SEARXNG_URL=$(blip
  instance up)`), progress and warnings on stderr
- `down` is best-effort and prints nothing on stdout
- `--image`
- exit codes
- the routing correction above

Composition rule at text level, pinned once: global flags (`--url`,
`--help`) appear exactly once in the whole document — in the header —
and `--version` top-level only; sections list only their own flags
(`blip --help` output: each of `--url`/`--help` appears in the header
once and inside sections zero times as flag listings — note sections
currently repeat `--url`/`--help`; those repeats must go, so the case
pins their absence from the sections). No help text points at any
document outside blip (assert no `AGENTS.md`/URL-to-docs mention — a
negative marker case).

The cases fail now: the texts do not carry these facts. Freeze and
report: the suite run, each new case failing for its intended
reason, everything else green.

## Acceptance

- every case above present, table-driven, in the five files
- each case fails for its intended reason against HEAD's texts
- the existing suite otherwise green
- nothing outside the five test files touched

## Report

- the case list with file and intended failure reason
- the suite's measured output at freeze
