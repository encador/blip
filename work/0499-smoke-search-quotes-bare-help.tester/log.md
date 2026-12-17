---
status: done
---
## State
Base: 8e65809a79d6c395025f146d637b472c82f3f248
Done: Verified artifact SHA-256 (b891e2a56ba48c02655258f08488c96cffcf3f8d71aca9fe57aee216d716d824) and ran isolated built-CLI smoke: 28 invocations covering literal-quote argv/stdin rejections, site precedence, missing-pool pass-through, real-shell quoting, search/top-level/bare help with warning+guidance and verbatim embedded section, and flag/input controls. All 221 assertions passed.
Blocked: -
## Work
Setup:
- Artifact exercised only as `/tmp/0492/artifact/blip`; SHA-256 matched expected via `sha256sum` and in smoke.
- Scratch `/tmp/0492/pi-tester-0499-yebpv1gi`; fresh `HOME`, fresh per-case cwd, clean env (`env -i PATH=/usr/bin:/bin HOME=...`), isolated with `unshare -Urn`; no proxy/config files.
- Missing pool used on every search: `/tmp/0492/pi-tester-0499-yebpv1gi/pool/nonexistent-0499-unique.pool` (confirmed absent); `BLIP_PROXIES` set to it only for top-level `--help`/bare.
- Every CLI invocation wrapped `timeout --foreground 5s`; full smoke `timeout --foreground 60s python3 smoke.py` exited 0; stdout/stderr captured separately to files, stdin from fixture files; status read directly, never through a pipeline.
- Offline `python3 verify.py` over captured bytes: 221 checks, 221 passed (first verification run had one test-side forbidden-marker typo, `contains`, which is a word in the fixed diagnostic; corrected marker list and rechecked).

Per-case observations (`status`, stdout bytes, stderr):
| case | invocation/input | status | out | stderr |
|---|---|---|---|---|
| q_argv_quoted_test | argv `"test"` | 2 | 0 | one JSON line, `invalid_flag`, quote message |
| q_argv_quoted_phrase | argv `"test" in here` | 2 | 0 | same quote message |
| q_argv_another | argv `another "test"` | 2 | 0 | same quote message |
| q_argv_lone | argv `"` | 2 | 0 | same quote message |
| q_argv_backslash | argv `test\"` | 2 | 0 | same quote message |
| q_stdin_multiline | `search -`, padded multiline stdin with `"quoted"` | 2 | 0 | same quote message |
| s_site_only | argv `site:example.org` | 2 | 0 | one JSON line, `invalid_flag`, site message |
| s_site_and_quote | argv `site:example.org "test"` | 2 | 0 | site message (wins over quote) |
| p_argv_test | argv `test` (shell single-quoted `'test'`) | 2 | 0 | `invalid_flag`, pool diagnostic |
| p_argv_apostrophe | argv `don't` | 2 | 0 | same pool diagnostic |
| p_argv_curly | argv `“test”` | 2 | 0 | same pool diagnostic |
| p_stdin_test | `search -`, stdin `test\n` | 2 | 0 | same pool diagnostic |
| sh_two_words | actual `/bin/sh -c '... search --proxies <missing> "two words"'` | 2 | 0 | pool diagnostic |
| sh_literal_quotes | actual `/bin/sh -c '... search --proxies <missing> '"'"'"two words"'"'"''` | 2 | 0 | quote message |
| h_search_help_first | `search --proxies <missing> --help "test"` | 0 | 2456 | empty |
| h_search_help_last | `search --proxies <missing> "test" --help` | 0 | 2456 | empty |
| h_top_help | `--help`, `BLIP_PROXIES=<missing>` | 0 | 9403 | empty |
| h_bare | no args, `BLIP_PROXIES=<missing>` | 0 | 9403 | empty |
| c_blank_argv | argv `""` | 2 | 0 | `invalid_flag`: `no query: pass query words or '-' to read stdin` |
| c_blank_stdin | `search -`, whitespace stdin | 2 | 0 | same blank message |
| c_rune_cap_quoted | argv quote + 599 `a` (600 runes) | 2 | 0 | `invalid_flag`: `query exceeds the 500 rune cap` |
| c_stdin_cap_quoted | `search -`, stdin 65,541 bytes starting `"` | 2 | 0 | `invalid_flag`: `query from stdin exceeds the 64 KiB cap` |
| c_help_false | `--help=false` | 2 | 0 | `usage`: `no command given: run 'blip --help'` |
| c_version_false | `--version=false` | 2 | 0 | same `usage` message |
| c_lone_dashdash | `--` | 2 | 0 | same `usage` message |
| c_version | `--version` | 0 | 29 | empty; 3 build-info lines, not help |
| c_bogus | `--bogus` | 2 | 0 | `invalid_flag`: `unknown flag: --bogus` |
| c_unknown_cmd | `frobnicate` | 2 | 0 | `unknown_command`: `unknown command "frobnicate": run 'blip --help'` |

Assertions verified:
- Quote message exact: `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.`; site message exact: `search query contains a site: operator. Do not use site: or literal double quotes in search queries.` Every rejection: exit 2, empty stdout, one JSON stderr line with only `error.code`/`error.message`, `code=invalid_flag`, no query text echoed.
- Pass-through and shell normal-query cases exit 2, empty stdout, one JSON line `invalid_flag` with exact message `invalid --proxies: cannot open pool file`; no query echo.
- Help streams: exit 0, empty stderr. Search help warning line `Do not use site: or literal double quotes in search queries.` appears standalone exactly once, followed by the exact guidance text (wrapped across lines): `Shell quoting is fine: blip search "two words" passes one argument without quote characters. blip search '"two words"' passes literal quotes and is rejected. In scripts, pass the query text as an argument, not its JSON encoding.` Same warning/guidance exactly once in top-level help and bare. `h_search_help_first` and `h_search_help_last` stdout bytes identical. Top-level `--help` stdout equals bare output byte-for-byte; search help stdout is embedded verbatim exactly once. No error diagnostic in help.
- Controls preserved: blank before proxy; quoted >500-rune argv gives rune cap before quote/proxy; quoted >64 KiB stdin gives stdin cap before quote/proxy; `--help=false`/`--version=false`/lone `--` give `usage`; `--version` gives 3 non-empty build-info lines; `--bogus` gives `invalid_flag`; `frobnicate` gives `unknown_command`; all error controls exit 2 with empty stdout and one JSON stderr line.
## Findings
- none
## Not tested
- none
