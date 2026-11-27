---
agent: architect
milestone: M7 — single managed runtime
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0163 — single managed runtime (M7)

## Why

M6 shipped three backends (Docker Engine API, podman compat socket,
nerdctl CLI) behind `--runtime auto`. The user decided on 2026-11-27
to keep a single managed runtime — other setups point `--url` at an
instance they run themselves, which the contract already provides.
Which of the three is measured, not taste:

- **nerdctl is the only backend with a green live record.** The M5
  and M6 closing smokes both ran live on nerdctl (up, search with
  real results, doctor, down, idempotent re-up). docker was never
  live-tested on this machine — it is not installed.
- **Measured 2026-11-27, podman fails live twice over.** Its socket
  is inactive by default (`podman.socket: inactive`; blip's
  detection found nothing until `systemctl --user start
  podman.socket`), and after manual enablement `blip instance up
  --runtime podman` exits 4 `start_failed` on this SELinux-Enforcing
  host: the settings bind mount carries no relabel flag, the
  container gets `Permission denied: '/etc/searxng/settings.yml'`,
  and never answers `/healthz`. The same container with `:Z` is
  healthy. The fix would be a new bind-mount argv shape frozen in
  three backends' pins; deleting the code path deletes the defect.
- **nerdctl's detection needs no daemon opt-in**: `nerdctl` in PATH,
  no socket dial. docker/podman detection is socket-first and
  therefore environment-fragile.

Consequences the plan owns: the Fake's *default* id shape must
become nerdctl's wire — short (12-char) `ps -q` listings, the mode
`ShortIDs` deleted, since no full-id-listing backend remains — and
the short-id comparison pins of M6 task 5 become the default-mode
pins. And with one runtime the `--runtime` flag itself goes (user
decision, 2026-11-27): `up|down` take no runtime flag at all,
detection is always nerdctl, and a passed `--runtime` is just an
unknown flag (pflag's own refusal, exit 2 `invalid_flag`) — the
same closed-surface rule as search's absent `--engines`.

## Do

Phase 0 — contract edits, my own commit, before task 1's dispatch:

- DESIGN §9: usage `blip instance up [--image TAG]` — **the
  `--runtime` flag is removed from both commands**; the detection
  table collapses to one row (nerdctl in PATH) plus the none →
  exit 4 `--url` row; the docker/podman `PortBindings` bullet and
  every socket pin (dialable candidate, socket-activated podman,
  `DOCKER_HOST` fall-through) are deleted; the nerdctl caveats
  (Go-side port, no `--rm`, file bind) stay. A passed `--runtime`
  is an unknown flag under §3's ordinary flag rules — no special
  message, no removal-notice code.
- DESIGN §9, error registry: `no_runtime` (4) now means exactly one
  thing — detection found no nerdctl in PATH; the named-but-missing
  half of its M6 meaning goes with the flag. The message still
  suggests `--url`.
- DESIGN §12: the rejected-modules row for Docker client libraries
  notes no Engine API client exists at all now.
- DECISIONS, one entry dated 2026-11-27: the single-runtime
  reduction, the `--runtime` flag's removal (detection is always
  nerdctl; a passed `--runtime` is an unknown flag), and the Fake
  default flip, with the evidence above.
- PLAN: M7 row added (open) with the case sketch and acceptance.

Task 1 — the nerdctl-only reduction, one runner task
(drafter → writer → reviewer).

Contract decisions the section leaves nothing open about (drafter
files: `internal/runtime/runtime_test.go`,
`internal/instance/instance_test.go`,
`internal/cli/instance_test.go`; writer files:
`internal/runtime/runtime.go`, `internal/runtime/docker.go` (deleted),
`internal/runtime/fake.go`, `internal/instance/instance.go`,
`internal/instance/down.go`, `internal/cli/instance.go`, plus
`internal/runtime/nerdctl_test.go` for `Detect` call sites only —
no behavioural pin there changes).

- `Detect` finds nerdctl by `exec.LookPath` and nothing else — no
  dial, no `DOCKER_HOST`, no socket paths, **no name parameter**
  (with the flag gone there is nothing to name): found is
  `&nerdctlBackend{}`, absent is `ErrNoRuntime`, whose message
  stops naming docker and podman — it names nerdctl and suggests
  `--url`. **`Detect` sheds
  its `ctx`** — no cancellation-error class exists once nothing
  dials; the two library callers and `nerdctl_test.go`'s call
  sites adjust mechanically. The candidate machinery
  (`allCandidates`, `dockerCandidates`, `podmanCandidates`,
  `namedCandidates`, `dockerHostSocket`, `dialable`,
  `detectDialTimeout`) is deleted with `docker.go`.
- The runtime flag is gone end to end: `up`'s and `down`'s
  flagsets lose `--runtime`, both usage texts lose the line,
  `UpOptions`/`DownOptions` lose `Runtime`, and `validRuntime`
  is deleted from `instance.go` and `down.go` together — the
  same one-error-shape rule needs no sync clause without a
  flag to validate.
- The Fake: `ShortIDs` and the mode are deleted; 12-char-prefix
  listing (ids longer than 12 chars, shorter ids unchanged) is
  **unconditional** — the only real backend's wire. `Inspect`'s
  either-direction prefix resolution stays (nerdctl accepts
  abbreviated ids). The Fake's two port modes stay: zero-HostPort is
  the healthz-test seam, not a backend model; nerdctl's own
  allocation/retry pins live in `nerdctl_test.go` untouched.
- Doc comments stop describing docker/podman as managed backends;
  "docker-CLI shape" as a *description of nerdctl's own CLI
  behaviour* may stay where it is a fact about nerdctl. `nerdctl.go`
  itself is behaviourally unchanged.
- `state.Instance.Backend` and doctor stay untouched: the record
  echoes as read, and `internal/state/state_test.go` +
  `internal/cli/doctor_test.go` keep their `"docker"` fixture values
  — legacy records are data, not a validation site.

Cases (the drafter freezes red where the current code disagrees, and
re-measures every affected existing fixture through the real
pipeline before pinning it — the M6 short-id lesson):

1. `Detect` PATH stripped (`isolateDetectEnv` is the existing seam)
   → `ErrNoRuntime` whose message names nerdctl and suggests
   `--url`;
   `TestNerdctlDetect`'s existing subtests (shim on PATH → backend,
   never executed; absent → `ErrNoRuntime`) keep their meaning,
   call sites adjust to the parameterless signature.
2. `Detect` with a planted `nerdctl` shim first in PATH and
   `DOCKER_HOST` naming a live unix listener → still nerdctl:
   detection ignores docker entirely, nothing dials.
3. The flag is gone from the surface: `instance up --runtime
   docker` — and any other `--runtime` value — is pflag's unknown
   flag, exit 2 `invalid_flag`, zero mutation calls; `down`
   likewise.
4. `up` with the fake injected → unchanged cold start; every
   existing flow pin (idempotent, adopt-refused, decision table,
   recreate, down sweep) re-measured and green, the fixtures that
   set `Runtime` adjusted mechanically.
5. Fake default short listing: state records the full id, list
   answers the 12-char prefix → exit 0, zero mutations (the M6
   case, now the default mode).
6. State records the 12-char prefix of a stored 64-char id → same
   container → exit 0 (the Inspect prefix resolution this path
   rides stays on unconditionally).
7. A listed short id that is not a prefix of the recorded one →
   exit 5 `state_mismatch` stands.
8. CLI: `up --help` / `down --help` texts carry no `--runtime`
   line, still carry `--image` (up) and `--url` (both); the
   positional-rejection carrier that today rides `--runtime auto`
   moves to another up flag.
9. CLI `no_runtime`: backend un-injected, PATH stripped, plain
   `instance up` → exit 4 `no_runtime` suggesting `--url`,
   deterministic on every machine (today's case leans on
   `--runtime podman` + no socket, which stops existing).
10. Everything deleted is gone: `docker.go` and `docker_test.go`
    removed with the writer patch; the cancelled-ctx detection pins
    go with the socket machinery (no dial exists to cancel).

Out of scope: doctor, search, read, the state record's `backend`
value, the argv pins in `nerdctl_test.go` (its Detect call sites
adjust, nothing else), the image pin, §10 settings, Windows.
Nothing beyond the role file.

Acceptance for the task: the project gate, plus greps: no
`newEngineClient` / `PortBindings` / `dockerCandidates` /
`podmanCandidates` / `DOCKER_HOST` / `podman.sock` / `--runtime`
under `internal/`; the `state_test.go`/`doctor_test.go` fixture
lines named above are the only remaining `docker` strings in test
data.

## Read

- DESIGN §9 as edited in phase 0, §3–§5 (error object, exits), §12;
  the new DECISIONS entry; PLAN M7 row.
- `internal/runtime/runtime.go` (Detect, candidates, dialable),
  `docker.go` (the Engine API client being deleted), `fake.go`
  (the id-shape mode, port modes, prefix resolution), `nerdctl.go`
  (unchanged, the shape the Fake must now model).
- `internal/instance/instance.go` (`validRuntime` and its
  message — the code being deleted — plus the decide table's
  `sameContainer`), `internal/instance/down.go` (its own copy,
  also being deleted), `internal/cli/instance.go` (the flagsets
  and usage strings).
- The M6 evidence: `work/0123-m6-instance.architect/log.md`
  (smoke facts), `work/0158-m6-short-id-fix.runner/log.md` (the
  short-id wire), `work/0161-short-id-review.reviewer/log.md`.
- The 2026-11-27 live probes in `## Why` (mine, this session).

## Done when

- Every case above green; `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` green, tree clean.
- The M1–M5 pins untouched and green; `nerdctl_test.go`'s pins
  unchanged in meaning (call-site-only adjustments).
- My closing smoke, live on this machine, with podman's socket
  deliberately left active (adversarial: detection must not care):
  `blip instance up` → URL line; `blip search` against it green;
  `blip doctor` five-key record, `backend: "nerdctl"`; `blip
  instance down` → clean; second `up` idempotent 0;
  `--runtime docker` and `--runtime podman` → exit 2, the
  unknown-flag refusal; machine as
  found, the `sq` container untouched.
- Closing commit: PLAN M7 row done, log `status: done`, scratch
  removed.

## Stop if

- A pin proves unsatisfiable — the runner reports it; the pin is
  corrected in place before any writer cycle (the 0063/0074
  lesson), and never relaxed silently.
- The live smoke contradicts a pin — nerdctl's measured wire
  differs from what the re-frozen Fake models — `Blocked:` with
  the measured error; a pin change is a new task section, never a
  writer improvisation.
- A reviewer proposes resurrecting docker/podman behaviour (a
  removal-notice error code, a compat alias, reinstating the
  `--runtime` flag) — refused: the registry stays closed, the
  surface stays flagless, and the `--url` message is the whole
  hint.
- A task fails a third time at the same point — `Blocked:`, no
  further replacement job.
