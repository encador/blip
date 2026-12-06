---
agent: reviewer
files: []
---

## Why

Re-review only the fixes: real 2.4.2 demonstrated `image inspect repo@A` can report A from another tag while create uses the exact alias targeting B; `images --no-trunc --format '{{json .}}'` gives distinct exact Name/Digest rows. Fix validates exact alias pre-destruction, checks new container's actual `.Image` before Start, and takes actual digest from the regular Inspect (no extra call on reuse). Real `.Image` immutable across retag tests for both mutable and immutable create. Default refresh once after guards regardless of cache, exact-ref only; create `repo@digest` with no implicit pulls, labels/state retain selected ref. Pin/resolve/pull failure must keep recorded container/files, stdout empty. Caller cancellation binds stop/remove/create/etc as before; only post-failure cleanup detached. A real 30 s failed readiness poll with live caller now pins ordinary recreate; separately pinned default cancel during readiness and explicit cancel after pull. Runner measured exact full gate green with no format hits, including corrected inspect and settings wrapper fixtures. Verify fixes against the rules and call out only material remaining gaps. No tests/run needed by reviewer.

## Do

Review `33585e2d3c290555f106c53cd76e8cc540779533..21b7006941da86d1a7cc25026e584f201b9907ed` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0372-4dmzmkhh/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/runtime/runtime.go` - source at review head
- `internal/runtime/nerdctl.go` - source at review head
- `internal/runtime/fake.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
