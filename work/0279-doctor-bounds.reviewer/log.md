---
status: done
---
## State
Range: 9d50602674f27582a102d20e3be70f4724bffbeb..07d56cb24b70e1a499f05a69235fd6b9184f537e
Blocked: -
## Work
- read: work/0279-doctor-bounds.reviewer/job.md
- read: work/0279-doctor-bounds.reviewer/log.md
- read: /tmp/0279/diff.patch
- read: internal/search/instance.go
- read: internal/search/search_test.go (lines 1320-end; grep for test index)
- read: internal/search/sanitise.go (lines 1-130; capRunes definition, called by the hunk)
- read: internal/search/search.go (lines 25-39; maxBodyBytes const, untyped, same const block)
## Findings
- none
## Uncovered
- Probe with a reason of 600 runes of "é" (2 bytes each) on a 2xx body under the cap: Error is exactly the first 500 runes (1000 bytes), valid UTF-8. The frozen echo tests are ASCII only, so a byte-based cut would still pass them.
- Config with two engines: engines[0].name 501 runes, engines[1] = {"brave", enabled false}: Engines has 2 entries in body order, [0].Name is the 500-rune prefix, [1] is unchanged with Enabled false. Only single-engine bodies are pinned.
- Probe on a 2xx body of 8 MiB+1 bytes that also lists the probed engine in unresponsive_engines with reason "Suspended": OK false and Error names the 8 MiB cap, not "Suspended" (the body bound precedes the unresponsive decode). No frozen case combines the two.
- Preflight and Probe on an exactly-8-MiB valid body (padded content, one result): Preflight returns nil and Probe returns OK true with Results 1. Only Config has an at-cap decode case.
- Probe with a 600-rune engine name against a 2xx body listing [name, "Suspended"] in unresponsive_engines: OK false and Error exactly "Suspended". Shows matching uses the uncapped name and the echo cap touches only Error.
