---
agent: architect
milestone: M12
files:
  - PLAN.md
  - internal/cli/cli.go
  - internal/cli/help.go
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
  - internal/cli/search_test.go
---

## Why

M12 only: close the two CLI issues in PLAN's Open Issues.

- `helpRead` calls `--max-chars` a cap on the whole output of every view.
  DESIGN §7 already exempts omission markers from the shared budget.
  [Tester 0325, finding 2](../0325-smoke-raw-line-fences.tester/log.md#findings)
  measured the overshoot. A fresh CLI built at `a32c47e` reproduced it
  at cap 5: 32 content runes, a retained outline entry, and
  `truncated:true`, independently for each URL.
- DESIGN §3 makes `--version` top-level only, but the parsers between
  `instance` and its subcommand, on the instance fallback, and after an
  unknown command still register it. At `a32c47e` these branches return
  version text (or help when combined with `--help`). The leaf commands
  already reject it. Two legacy cases in `search_test.go` pin the old
  success and need correction, not preservation.

## Do

On approval, change M12's PLAN row from draft to open and remove only its
two now-assigned bullets from Open Issues. No DESIGN or DECISIONS edit:
the existing §3 rule and §7 marker exception settle both cases. Do not
change the read budget or payload, doctor, or managed-instance behavior.

### Task 1 — Align help and parsing with the existing contract

Writer: `internal/cli/help.go`, `internal/cli/cli.go`. Drafter:
`internal/cli/{cli,read,search}_test.go`. Use the existing CLI tests
and help fact/byte-identity assertions.

**Read help.** Explain that `--max-chars` is a character budget per URL,
shared by content and the view's arrays (outline entries, section
metadata, and links as applicable). It composes with every view; omission notices
do not count against the budget and can put output over it. Do not imply
a hard bound on the serialized JSON or the aggregate response. Keep
20000 as default, with 0 selecting the default. Edit only the
`--max-chars` flag description and the cap claim next to the view flags.
Update only those parts of the read help golden and pin the budget and
its exception in the existing help cases. Standalone `read --help` is
still byte-identical to its section in `--help`; all other help text
and spellings stay unchanged.

**Version parsing.** A parsed `--version` flag after a command word is
an unknown flag, including assignments such as `--version=false`. It
is not reconsidered by a fallback. Parse errors still precede help or
URL validation within the same parse. Do not treat a literal token after
`--` as a flag. Leave top-level version/help behavior, routing of valid
help spellings, and last-wins `--url` handling alone.

Version cases (arguments after `blip`), with SearXNG env unset and
disposable state/config. Each error is one JSON line on stderr and empty
stdout. No runtime or SearXNG service is needed.

| Arguments | Expected |
|---|---|
| `instance --version`, `instance --version up`, `instance --version down`, `instance typo --version`, `typo --version` | Exit 2 `invalid_flag`; diagnostic identifies `--version`. |
| `typo --url=garbage --version`, `instance --help --version up`, `typo --version=false` | Same rejection, not URL validation, help, or `unknown_command`. |
| `search --version`, `read --version`, `doctor --version`, `instance up --version`, `instance down --version` | Existing exit 2 `invalid_flag` controls stay green. |
| `typo -- --version` | Exit 2 `unknown_command` naming `typo --version` and suggesting `blip --help`. |
| `--version`, `--url=garbage --version` | Exit 0, identical three-line build info, empty stderr. |
| `--help --version`; `instance --url=garbage --help up`; `instance typo --url=garbage --help` | Exit 0, empty stderr; composed help, instance section, composed help respectively. Compare to their canonical forms. |
| `--url=garbage typo --url=http://ok.example`; `--url=http://ok.example instance --url=garbage up` | Exit 2 `unknown_command` naming `typo`, and exit 2 `invalid_flag` identifying the bad URL, respectively. Neither needs network or a runtime. |

Task acceptance: project gate, the argument and help cases above, and the
built-CLI read check below. Replace the two contrary legacy success
expectations in place (`frobnicate --url=garbage --version` and
`instance --version down`); keep the surrounding controls.

## Read

DESIGN §3 and §7 (especially View payloads and cap composition);
PLAN M12 and its two cited issues; the scoped code and tests. For the
read evidence, see tester 0325, finding 2.

## Done when

At task and milestone close, run the project gate as written:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with no formatter hits. Build a fresh non-race CLI into a disposable
directory. With no SearXNG configured, run the version cases and compare
the canonical help bytes. Run the following loopback control; no live
SearXNG, nerdctl or public network is needed.

Serve a single HTTP 200 path on `127.0.0.1` with
`Content-Type: text/markdown; charset=utf-8` and body
````"# K\n\n    ```\n"```` (four spaces before the three backticks).
Run `blip read --allow-private --max-chars 5 <url>`, then the same call
with the URL repeated. Expect exit 0, empty stderr, and one or two
identical entries respectively. Each keeps outline
`[{"id":"k","level":1,"title":"K","chars":12}]`, empty `sections` and
`links`, `truncated:true`, `chars:32`, and content
`"… 1 sections omitted (12 chars)\n"`. These are the measured baseline
values; the help fix must not change them. Stop the server and remove
the disposable files. At milestone close, record the run and mark M12
done in PLAN.

## Stop if

A case would require a budget/payload change, changed help routing or
URL precedence, or other work outside the scoped CLI files. Report the
case and evidence; do not widen the milestone or relax acceptance.
