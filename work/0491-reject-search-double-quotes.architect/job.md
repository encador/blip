---
agent: architect
milestone: M27
files:
  - internal/cli/cli.go
  - internal/cli/search.go
  - internal/cli/help.go
  - internal/cli/search_test.go
  - internal/cli/cli_test.go
---

## Why

Give callers an actionable local error when a search query contains a literal
ASCII double quote. The owner reported DuckDuckGo Lite CAPTCHA responses
with fully quoted input and, after more testing, with quotes elsewhere in
the query. The owner chose to reject ASCII double quotes in any position,
not just around the whole query. This is a Blip input rule, not a claim that
quotes always trigger a challenge or that unquoted searches cannot be
challenged. Bare `blip` should also show callers the full help rather than
an error telling them to request it. The `read -` BOM issue is separate and
out of scope.

## Do

One milestone, one task. On explicit execution, add M27 as open in `PLAN.md`,
freeze the rules in `DESIGN.md` §§3 and 6, and append the rationale to
`DECISIONS.md` before runner dispatch. This draft does not change the shipped
contract.

### Task 1 — Reject double quotes in search and show help on bare blip

Check the assembled argv or stdin query for the literal U+0022 character
anywhere, including an unmatched quote or a quote preceded by a backslash.
Check after existing input, size, and `site:` validation and before resolving
proxy settings. Both `site:` and quote rejections return exit 2, empty stdout,
and one JSON error line on stderr with code `invalid_flag`. Name the trigger
and give the same instruction for both restrictions:

- `search query contains a site: operator. Do not use site: or literal double quotes in search queries.`
- `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.`

Update the existing fixed `site:` diagnostic and its test expectations,
without changing `site:` detection or other errors. Do not echo the query,
remove characters automatically, or interpret shell or JSON quoting. Shell
quoting that does not pass a literal quote to Blip is not affected. Preserve
apostrophes, typographic quotes, and all other accepted query text under the
existing rules. Do not change the search transport, response handling,
proxy behavior, or `read`.

Replace the `site:`-only help line with `Do not use site: or literal double
quotes in search queries.` as one sentence on one line in the composed
search section. Follow it with the shell example and script guidance:

```text
Shell quoting is fine: blip search "two words" passes one argument without
quote characters. blip search '"two words"' passes literal quotes and is
rejected. In scripts, pass the query text as an argument, not its JSON encoding.
```

Command help still wins over invalid queries or proxy values; top-level
help includes the same search section verbatim.

When invoked with zero arguments, `blip` uses the existing top-level help
path: byte-identical stdout to `blip --help`, exit 0, empty stderr, no proxy
resolution or requests. Do not broaden this to all invocations with no
parsed command: explicit false flags and a lone `--` still produce the
existing usage error. Keep version, flag parsing, unknown commands,
command-specific help, and missing search/read input behavior unchanged.

| Fixture and action | Expected outcome |
|---|---|
| With an explicitly selected missing pool, pass the positional query values `"test"`, `"test" in here`, `another "test"`, a single unmatched `"`, and `test\"`. | Each gives the quote diagnostic and exit 2; no stdout, query echo, proxy resolution, or request. |
| With the same pool, pipe padded multiline text containing a double quote into `search -`. | The same quote diagnostic, exit 2, and empty stdout. |
| With the same pool, pass the positional query `site:example.org` and then `site:example.org "test"`. | Both give the revised `site:` diagnostic (including the warning about literal double quotes), exit 2, and empty stdout, without echoing the query or inspecting the pool. |
| With the same pool, pass `test`, `don't`, and `“test”` as positional queries, and `test` via stdin. For positional `test`, use shell single quotes (`'test'`) to show that shell quoting is unaffected. | Each passes quote validation and reaches the existing missing-pool diagnostic, without a request. |
| Submit blank input, a quoted query over 500 runes, and over-64-KiB stdin containing a quote. | Existing blank, rune-cap, and stdin-cap diagnostics win respectively, with exit 2 and empty stdout. |
| Run the two help examples through the shell, with the same missing pool. | `"two words"` reaches the missing-pool diagnostic; `'"two words"'` returns the literal-quote diagnostic. Both exit 2 with empty stdout and no request. |
| Invoke `search --help` with a quote-bearing query and the missing pool. Invoke top-level `--help`. | Exit 0, empty stderr, no proxy resolution or request; each output has the warning once, both shell examples, and the script guidance in the same verbatim search section. |
| Invoke `blip` with no arguments and compare with `blip --help`. | Both exit 0, empty stderr, byte-identical full help on stdout; no proxy resolution or request. |
| Invoke `blip --help=false`, `blip --version=false`, `blip --`, `blip --version`, `blip --bogus`, and `blip frobnicate`. | False flags and `--` remain exit 2 `usage`; `--version` remains exit 0 with the version output, not help; invalid flag and unknown command keep exit 2 and their existing JSON diagnostics. |

**Edit scope.** Source: `internal/cli/cli.go`, `internal/cli/search.go`,
`internal/cli/help.go`. Tests: `internal/cli/search_test.go`,
`internal/cli/cli_test.go`. Extend the
existing table-driven CLI tests; no new query parser or test harness.

**Acceptance.** `task check` plus independent built-candidate CLI evidence
for the quote, `site:`, pass-through, shell-example, help, and bare-invocation
comparison rows. The architect repeats those CLI checks on integration at
milestone close.
Use the built `./bin/blip`, a disposable directory with a nonexistent pool
path, and captured stdout, stderr, and exit status (no pipeline that masks
Blip's status). Set an explicit missing pool for every search invocation;
no network services, live DuckDuckGo calls, or user proxy files are needed
or authorized. Bound each CLI invocation with `timeout --foreground 5s`
and the whole smoke to 60 s; preserve evidence of failures.

## Read

- `AGENTS.md`, `DESIGN.md` §§3, 6.
- `internal/cli/{cli,search,help,search_test,cli_test}.go` for the existing
  dispatch, `site:` validation, error and help contracts, and egress-free CLI cases.

## Done when

Task 1 is audited and integrated, `task check` and the bounded CLI acceptance
pass on integration, and the M27 closing commit records delivery.

## Stop if

The task cannot meet the approved behavior, independent CLI acceptance, or
project gate within scope. Record the blocker; do not make live provider
traffic a prerequisite.
