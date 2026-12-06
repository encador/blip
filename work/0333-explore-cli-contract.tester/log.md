---
status: done
---
## State
Base: 60bdc0387a5b6dee891f6b3c4595df353bf75b98
Done: version/parse handling after command words (plain and assigned), `--` literals, help routing and precedence over bad/replaced URLs, last `--url` wins, and read per-URL budget with low/default caps, all views, omission notices, and a 10-document aggregate.
Blocked: -
## Work
Env: fresh HOME/XDG under scratch, `BLIP_SEARXNG_URL`/`SEARXNG_URL` unset, artifact only. Fixtures served from scratch with `python3 -m http.server 18765 --bind 127.0.0.1`; server stopped after probes.

- Version/parse: `--version` top-level -> 3 lines, empty stderr, rc 0. `read|search|doctor|instance|instance up --version` (and `=1`/`=true`) -> rc 2, empty stdout, one JSON line `invalid_flag` naming `--version`. `read --bogus --help` -> `--bogus` error, not help; `read --bogus` -> flag error, not URL validation. `read -- --version` / `read -- --help` -> rc 2, `named URL 1 is not a usable http(s) URL`.
- Help: `read --help`, `doctor --help`, `instance --help`, `search --help` -> rc 0, empty stderr. `read --help '::bad::'`, `doctor --help --url '::bad::'`, `search --help --url '::bad::'`, `--help=1` all -> help, rc 0. `frobnicate --help` byte-identical to `blip --help` (7243 B); `instance --help up --bogus` and `instance --help up --version` -> instance section, rc 0. `read --help` text is a verbatim substring of the composed help.
- URL precedence: `doctor --url http://a.invalid --url http://b.invalid` -> `"url":"http://b.invalid","source":"flag"`, rc 4; reversed order reports the other URL. `--url=` assignment followed by `--url` also uses the last.
- Budget: with `--max-chars 300` in one call over small/medium/large fixtures, entries were byte-identical to the same URLs read individually at 300, and each entry's content was bounded near 300 independently (235/359/361; the overage is omission notices). `--max-chars 0`, default, and `20000` produced identical output on a 60 kB single-paragraph fixture: content 20024 B ending `… 52889 chars omitted`; `10000` -> 10024 B, `40000` -> 40024 B. Notices thus sit outside the budget and can push content over it.
- Aggregate: one call over ten ~4 kB fixtures at default -> 10 entries, 197642 B JSON, 194550 B content, each entry up to 19455 B, none truncated; no aggregate cap visible at that size.
- Views: `--outline`/`--section`/`--for`/`--links` at low caps emit only omission notices on `content` and drop whole outline/section entries; combining two views -> rc 2 `invalid_flag`.
- Accidental probe: `instance up --image --help` treated `--help` as the image value and reached the runtime, failing rc 4 `runtime_error` at `nerdctl ps`; no instance was started and no process was left. (Pre-existing nerdctl logging PID 2425 predates this run.)

## Findings
- **`--links` with a low `--max-chars` emits a truncated, unusable link entry.** Setup: `struct.html` served at `http://127.0.0.1:18765/struct.html` with four `h2`/`h3` sections and four main-content links. Repro: `blip read --allow-private --max-chars 40 --links http://127.0.0.1:18765/struct.html`. Expected, from `read --help`: a `links` array of main-content links under a per-URL budget shared with the view arrays, with omission notices outside the budget. Observed: rc 0, `links` = `[{"text":"","url":"http://"}]`, `sections` empty, notices `… 3 links omitted (93 chars)` and `… 24 chars omitted` in `content`. The final included link is cut mid-value rather than dropped, leaving an empty label and a non-URL. Reproduced deterministically at caps 40, 50, 60, 70, 80 and 100 (two identical runs at 40), with `url` ending `http://`, `http://127.0.0.1:`, `h`, `http://127.`, `http://127.0.0.1:1876`, `http://1` respectively. By contrast, `--outline` and `--section` at low caps dropped whole entries (`outline: []`/`sections: []` plus an omission notice), so array truncation is applied differently between views. The help text does not state whether entries are dropped whole or cut mid-value; the observed link is unusable either way.

## Not tested
- Valid `instance up`/`instance down` paths (excluded by the job).
- Any live search/doctor service (`search`, `doctor --probe`); no SearXNG or public traffic.
- An absolute JSON-size upper bound: only no aggregate cap was observed up to ~198 kB in one read call.
