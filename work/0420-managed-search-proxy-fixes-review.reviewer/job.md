---
agent: reviewer
files: []
---

## Why

Review only the post-candidate validator/help fix and focused test refinements. Keep SOCKS5/SOCKS5h URI hostnames/IPs and numeric ports, preserve spelling, and perform no network lookup or dial. The first version introduced a scan trace to IDNA conversion (GO-2026-7051); the loader now validates bounded ASCII DNS labels (including IDNA A-labels) or IPv6 literals, without Unicode-to-IDNA conversion. Repeated scan matches baseline only, with the pre-existing egress trace outside Task 2. Candidate source gate and repeated real normal-rootless lifecycle/live acceptance passed with exact ordered 30-entry pool, path-only record/status, seven enabled outcomes and four successes; reuse/mismatch/refresh and final teardown passed. No live checks in this review.

Tests must distinguish the exact selected input and scan all stderr for invalid-value echoes. Test improvements pin the mixed-case hostname, no dial for both a listening URL and a file containing a listener, valid single environment input, no read on a different nonexistent source, no search proxy env effects on explicit flag and env instance URLs, winning blank pool flag, and secret separation. Existing CLI fake pins bind source/target; runtime's named TestNerdctlCreate independently pins read-only with no second mount. Targeted tests passed. Do not access the private fixture.

## Do

Review `73683650e601e9c293330c58dd4a6301bbc948d8..91424d1f1cb1d2f6ba0993472770886d39541f46` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/0416/pi-reviewer-0420-2wnlq7d7/diff.patch` - patch
- `internal/proxyconfig/config.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/instance_test.go` - source at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
