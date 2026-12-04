---
status: done
---
## State
Base: b8a3bf2d91ecdfe7b31e267c4dd620db1f6b398c
Done: Ran the artifact `/tmp/0309/blip` against a disposable loopback HTTP fixture; exercised `--section` with one and multiple selections, `--for` with one and several positive passages, and nearby caps on the default, section and passage views. 24 CLI invocations, each under 3 s, all exit 0.
Blocked: none.
## Work

Environment: python3 static server on 127.0.0.1:18314 serving `/tmp/0309/pi-tester-0314-hl8vp2fe/www/multi.md` as `text/markdown; charset=utf-8`, HTTP 200, no redirects/compression. Fixture is 152 bytes (one final LF), content:

```
# Guide

Intro paragraph alpha.

## Alpha

Alpha body one. Alpha body two.

## Beta

Beta body.

## Gamma

Gamma body text here.

## Delta

Delta body.
```

Uncapped baselines (decoded `chars` = `len(content)` in every run): default view 152; `--section Alpha` 42; `--section Alpha --section Gamma` 75 (`## Alpha` block first then `## Gamma`, joined by a blank line, final LF; selection order does not matter); `--for Gamma` 32; `--for body` 86 (Alpha, Beta, Delta blocks joined by blank lines).

Commands (all `/tmp/0309/blip read --allow-private … http://127.0.0.1:18314/multi.md`, decoded with json):

- `--max-chars 152` default view -> `truncated:true`, content 108 = kept `# Guide`+preamble+`## Alpha` + `… 3 sections omitted (71 chars)`; same at `153`.
- `--section Alpha --max-chars 42` -> only markers: `… 2 outline entries omitted (26 chars)` + `… 1 section entries omitted (13 chars)` (78 runes, `truncated:true`). Same at `40`/`41`.
- `--section Alpha --section Gamma --max-chars 74,75,76,77,78,79` -> markers only at every cap (39 or 72 runes), even though uncapped output is 75 runes.
- `--section Alpha --max-chars 151` and `152` -> whole 42-rune section returned, `truncated:false`.
- `--for body --max-chars 86` -> `truncated:true`, 71 runes: `## Alpha\n\n\n\n… 31 chars omitted\n\n… 2 section entries omitted (24 chars)`.
- `--for body --max-chars 60` -> markers only: `… 1 outline entries omitted (13 chars)` + `… 3 section entries omitted (37 chars)`.

Marker counts that can be matched to fixture text are separator-free, as documented: `31 chars omitted` = the Alpha body paragraph; `71 chars` = Beta+Gamma+Delta section texts (19+31+21).
## Findings

1. Exact fit (and a few runes above it) still truncates, in every view tested.
   - Setup: fixture above; compare uncapped output with the same call plus `--max-chars N`.
   - Expected: the stated public rule (outer whole fit counts the final LF; exact fits and unchanged content are public behavior) means content of N runes including its final LF is returned whole when `N == max-chars`.
   - Observed: default view, uncapped `chars` 152, `--max-chars 152` and `153` both return `truncated:true` (108-rune content plus markers). `--section Alpha` uncapped 42, `--max-chars 42` returns only omission markers. `--section Alpha --section Gamma` uncapped 75, `--max-chars 75` (and 76-79) return only markers. `--for body` uncapped 86, `--max-chars 86` returns `truncated:true`. Reproduced on every repeat and across all three views; threshold above content not found (152 and 153 both cut).
2. `--max-chars` appears to be spent on the whole document before the view selection, so a section/passage view can be truncated while its own output is far under the cap. Contract line: `read --help` says "--max-chars composes with each of them, capping the whole output of every view."
   - Setup/repro: `blip read --allow-private --section Alpha --max-chars 42 <url>`.
   - Expected (contract reading): a 42-rune selected section fits a 42-rune budget; output should be the section.
   - Observed: only document-level markers (`… 2 outline entries omitted (26 chars)`, `… 1 section entries omitted (13 chars)`), i.e. the cut was made against the 152-rune document. Cut point tracks the document, not the view: the same `--section Alpha` at `--max-chars 151`/`152` returns the whole 42-rune section; two selections totalling 75 runes are fully replaced by markers at caps 74-79. Reproduced.
3. Ambiguity: several omission-marker counts do not map to any obvious fixture part (e.g. `2 outline entries omitted (26 chars)`, `1 section entries omitted (13 chars)`, `2 section entries omitted (24 chars)`, `3 section entries omitted (37 chars)`), so the "counters omit the separator" rule could not be verified for them; where verifiable (31, 71) it held. Marker wording also uses plural for one (`1 sections omitted`).
## Not tested

- Exact-fit threshold above content: caps 152 and 153 both cut; higher caps not probed (24-invocation budget reached).
- Line/rune fallback at caps below paragraph size (e.g. below the 31-rune Alpha body) not probed.
- `--for` cuts at intervening caps (e.g. 85, 84) and further multi-passage queries not probed; `--for body` ranked out the Gamma block although its text contains "body" (ranking rule, left alone per job).
- `--outline`/`--links`, non-200, redirect and compression paths: out of scope and not requested.
- Large default-view checks: not repeated (runner already ran two); only the 152-byte fixture was used.
