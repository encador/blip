---
status: done
---
## State
Range: e4306ac2f2da1d026d9d9f4678997555be60275c..c70f1aab7d9c9c256733a4da9b94514e54237334
Blocked: -
## Work
- read: work/0514-review-stdin-freeze.reviewer/job.md
- read: work/0514-review-stdin-freeze.reviewer/log.md
- read: /tmp/pi-reviewer-0514-91b67g0w/diff.patch
- read: internal/cli/read_test.go (grep; 960-1035 held-pipe test; 2805-2890 newReadSOCKS; 2932-2950 helpers)
- read: internal/cli/search_test.go (1-80; 355-525 changed rows)
- read: internal/cli/cli.go (Run, readCappedStdin)
- read: internal/cli/read.go (grep; runRead, readNamedURLs, readOne)
- read: internal/cli/search.go (1-110)
- limitation: read.go readOne / read.Fetcher internals not opened; judged only that runRead calls readNamedURLs before any fetch, which is what the held-pipe and no-request claims depend on.
- limitation: no test run (reviewer has no shell); held-pipe failure mode (2 s wait, not post-EOF assertion) taken from the job, not observed.
- limitation: newReadSOCKS mode "" with no ports was read (serve records the CONNECT target and returns without dialing), so the usable-pool stdin rows cannot reach an origin if validation regresses.
## Findings
- none
## Uncovered
- optional: `search -` and `read -` with a partial, unterminated stdin write (e.g. "ducks" with no newline) held open, then cancel; expect exit 2, empty stdout, one invalid_flag line naming stdin interrupted, no fetch. Exercises cancellation after some bytes are buffered rather than an empty pipe.
- optional: `read -` held open with a stdin body already over the 1 MiB cap is never reached by cancellation; a cancel after the cap is crossed should still report the cap diagnostic, not the interrupt message. Pins which diagnostic wins when both apply.
