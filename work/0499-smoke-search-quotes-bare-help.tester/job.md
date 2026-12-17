---
agent: tester
runner: 0492
files: []
---

## Why

Independent built-CLI delivery check. After input caps and the unchanged `site:` check, search rejects literal ASCII double quotes in any argv/stdin position before proxy resolution. Every rejection is exit 2, empty stdout, one JSON stderr line (`error.code`=`invalid_flag`), no query echo. Exact messages: `search query contains a site: operator. Do not use site: or literal double quotes in search queries.` and `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.` Normal queries with no literal double quote pass to the selected missing pool (`invalid --proxies: cannot open pool file`). Shell-level argument grouping is fine. Search help with invalid query and proxy values, top-level help, and bare help all exit 0 with no stderr. Bare equals top-level help exactly; search help is the same verbatim search section embedded once in top-level help. Search warning stands alone, exactly once in each composed/command output, followed by `Shell quoting is fine: blip search "two words" passes one argument without quote characters. blip search '"two words"' passes literal quotes and is rejected. In scripts, pass the query text as an argument, not its JSON encoding.`

## Do

Verify SHA-256 and exercise only the artifact as a consumer. Create your own smoke in fresh scratch below; independently capture stdin inputs as needed, stdout, stderr, exit status, and assert the public outcomes. Do not read code, diff, prior results, or runner/worker harnesses/logs. Use a disposable working directory, clean environment with no user configuration/proxy files, and `unshare -Urn` to isolate the smoke from all network services (already available; no listeners, no live DuckDuckGo). Choose a uniquely named nonexistent pool path and select it explicitly with `search --proxies <missing>` on every search invocation; optionally set `BLIP_PROXIES` to that absent path for top-level help/bare. Bound each invocation with `timeout --foreground 5s`, and the whole smoke with `timeout --foreground 60s`; do not mask the CLI exit status through pipelines. Keep evidence for failures.

- Literal quote exit/message: argv `"test"`, `"test" in here`, `another "test"`, lone `"`, `test\"`; padded multiline stdin containing quotes using `search -`.
- Site exit/message: `site:example.org` and `site:example.org "test"`; site wins for both triggers.
- Pass-through to missing-pool exit/message: shell single-quoted `'test'`, `don't`, `“test”`, and `test` via stdin.
- Through an actual shell, append `"two words"` and then `'"two words"'` to the search command with missing pool: the former reaches the pool diagnostic and the latter the quote diagnostic. Both exit 2 with empty stdout.
- With the pool flag and a literal-quote query, `search --help` wins; check exit/streams, warning and guidance, and verbatim section in top-level `--help`. Compare `--help` stdout bytes to bare invocation; both exit 0 and stderr empty.
- Controls: blank input, quoted argv >500 runes, quoted stdin >64 KiB must retain existing exit 2 diagnostics (blank, rune cap, stdin cap), before quote or proxy checks. `--help=false`, `--version=false`, and lone `--` stay exit 2 `usage`; `--version` remains successful three-line build info, not help; `--bogus` and `frobnicate` remain exit 2 `invalid_flag` and `unknown_command`.

Record enough per-case details (status/streams, evaluated assertions, setup and measured limits) to audit the independent run. Mark discrepancies/omissions explicitly. Update only your job log in the repository; no commits.


## Read

- Artifact at `8e65809a79d6c395025f146d637b472c82f3f248`: /tmp/0492/artifact/blip (copy of ./bin/blip from 8e65809a79d6c395025f146d637b472c82f3f248; SHA-256 b891e2a56ba48c02655258f08488c96cffcf3f8d71aca9fe57aee216d716d824)
- Scratch: `/tmp/0492/pi-tester-0499-yebpv1gi`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
