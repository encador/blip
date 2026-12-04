---
agent: tester
runner: 0327
files: []
---

## Why

`blip --version` is top-level only (three build-info lines, empty stderr). After a command word a *parsed* version flag, even an assignment, is unknown: exit 2, empty stdout, one JSON error line identifying `--version`; parse errors precede help and URL validation in that same parse. A literal after `--` is not a flag in that parse; a child never dispatched due to parent help never parses its args. Valid help is text with empty stderr, wins over a bad URL, and retains established routing: known command section, unknown word composed document; `instance` help before a known child uses the instance section. The last parsed `--url` wins. `read --help` appears verbatim in composed help and explains a 20000-character default (0 selects default), a per-URL budget shared by content and the view’s arrays in every view, and omission notices outside the budget. There is no hard aggregate or JSON-size bound. Read returns an array and applies the budget independently to each entry.

## Do

Explore combinations beyond straightforward single-flag invocations: assignments, literal delimiters and option values in the fallback paths, and precedence with a bad/replaced URL and valid help. Also try differently sized Markdown documents in one read call with a low cap; compare entries to individual calls and inspect help for misleading wording. Do not invoke an unguarded valid `instance up/down` or any operation requiring a live search/doctor service. Only use the named artifact; no source, diffs, logs, or other builds.

Unset `BLIP_SEARXNG_URL` and `SEARXNG_URL`; use fresh HOME and XDG state/config/runtime directories inside the named scratch. Only local loopback HTTP for disposable read fixtures, with `--allow-private`; no public traffic, SearXNG, nerdctl, credentials, or load tests. Use 5 s per CLI invocation and at most 90 s total probes. Stop any server and write only your log in the repository.


## Read

- Artifact at `60bdc0387a5b6dee891f6b3c4595df353bf75b98`: /tmp/0327/tester-artifact/blip
- Scratch: `/tmp/0327/pi-tester-0333-ou7e3p12`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
