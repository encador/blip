---
agent: tester
runner: 0309
files: []
---

## Why

`blip read --max-chars` keeps the navigation-first shared rune budget and identical content while improving the performance of choosing whole sections or paragraphs. Exact fits, final LF and blank-line joins, heading and preamble priority, whole-tail omissions, and subsequent line/rune fallback remain public behavior. The outer whole fit counts the final LF, while the inner heading/paragraph/line/rune fit omits that LF. Omission markers are outside the cap and count omitted part text rather than its separator. Decoded JSON `chars` is the rune count of `content` alone.

## Do

Use only the named executable and a disposable HTTP server bound to 127.0.0.1, with `--allow-private`, HTTP 200 `text/markdown; charset=utf-8` fixtures served locally, no redirects/compression, no proxy, public websites, or other services. Explore black-box boundary behavior on small fixtures beyond the two large default-view checks already run: `--section` with multiple selections and `--for` with one or more positive passages. Check changed budget/cut paths by comparing decoded values at nearby caps, using uncapped output and the public rule to set expectations. Use at most 24 CLI invocations, 3 s timeout each. Leave unrelated fence/ranking rules alone. Use scratch below for any files and only write your repository log.


## Read

- Artifact at `b8a3bf2d91ecdfe7b31e267c4dd620db1f6b398c`: /tmp/0309/blip
- Scratch: `/tmp/0309/pi-tester-0314-hl8vp2fe`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
