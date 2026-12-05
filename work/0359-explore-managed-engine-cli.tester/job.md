---
agent: tester
runner: 0355
files: []
---

## Why

The managed default exposes exactly seven enabled engines: google cse, google cse images, github, stackoverflow, mdn, duckduckgo (`!ddg`), and brave (`!br`). The latter two are selectable web engines even if upstream yields no results or fails. The CLI consumes recognized bang tokens, attributes results if any, and distinguishes unresponsive engines from unknown bangs.

## Do

Give `/tmp/0355/with-disposable-candidate` the absolute path of a shell script in the listed tester scratch. It will start a fresh isolated managed instance and run the script with `ARTIFACT` and an explicit loopback `TEST_URL`, then clean up. Only send requests through those variables to this managed instance; no service or network modifications and no repository edits except your log. Explore `!ddg` and `!br` for a representative query, asserting the query is stripped, no unknown bangs, correct result attribution when present, and exit 0 with results or 3 without. A bounded named diagnostic for the pair may return 0 or 5 based on engine health, but both rows must remain enabled and there must be no call-level problems. Use timeouts (25 s per search, 35 s for the pair, 120 s total inside helper). Log only counts, exit/status and public error classifications, not actual instance addresses, runtime identifiers, raw stderr, or private setup details.


## Read

- Artifact at `54076913d5a6cf1f0d905581fdfce727f7dbb764`: /tmp/0355/candidate
- Scratch: `/tmp/pi-tester-0359-zfzi3v4m`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
