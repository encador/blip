---
status: done
---
## State
Range: acb9b55aa0c17e8f055eeaa41e3b188640bf56c6..19fcf751614801ea13cf9331faf75897328a7843
Blocked: -
## Work
- read: work/0135-m6-nerdctl-fix-review.reviewer/job.md
- read: work/0135-m6-nerdctl-fix-review.reviewer/log.md
- read: /tmp/0135/diff.patch
- read: internal/runtime/nerdctl.go
- read: internal/runtime/nerdctl_test.go
## Findings
- none
## Uncovered
- Start, Stop or Remove of a missing id where the fake exits 2 with stderr `no such container: cid` -> plain error, errors.Is(err, NotFound) false (the exit-1 guard in notFoundShaped is unpinned; case 8 only exits 1).
- Create where the fake exits 1 with stderr `bind: cannot assign requested address` (no allocation phrase) -> exactly one invocation and an error carrying that stderr (the dropped "bind:" marker is unpinned; case 3 always carries "address already in use", case 9 is a name clash).
- Create where the fake exits 1 with stderr `Bind for 127.0.0.1:9001 failed: port is already allocated` on an unpinned spec -> exactly two invocations, second publish port differs from the first (the "port is already allocated" marker is unpinned; only "address already in use" is tested).
- Inspect where the fake exits 1 with stderr `no such container: abc123` -> errors.Is(err, NotFound) true and the error names `inspect abc123` (inspect now shares the classifier with start/stop/rm; only "no such object" is tested on inspect).
- Stop of a missing id where the fake exits 1 with stderr `NO SUCH CONTAINER: cid` -> errors.Is(err, NotFound) true (case-insensitive match is unpinned; all NotFound cases use lowercase).
