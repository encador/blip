---
status: done
---
## State
Base: 0384f6f1a3bd2077b9e31e5dafb9a04ba5d54e08
Done: all three `runtime.Detect(...)` call sites in `internal/runtime/nerdctl_test.go` are parameterless; the `imageRef` const (with its comment) is restored in this file; `gofmt -l internal/runtime/` empty. No assertion, argv pin, shim shape or fixture value touched.
Blocked: -
## Work
- read: work/0166-m7-nerdctl-callsites.drafter/job.md
- read: work/0166-m7-nerdctl-callsites.drafter/log.md
- read: internal/runtime/nerdctl_test.go
- read: work/0163-m7-single-runtime.architect/job.md (task 1, the Detect/`nerdctl_test.go` clause)
- read: /tmp/0150-instance-up-fix3-review-pins.drafter/tree/internal/runtime/docker_test.go (recovered the deleted const verbatim: the tree no longer holds it, and git is off-limits)
- read: /tmp/0147-instance-up-fix2-review-pins.drafter/probe/internal/runtime/docker_test.go (same const, byte-identical, so the value is not a single-snapshot artefact)
- changed: internal/runtime/nerdctl_test.go - call sites 136 (`fakeNerdctl.backend`), 589 (`TestNerdctlDetect/fake on PATH`), 607 (`TestNerdctlDetect/absent from PATH`): `runtime.Detect(context.Background(), "nerdctl")` -> `runtime.Detect()`; nothing else in those lines changed
- changed: internal/runtime/nerdctl_test.go - added after the import block, verbatim from the deleted docker_test.go:
  `// imageRef is the image every create and pull case names.`
  `const imageRef = "docker.io/searxng/searxng:2026.11.23-a7163d091"`
- changed: internal/runtime/nerdctl_test.go - `context` import kept: 20 other uses remain (`context.Background()` in Pull/Create/Inspect/List/Start/Stop/Remove calls), so nothing else needs removing
- ran: `grep -n "runtime.Detect(" internal/runtime/nerdctl_test.go` -> 3 sites before the edit, 0 with arguments after; 3 parameterless
- ran: `gofmt -l internal/runtime/` -> empty
- ran: `go vet ./internal/runtime/` -> `nerdctl_test.go:136:33: not enough arguments in call to runtime.Detect have () want (context.Context, string)`; expected per the job (the writer's patch makes `Detect()` exist)
- ran: `go test ./internal/runtime/ -count=1` -> build failed on exactly the `Detect()` signature: nerdctl_test.go 136/589/607 plus runtime_test.go 112/143 (the other drafter's file, not mine). No redeclaration of `imageRef`, so the moved const is compatible with the already-deleted docker_test.go
- ran: fixture lint -> not applicable/blocked by design: no fixture was written or changed here, and the package cannot compile until the writer lands `Detect()`, so no fixture can be driven through the pipeline from this tree state. The file's measured fixtures (`inspectJSON`, `stoppedInspectJSON`, the `no such object` / `no such container` stderr, the docker-shape .Image sha) are untouched and keep the measurement comments job 0130/0133 stamped.

## Notes for the runner

- The file's header doc comment still describes the route as
  "`Detect(ctx, "nerdctl")`". It is a comment, not a call site, so the
  job's "only the call sites and the imageRef const" scope leaves it
  as written; it is stale once the writer's patch lands. Flagging,
  not changing.
- `imageRef` text had to be recovered from a prior job's tree snapshot
  (/tmp/0150...): `docker_test.go` is already gone from this branch
  and git use is forbidden for this role. Two independent snapshots
  agree byte-for-byte, and the value matches the pull/create argv
  logged by job 0130 and `defaultImage` in `internal/instance`.
