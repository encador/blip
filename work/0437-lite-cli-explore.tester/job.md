---
agent: tester
runner: 0431
files: []
---

## Why

Task 1 replaces the managed CLI with two independent commands. Search takes positional words (literal punctuation, Unicode, old prefixes and interior `-`) or a lone `-` for trimmed stdin (64 KiB before trimming, 1–500 runes after trimming and no blank query). One GET to the fixed DuckDuckGo Lite HTTPS origin, no ambient or search-specific route settings, redirects, retries, cookies or follow-up. Wire-shape and individual status boundaries already have scripted acceptance. Organic success gives exit 0 and one-line `{"query":...,"results":[{"title":...,"url":...,"snippet":...,"truncated":...}]}`; recognized empty gives exit 3, `results: []` and quiet stderr; bad args 2, transport failure 4, upstream refusal 5 with structured stderr and no stdout. Read remains separate, including one-per-line URL stdin, plain text, same-site redirects, view flags, and stdout JSON arrays. Help/version are offline; old commands/flags are errors. No state persists across calls.

## Do

Choose a short exploratory pass beyond the already measured individual wire and failure cases: realistic cross-invocation mixes (e.g. piping/stdin with independent read, positional option terminator and literal flags, refusal then immediate clean retry by the *caller*, differing help/valid invocations, or other public combinations). Observe streams, exits and local request traces; do not follow organic result URLs. Do not rerun the project gate or read source, test source, diffs, or other logs. Artifact bytes built at source commit `e37a33e`; subsequent commits up to stamped HEAD only change job records. SHA-256 `6ba64cacb076dd064be6d8559f8c8bba37daeec37ded60dbdaad029bdf3ca775`.

Create a `probe.sh` in your provided scratch and run it only with `unshare -Urnm sh /tmp/pi-tester-0437-kdi0yn5j/lab.sh` (helper creates private mounts and a loopback-only namespace, starts the authorized fixtures, sanitizes environment, sets `$BLIP_ARTIFACT`, and tears server down). Use `timeout --foreground 5s "$BLIP_ARTIFACT" ...` on every invocation, at most 14 invocations, 30 s total inside the lab; no intentionally stalled probes. The only authorized service is the supplied local TLS fixture mapped to the fixed name in that namespace. No live provider, pool files, old state, runtime/container, actual install or nonlocal/network calls outside this lab.

The fixture serves two organic results on `search` by default; exact synthetic query `empty-fixture` → structurally empty 200, `challenge-fixture` → structural 200 challenge, `status429` → HTTP 429, `relative-redirect` → 302. For read use `https://lite.duckduckgo.com/read-start` (302 to same-origin `/read-final`) and `/read-final` (200 plain text `Independent read.`). `wire.jsonl` in scratch counts requests with kind/origin plus method, URL, headers and TLS facts; only synthetic requests are logged. The trace is available after each call and the lab shuts down after the probe. No rebuild or substitute artifact.


## Read

- Artifact at `36eee263d96b08c1de63f989568340fa33fad242`: /tmp/0431/blip
- Scratch: `/tmp/pi-tester-0437-kdi0yn5j`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
