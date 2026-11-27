---
status: done
---
## State
Base: 973f97a88c8e473424758abff0cd4f0190c61b74
Task: 0123 task 2
Done: delivered — the nerdctl CLI backend implemented, frozen suite
green (12 cases / 44 subtests incl. the 5 review pins), full gate
green, tree clean.
Blocked: -
## Work
- read: work/0129-m6-nerdctl.runner/job.md, work/0123-m6-instance.architect/job.md
  (task 2 + Why), internal/runtime/runtime.go, internal/runtime/nerdctl.go,
  internal/runtime/nerdctl_test.go, internal/runtime/docker.go (NotFound
  parity), jobs SKILL.md
- measured: real nerdctl 2.4.2, read-only — `inspect --format {{json .}}`
  of sq is docker-shape with sha `.Image` and the ref only in
  Config.Labels; `ps -a --filter label=x=y -q` (exit 0, ids per line);
  start/stop/rm of a missing id exit 1 with "no such container: <id>"
  (vs inspect's "no such object"); never touched sq, never created
  containers.
- dispatch: 0130 drafter -> nerdctl_test.go frozen, 7 cases / 26
  subtests; 17 red against the stub for the intended reason, the 2
  detection subtests green (task-1 pin, regression only).
- commit: 945d5e3 0129 m6-nerdctl: freeze nerdctl backend cases
- dispatch: 0131 writer -> nerdctl.go implemented (docker-CLI argv,
  Go-allocated port + one fresh-port retry, docker-shape inspect with
  Image from com.blip.image, NotFound on no-such-object,
  ps --filter label=… -q), runtime.go stub removed. Tree = files: +
  log; gate green under my own run.
- commit: b851ff5 0129 m6-nerdctl: implement the nerdctl CLI backend
- dispatch: 0132 reviewer -> 2 findings + 5 uncovered corners.
- dispatch: 0133 drafter (review pins) -> pins 1 (NotFound mapping,
  red) and 2–5 (regression, green on arrival; pin 2 measured green —
  see Decisions).
- commit: acb9b55 0129 m6-nerdctl: pin review findings; 725d52a
  review record
- dispatch: 0134 writer (fix) -> shared notFoundShaped/notFoundError
  over both measured phrases, start/stop/rm wrap NotFound,
  allocationShaped loses the bare "bind:" marker. Gate green.
- commit: 19fcf75 0129 m6-nerdctl: map no-such-container to NotFound
  in start/stop/rm
- dispatch: 0135 reviewer (fix patch) -> no findings; 5 uncovered
  permutations discarded (see Decisions).
- commit: 3777ad3 fix-review record. Final gate run green, tree clean.
## Decisions
- Create port ownership: the nerdctl backend allocates via
  net.Listen("127.0.0.1:0") when Spec.HostPort is 0 and honours a
  nonzero HostPort as passed-in — the contract's in-backend retry
  (fresh port on allocation-shaped failure) requires the backend to
  own allocation, and the frozen retry case uses HostPort 0. The
  drafter flagged the ambiguity; this reading satisfies both the
  task-2 port text and the shared library surface.
- Case 7 (detection) stayed green at freeze: task 1 implemented
  Detect/exec.LookPath; it is a regression pin, not a new-behaviour
  pin. No vacuous-pass problem.
- Review finding 2 (allocationShaped's bare "bind:" marker over-broad)
  measured as unreachable by any real nerdctl failure shape: the
  name-clash stderr carries no bind marker (drafter measured), and
  mkdir/stat failures don't either; the real allocation failure
  matches "address already in use" regardless. Discarded as
  real-input-unreachable; the classifier was still tightened in the
  fix (harmless, keeps the doc honest) and the name-clash
  single-invocation pin (green) guards it.
- Review uncovered 5 (pull nil writer) already correct by the
  io.Discard guard; pinned anyway as a regression pin since the
  drafter was already dispatched.
- Fix-review uncovered list (exit-code guard, marker variants,
  inspect "no such container", case-insensitivity) discarded: each is
  a pure permutation of already-pinned classification rules; every
  real nerdctl failure shape is pinned.
- Writer's small deviation accepted: Inspect now shares the
  classifier, so it also accepts "no such container" — a strict
  superset of the frozen "no such object" pin, more robust, pin green.
