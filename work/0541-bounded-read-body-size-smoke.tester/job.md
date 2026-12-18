---
agent: tester
runner: 0529
files: []
---

## Why

Independent timed acceptance of reviewed Task 3 CLI, freshly built at the revision below. Verify SHA-256 `0a399fd32b9c3e27231e42ed49376bae275fd3dbdd77539c66b8ef7951bb37cd`. `chars` counts emitted content runes including markers, `full_chars` the uncapped selected body runes. Default pass-through exact decoded bytes when fitting (no LF addition/removal or seam normalization); a preview retains old cascade/markers and reports even whitespace loss. For HTML count rendered joins and final LF. `--section` size is all matched deduplicated sections in document order without preamble or unselected sections, independent of metadata/body budgets. Both text surfaces should distinguish single and multiple URL streams, exact default rerun on unchanged content, and extra section metadata budget.

## Do

Prepare a self-contained smoke harness first in the private scratch below, then make **one** timed launch of that harness, e.g. `timeout --foreground 90s python3 <harness> ...`, covering fixture startup, readiness, CLI calls/assertions, and shutdown. Record exact outer command, exit and measured elapsed time, and wrap every CLI call in `timeout --foreground 5s`. Do not split runtime into separate launches around the envelope, launch any preliminary unbounded artifact probe, or omit timing evidence. Use an ephemeral fresh loopback-only fixture with fresh readiness, isolated HOME, cleared proxy env, `--no-proxy --allow-private` for fixture reads only. Only run the named artifact; no source/diff/worker logs, live traffic, public DNS, external compatibility checks, installation, or user paths. Only your log may be written in the repo.

Verify raw Markdown (small cap with the section marker; exact cap from full_chars returns the source; whitespace-only normalized preview still truncates), Unicode HTML (preamble and multiple headings, small cap with markers, exact full_chars rerun matches full render), reverse+duplicate section selection at roomy and metadata-empty caps (same selected size, marker-only at tiny cap, empty stderr), and absence on outline and links. Capture read help and skill show; compare with local CLI observations for single success exit 0 one-element stdout array, single HTTP failure exit 5 empty stdout one JSON error on stderr, the approved mixed case exit 0 array with inline error, and all-failed exit 7 ordered array with inline errors. Multi stderr empty, no full_chars on failure. Verify both docs teach exact default rerun and extra section metadata room; no recommendation to parse single-failure stdout or treat full_chars as whole section budget. Those mixed and all-failed cases are the only multi-URL cases. No additions. Log measured counts, streams, discrepancies and any untested checks.


## Read

- Artifact at `f67095bb5cd19e0cd0b780e97d20fb43e5ae645a`: /home/pi.guest/dev/blip/bin/blip
- Scratch: `/tmp/pi-tester-0541-9_02wu0r`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
