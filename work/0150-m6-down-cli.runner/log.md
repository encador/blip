---
status: done
---
## State
Base: 8b5433c7fd553eadd9ebf2ce4a04bf361242723d
Task: 0123 task 4
Done: delivered — instance down, the real up|down CLI branch, the
`--` resolution and the full exit-code registry; gate fully green
(build/vet/gofmt/test), every M1–M5 pin green, two review rounds
clean (0153 triaged and fixed, 0156 no findings), scratch removed
Blocked: -
## Work
- read: work/0123-m6-instance.architect/job.md (task 4), DESIGN §3–§5/§9
  (as folded at 9451d3b), DECISIONS 2026-11-26
- read: internal/instance/instance.go, instance_test.go,
  internal/runtime/fake.go, internal/state/state.go,
  internal/cli/cli.go, search.go, search_test.go, cli_test.go
- dispatch: 0151 drafter -> frozen the task-4 case list (down cases in
  instance_test.go, new cli/instance_test.go, the stub-era case in
  search_test.go re-frozen; overlay-verified satisfiable); freeze red only
  on the missing surface
- commit: 5043861 0150 m6-down-cli: freeze the task-4 case list via drafter 0151
- dispatch: 0152 writer -> down.go, cli/instance.go, cli.go branch; gate
  green on my own run; one deviation (branch parses the subcommand word
  before the real flagset — the frozen flag cases require it) judged
  correct and recorded
- commit: a532e6b 0150 m6-down-cli: instance down + real up|down CLI branch via writer 0152
- dispatch: 0153 reviewer -> finding 1 (sweep aborts at first backend
  failure; recorded-branch failure strands record+sweep) + 5 uncovered
- triage: finding 1 accepted; finding 2 (no_runtime leaves the record)
  discarded — DESIGN §9's down paragraph maps down's 4 to "no runtime /
  backend failure" itself; ctx-cancellation case discarded — the 9451d3b
  detachment pin covers up's post-failure cleanup only; down positional
  and bogus-runtime cases pinned (already correct)
- dispatch: 0154 drafter -> five pins (2 red, 2 green CLI, shared
  untouched-assert helper)
- commit: be5dedd 0150 m6-down-cli: pin review 0153's cases via drafter 0154
- dispatch: 0155 writer -> down best-effort: every step attempted, first
  failure reported once after; gate green on my own run
- commit: 1ac34ea 0150 m6-down-cli: down best-effort sweep via writer 0155
- dispatch: 0156 reviewer (fix slice) -> no findings, 5 composed uncovered
- dispatch: 0157 drafter -> two representative pins (state-remove failure
  still sweeps; first-failure-wins with a working leftover), measured green
- commit: 94b4774 0150 m6-down-cli: pin review 0156's composed cases via drafter 0157
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
  — fully green at every commit
## Decisions
- The CLI injection seam is an exported var `cli.InstanceBackend
  runtime.Backend` (nil in production → Detect), passed through
  UpOptions/DownOptions — the contract's "fake backend injected through
  the options" needed an exported seam because the cli tests are package
  cli_test; given to the drafter before any test froze.
- `no_runtime`'s CLI pin uses `instance up --runtime podman` un-injected:
  this machine has no podman socket, so a named-but-missing backend is
  deterministic; no other CLI test may run un-injected (the machine's own
  nerdctl is reachable otherwise).
- The stub-era case the contract's file list missed lives in
  search_test.go (`TestInstanceSubcommandWithGlobalsBeforeWord/"valid url
  before up"`), not cli_test.go — search_test.go was added to drafter
  0151's files; cli_test.go was audited and needed no change (its cases
  pin unknown_command/help, which survive the new branch).
- The compile gap at the freeze (cli/instance packages build-fail on the
  missing surface) is the intended failing reason, not a violation; the
  drafter overlay-verified every case satisfiable before freezing.
- Writer 0152's deviation (dispatching the subcommand word before the
  globals-only flagset so up/down's own flags parse) is correct — the
  literal job text would have rejected --runtime as unknown; every M1
  precedence pin stayed green.
- Review 0153 finding 2 and the cancelled-ctx case discarded with the
  DESIGN/contract reasons above; review 0156's five composed cases pinned
  as two representatives per the composition rule.
- The live nerdctl smoke and the PLAN M6 close are the architect's
  milestone close, per the task-4 section ("mine, at the close") — not
  run here.
