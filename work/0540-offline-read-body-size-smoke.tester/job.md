---
agent: tester
runner: 0529
files: []
---

## Why

Independent runtime check of the freshly built Task 3 CLI at the reviewed revision (only records since source review); SHA-256 `9220947e3299740ad4a5b23ec6a5a0cf7ce70d436f48afcd4d52d08b5629f78b`. Verify identity first. Successful default/section objects carry integer full_chars for the complete selected body before budget and chars for emitted runes, including markers. At the exact full_chars default rerun, raw decoded text is byte-faithful and HTML is its full assembled Markdown including separators and final LF. Small-cap previews keep old cascade/markers and report truncation even when normalization alone omits raw whitespace. Section metadata consumes additional budget; full_chars still counts all matched deduplicated sections in document order with no preamble, even if no metadata fits. Outline, links and failures have no full_chars.

## Do

Use a fresh fixture in the private scratch below and fresh readiness state (or bind the fixture's own ephemeral port in the harness). Offline only. Use isolated HOME, clear ambient proxy config, force `--no-proxy --allow-private` for the loopback fixture only. Only loopback HTTP service; no public DNS, provider calls, proxies, installation, user skill paths, persistent config, or source/diff/test/worker-log reads. Run the named artifact, never an installed binary. Bound every CLI launch including help/guide with `timeout --foreground 5s` and the whole smoke with `timeout --foreground 90s`; stop fixture on exit. Use your own setup and assertions, record counts/streams and minimal reproduction for discrepancies; write only your log in the repo.

Exercise raw Markdown (small cap dropping a section, exact reported-size rerun preserving whitespace; a whitespace-only normalization preview if separate fixture needed) and Unicode HTML (preamble and multiple headings, small cap, exact reported-size rerun, emitted chars includes markers). Compare a roomy reverse+duplicate multi-section selection to one with no metadata entries fitting; the marker-only result has the same full_chars, no preamble or other unselected text, and no stderr. Check absence on outline, links and failures. Capture `read --help` and `skill show` and compare to local CLI results: single success exit 0/one-element stdout array, single failure empty stdout/one JSON stderr error/specific exit (use a controlled HTTP error, exit 5), the approved mixed success/failure control exit 0/ordered stdout array with inline failure, and all-failed exit 7/stdout array, stderr empty for both multi cases. Both docs teach the actual streams and exits, exact default full_chars rerun and extra section budget; no recommendation to parse single-failure stdout or size a section view by the field alone. The mixed and all-failed controls are the only multi-URL launches; no additional compatibility or multi-URL scenarios.


## Read

- Artifact at `a2bd81421f48bb0db941930437f55b854ab7df82`: /home/pi.guest/dev/blip/bin/blip
- Scratch: `/tmp/pi-tester-0540-raf4nn2p`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
