---
agent: drafter
files:
  - internal/cli/instance_test.go
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/instance/instance_test.go
---

## Why

M6 task 4 (job 0123, task 4, runner 0150) closes the milestone's CLI
surface: `blip instance down` and the real `instance up|down` CLI
branch replace the M1 stub. The library they call is frozen by task 3:
`instance.Up(ctx, UpOptions{Runtime, Image, Backend}, stdout, stderr) int`
is green with 43 pins in `internal/instance/instance_test.go`;
`runtime.Fake` (seeded containers, failure injection per op, call log)
and `testutil`'s healthz server are the fake-tested pipeline. The
writer lands `internal/instance/down.go`, `internal/cli/instance.go`
and the `internal/cli/cli.go` branch change after the tests are
frozen; the tests fail now because that surface does not exist —
that is the intended failing reason.

## Do

Freeze the task-4 case list below as behavioural tests in the existing
files' idioms. Everything is fake-tested through the injected
backend — no live containers, no daemons, no real detection in a
test that could find the machine's own nerdctl. Match the case
spelling of `internal/instance/instance_test.go` (testRunUp,
testWantFailure, testWantRecreate, testSeedBlip, the stderr-line
helpers) and `internal/cli/search_test.go` (isolate, runCLI,
decodeErr, the own-flagset idiom).

**The injection seam** (runner decision, already made — write the
tests against exactly this): the writer adds one exported variable
to `internal/cli`:

    // InstanceBackend is the runtime backend `blip instance up|down`
    // use instead of detection. It is nil in production and exists so
    // the fake-tested flows can inject runtime.Fake (DESIGN §2).
    var InstanceBackend runtime.Backend

`instance up|down` pass it through `UpOptions.Backend` /
`DownOptions.Backend`; nil means Detect. Tests set it (with cleanup
restoring nil) and never rely on the machine's runtimes. For the one
`no_runtime` CLI case, inject nothing and pass `--runtime podman`
(podman has no socket on this machine, so a named-but-missing backend
is deterministic) — no other CLI test may run un-injected.

**`internal/instance/instance_test.go` — down cases** (same file,
same helpers; `Down(ctx, DownOptions{Runtime, Backend}, stdout,
stderr) int`):

1. seeded container + state → stop (assert `-t 5`, i.e. Call.Seconds
   5) then remove recorded, state file gone, exit 0, nothing on
   stdout; plain-text mutation lines on stderr.
2. a second labelled leftover swept too (the crashed-run case):
   both containers stopped and removed.
3. inspect NotFound at every step → 0: state recorded id unknown to
   the backend, or no state, NotFound from stop/remove — tolerated.
4. no state, no containers → 0.
5. malformed state (garbage bytes) → file deleted, label sweep still
   runs, exit 0.
6. a backend op failing mid-sweep (e.g. Fail("remove")) → 4
   `runtime_error`, single-line JSON object.
7. lock held → a second Down serialises behind a first holder and
   completes (same shape as the existing TestUpLockSerialises).

**`internal/cli/instance_test.go` — new file, the CLI surface:**

- up flag surface: `--runtime auto|docker|podman|nerdctl` each
  accepted (parse-level; with the fake injected, a bogus name is the
  only invalid one) and an unknown value → 2 `invalid_flag`;
  `--image ""` → 2; a positional after up's flags → 2;
  `instance up -- --help` → 2 `invalid_flag` (the DECISIONS
  2026-11-26 `--` resolution: pflag's terminator ends flags, what
  follows is a positional).
- `instance up --help` → exit 0, usage text listing `--runtime` and
  `--image`; `instance down --help` symmetric listing `--runtime`
  only.
- `down` accepts `--runtime`, not `--image`: `instance down --image x`
  → 2 `invalid_flag`.
- a passed `--url` on up/down in either position is validated (bad →
  2 `invalid_flag`) and otherwise unused (a good one does not change
  the flow — up with a fake backend succeeds all the same).
- bare `instance` / `instance foo` → `unknown_command` 2, unchanged
  from M1.
- exit-code mapping with the fake backend injected through the
  options — each registry code renders the single-line JSON object
  and exits: `no_runtime` 4 (`instance up --runtime podman`,
  un-injected, message suggests `--url`), `pull_failed` 4 (Fail pull),
  `start_failed` 4 (Fail create), `runtime_error` 4 (Fail list at
  entry), `adopt_refused` 5 (labelled container, no state),
  `state_mismatch` 5 (malformed state file), `settings_write` 5
  (settings path occupied by a directory).
- up success through the CLI with the fake runtime + testutil
  healthz (Fake.Publish wired to the healthz port): exit 0, the URL
  line alone on stdout, pull progress and the mutation lines plain
  text on stderr.
- down success through the CLI: exit 0, empty stdout.

**`internal/cli/search_test.go` + `internal/cli/cli_test.go` —
re-freeze the stub-era cases to the new contract:**

- `TestInstanceSubcommandWithGlobalsBeforeWord` /
  "valid url before up" currently pins the M1 stub (`not_implemented`
  2 naming instance up). Re-freeze it: with the fake backend injected
  (seeded healthy + state, isolate env) `instance --url ok up` is
  exit 0 — the case's point (instance up is a known command, a
  global flag may precede the word) survives, the stub expectation
  does not.
- Audit every other up/down-touching case for stub-era expectations
  (`TestInstanceBranchLocks`, `TestStubCommandURLPrecedence`,
  `TestGlobalFlagBeforeCommandAndBareInstance`, the usage-text
  asserts): re-freeze any that pinned the stub; keep every
  invalid_flag/unknown_command/help case as is — those stay green.
  `--bogus` on down stays `invalid_flag` 2 (down's real flagset
  rejects it).

Measure before you pin: run each fixture through the real pipeline
where the pipeline exists (the Fake, testutil, the existing Up) —
the CLI cases cannot run yet (the branch is a stub) and that is
their intended failing reason. Freeze, then run the suite: every new
case fails for the intended reason (missing Down / missing CLI
surface / the re-frozen stub expectation), and every other package
and untouched test stays green. Note in your log that
`internal/cli` will not compile until the writer lands the seam —
that is expected at the freeze, not a violation. Do not commit; the
runner commits the frozen suite.

## Read

- `work/0123-m6-instance.architect/job.md` — task 4 (the contract)
- DESIGN §9 (as folded at 9451d3b), DECISIONS 2026-11-26 (registry,
  `--` resolution), §3–§5
- `internal/instance/instance.go` — Up's shape, exit/registry codes,
  lock, stderr idiom
- `internal/instance/instance_test.go` — every helper named above
- `internal/runtime/fake.go` — Seed/Publish/Fail/FailNext/Calls
- `internal/testutil/testutil.go` — Start/healthz
- `internal/cli/search.go` — the own-flagset idiom up/down inherit
- `internal/cli/cli.go` — the instance stub branch, checkURLFlag,
  fail/failAs
- `internal/cli/search_test.go` — isolate, the stub-era cases

## Done when

- every case above is written, each failing for its intended reason,
  everything else green (the cli package's compile gap excepted and
  named in your log)
- your log lists each case, its measured basis, and the freeze run

## Stop if

- a case cannot be produced through the fake pipeline, or the
  contract contradicts a measured fact — report it, do not invent
  around it
