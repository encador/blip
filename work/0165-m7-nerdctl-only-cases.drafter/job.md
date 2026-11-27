---
agent: drafter
files:
  - internal/runtime/runtime_test.go
  - internal/instance/instance_test.go
  - internal/cli/instance_test.go
---

## Why

M7 (architect job 0163, task 1) narrows blip to one managed runtime:
docker and podman are deleted with the Engine API client and all
socket-detection machinery, `Detect` becomes a parameterless
nerdctl-in-PATH lookup (no ctx, no name), `--runtime` disappears from
`up`/`down` (a passed value is pflag's unknown flag, exit 2), and the
Fake's listing flips to nerdctl's short-id wire unconditionally
(`ShortIDs` is deleted). You freeze the contract's cases red against
the current code and re-measure every affected existing fixture
through the real pipeline before pinning it.

## Do

Write the 10 contract cases below as failing tests (red for their
intended reason, everything else green), in the three test files:

1. `internal/runtime/runtime_test.go` — `Detect` (parameterless, no
   ctx) with PATH stripped (`isolateDetectEnv` is the existing seam)
   → `ErrNoRuntime` whose message names nerdctl and suggests `--url`.
2. Same file — `Detect` with a planted `nerdctl` shim first in PATH
   and `DOCKER_HOST` naming a live unix listener → still nerdctl
   (`Name() == "nerdctl"`), nothing dials. The pinned target
   signature does not exist yet: pin it as the contract states —
   `runtime.Detect()` with no arguments — and let the file fail to
   compile if you must; the intended reason for red is the missing
   signature, and your assertions are the contract.
3. `internal/cli/instance_test.go` — `instance up --runtime docker`
   (and another value, e.g. `--runtime podman`) → pflag unknown flag,
   exit 2, code `invalid_flag`, zero backend mutation calls; `down`
   likewise. The CLI cannot compile against a flagless surface yet if
   you pin it at the runInstanceUp boundary — pin at the CLI test
   boundary (`runInstance`/`blip` entry as the existing tests do):
   today `--runtime docker` parses, so the case is red for the
   intended reason (it reaches the backend instead of refusing).
4. `internal/instance/instance_test.go` — `up` with the fake injected
   → unchanged cold start; the existing flow pins (idempotent,
   adopt-refused, decision table, recreate, down sweep) re-measured
   and green; the fixtures that set `UpOptions.Runtime` /
   `DownOptions.Runtime` (and any `fake.ShortIDs(...)` call — the mode
   is deleted) are adjusted mechanically so the file keeps compiling
   only in the post-M7 shape: delete the `Runtime` field settings and
   the `ShortIDs` calls outright. Where a subtest pinned an
   explicitly-non-default runtime name, that case goes (no runtime
   names exist to pass).
5. Fake default short listing (instance_test.go): state records the
   full id, list answers the 12-char prefix → exit 0, zero mutations —
   the M6 case, now the default mode (no `ShortIDs` call).
6. State records the 12-char prefix of a stored 64-char id → same
   container → exit 0 (Inspect's either-direction prefix resolution
   stays unconditional).
7. A listed short id that is not a prefix of the recorded one → exit
   5 `state_mismatch` stands (re-measured through the pipeline).
8. CLI: `up --help` / `down --help` texts carry no `--runtime` line,
   still carry `--image` (up) and `--url` (both). The positional
   rejection carrier that today rides `--runtime auto` moves to
   another up flag (e.g. `up --url http://127.0.0.1:1 x` or
   `up --image x y`).
9. CLI `no_runtime`: backend un-injected (`InstanceBackend == nil`),
   PATH stripped, plain `instance up` → exit 4 `no_runtime` suggesting
   `--url`, deterministic on every machine (the old case leaned on
   `--runtime podman` + no socket, which stops existing).
10. Deletion pins: `docker.go` and `docker_test.go` are removed by the
    writer's patch (not yours — do not delete them), and the
    cancelled-ctx detection pins in runtime_test.go are deleted by you
    (no dial exists to cancel). Existing runtime_test.go cases that
    pin the candidate order, socket dialing, DOCKER_HOST fall-through,
    named-but-missing runtimes and cancelled ctx are yours to remove
    or rewrite into the two `Detect` cases above; the unknown-runtime
    filtering table goes with the flag.

Re-measure every existing fixture that survives through the real
pipeline before pinning it (the M6 short-id lesson — never assume).
`TestNerdctlDetect` in `internal/runtime/nerdctl_test.go` keeps its
meaning; only its call sites adjust — that adjustment is the writer's
mechanical change, not yours, so its current two-argument calls are
expected to break compile and stay broken until the writer's round.

ErrNoRuntime's message is the contract's: it names nerdctl and
suggests `--url`, and no longer names docker or podman. Pin the
message shape (errors.Is + substring), not an exact string.

## Read

- work/0163-m7-single-runtime.architect/job.md — task 1, the contract
  (the case list above is its 10 cases verbatim in intent)
- internal/runtime/runtime_test.go, internal/instance/instance_test.go,
  internal/cli/instance_test.go — the files you edit
- internal/runtime/fake.go (ShortIDs, listedID, resolvePrefix),
  internal/cli/instance.go (the flagsets you are pinning against)

## Done when

- the new cases fail for their intended reasons and every other pin is
  green (compile failures that are the contract's own shape change
  are acceptable red only if unavoidable — prefer cases that compile
  and fail, and say in your log where you could not)
- `gofmt -l .` empty on the files you touched
- the frozen suite is committed (you do not commit; the runner does)

## Stop if

- a case cannot be produced against the current code, or a
  re-measured existing fixture contradicts what the contract asserts
  — report the measured facts in your log and stop
