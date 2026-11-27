---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/state/state_test.go
---

## Why

Task 3 of architect job 0123 (`work/0123-m6-instance.architect/job.md`):
`internal/instance` `up` — blocking lock, embedded settings, the §9
decision table, the cold-start sequence and `state.Save`. The Backend
surface is frozen (tasks 1–2); every case rides `runtime.Fake` plus
`testutil`'s healthz server, no live container.

## Do

Write the failing test suite for `instance.Up` (DESIGN §9–10, the
2026-11-26 pins) in `internal/instance/instance_test.go` (in-package
`package instance`, so the embedded settings bytes are reachable), and
the `state.Save` cases in `internal/state/state_test.go` (joins the
existing idioms there). The implementation does not exist yet: the
frozen suite fails for the absent surface (compile errors for
`instance.Up`/`state.Save` are the intended first failures; after
scaffolding stubs if you need a runnable baseline, remove them — the
committed suite must be red only for the intended reasons).

Environment per test: set `XDG_STATE_HOME`, `XDG_RUNTIME_DIR` (and
sometimes `TMPDIR`) to `t.TempDir()` subdirs so paths isolate. State
path = `$XDG_STATE_HOME/blip/instance.json`, settings path =
`$XDG_STATE_HOME/blip/settings.yml`, lock =
`$XDG_RUNTIME_DIR/blip/instance.lock`. Container name
`blip-searxng-<uid>`, label `com.blip.searxng="<uid>"` (`os.Getuid()`),
image label `com.blip.image`, settings label
`com.blip.settings-sha256` (hex sha256 of the embedded bytes).
Default image ref (empty `UpOptions.Image`):
`docker.io/searxng/searxng:2026.11.23-a7163d091`.

Port wiring: `runtime.Fake` gets one new hook (the writer adds it; use
it freely): `func (f *Fake) Publish(port int)` — the next
zero-HostPort Create publishes that port instead of the internal
sequence. Start `testutil.Start(t)`, `RespondHealthz(200)`, then
`fake.Publish(port-of-s.URL)` so the cold-start poll lands on the
healthz server. The seeded-container cases seed `HostPort` directly
with the server's port.

The surface under test:

    Up(ctx, UpOptions{Runtime, Image string, Backend runtime.Backend}, stdout, stderr) int
    DownOptions / Down — task 4, do not test here.

Cases for `internal/instance/instance_test.go` (each its own
table-driven test where natural; measure every fixture through the
real pipeline before pinning):

1. **Cold start end-to-end**: fresh env, Fake + healthz → exit 0;
   stdout is exactly the URL line `http://127.0.0.1:<healthz port>`;
   state file loads via `state.Load` and its url equals the printed
   URL, `container_id` equals the created id, `backend` "fake",
   `version` = the image ref (default ref when `Image` empty); file
   mode 0600; no temp residue in the state dir (only `instance.json`
   and `settings.yml` exist under `$XDG_STATE_HOME/blip`); settings
   file exists, mode 0644, bytes equal the embedded settings bytes
   (compare against the `go:embed` variable in-package); the settings
   label on the created container equals the sha256 hex of the
   embedded bytes; the created container carries the image label and
   `SEARXNG_SECRET` is present in the created env (non-empty) and
   never appears in the state file or settings bytes; pull progress
   forwarded: the Fake writes `Pulling <ref>` and stderr contains that
   line verbatim; the healthz request the testutil server recorded
   carries the blip User-Agent (`blip/<version>`) and nothing but
   127.0.0.1 was dialed (testutil recorded ≥1 request).
2. **Fresh secrets**: two cold starts (second after `Remove` of the
   first container, or a fresh Fake) → the two created containers'
   `SEARXNG_SECRET` env values differ and both are non-empty.
3. **Idempotent**: seed a running labelled container with matching
   labels (image, settings sha), `HostPort` = healthz port; write an
   agreeing state file (`url` with that port, `container_id`,
   `backend` "fake", `version` = image ref); settings file already on
   disk with the embedded bytes (record its mtime). `Up` → 0, the URL
   line on stdout, and **zero mutation calls** (no stop/remove/create
   in `Calls()`; list and inspect only) and the settings file mtime
   unchanged.
4. **Adoption refused**: seeded labelled container, no state file →
   5, error object on stderr is single-line JSON with code
   `adopt_refused` and a message containing `blip instance down`; no
   mutation calls.
5. **state_mismatch** (each 5, code `state_mismatch`, no mutations):
   a) state records a backend that cannot inspect the recorded id
   (seed nothing; state `container_id` "gone", backend "fake") but no
   labelled container exists → wait: that is the cold-start case
   (state present, container gone, no labelled → cold start). For the
   inspect-failure mismatch use a state whose recorded id resolves to
   an **unlabelled** container (seed an unlabelled container with that
   id) → 5;
   b) state url port ≠ the container's inspected/published port
   (labels match, container running) → 5;
   c) a labelled container exists that is not the recorded id (state's
   recorded container also present, plus a second labelled leftover)
   → 5;
   d) malformed state file (`{`) → 5;
   e) state record without `container_id`/`backend` (url only) → 5.
6. **State present, container gone, no labelled** → cold start: exit
   0, a create recorded, the stale state overwritten with the new id.
7. **Settings label mismatch → recreate**: seeded running labelled
   container with a wrong `com.blip.settings-sha256`, state agreeing;
   settings file on disk with the embedded bytes, mtime recorded →
   `Up` → 0, call order recorded: stop(recorded id), remove(recorded
   id), then create; settings file rewritten (bytes may be equal —
   assert mtime/content via the recorded order instead: assert the
   settings write happened **after** the remove by checking the file
   was rewritten when disk bytes differ: make disk bytes differ before
   `Up`, assert after that they equal the embedded bytes); recreated
   container has the correct sha label.
8. **Image label mismatch with a different `--image`**: seeded
   running labelled container whose `com.blip.image` is another ref,
   `UpOptions.Image` = `docker.io/searxng/searxng:9.9.9` → recreate
   (stop, remove, create) and the new container's image label and the
   state `version` equal the passed ref.
9. **Labels match but stopped**: seeded stopped container, state
   agreeing, healthz live → stop, remove, cold start, exit 0; and
   **no `start` call is ever recorded** (the calls contain no
   `"start"` op at all in this flow).
10. **Settings compare**: cold start with settings bytes already on
    disk equal → not rewritten (mtime unchanged); bytes on disk
    differing → written with the embedded bytes, mode 0644.
11. **Transient healthz failure**: healthz answers 500, 500, then
    200 (counter in the `Respond` handler) on cold start → exit 0.
    Keep the poll bounded (the ceiling is 30 s; the case must run in
    ~1 s — the two 500s land within the first few attempts).
12. **Readiness never under a short ctx**: cold start, healthz always
    500 (or gated closed), ctx with a ~2 s deadline → 4, code
    `start_failed`, and the created container was stopped and removed
    (no container left in the Fake: list by label returns none).
13. **Pull failure**: `fake.Fail("pull", err)` → 4, code
    `pull_failed`, no create recorded, no state file written.
14. **Create failure**: `fake.Fail("create", err)` → 4, code
    `start_failed`, no state file.
15. **Name conflict (Task-1 Fake fidelity pin)**: seed an
    **unlabelled** container holding the flow's name
    `blip-searxng-<uid>`; no state, no labelled container → cold
    start's create hits the Fake's 409-shaped conflict → 4
    `start_failed`, no container created by the flow.
16. **Blocking lock**: first `Up` cold-starts against a gated healthz
    (handler parks until a channel closes) so it holds the lock inside
    its poll; once the testutil server has recorded ≥1 healthz
    request, launch a second `Up` in a goroutine (it blocks on the
    flock); close the gate → first `Up` → 0; second `Up` serialises,
    runs the decision table, finds the container healthy → 0 with
    zero mutation calls of its own (assert via the call log: exactly
    one create total). Both return 0.
17. **Unhealthy running container → recreate** (decision-table
    completion): seeded running labelled container, labels and state
    agree, healthz always 500, ctx short enough to bound the case
    (own deadline ~2 s) → the flow treats it as not-healthy: stop,
    remove, cold start; the fresh container also fails the poll
    within the ctx → final 4 `start_failed` and no container left.
    (If measured differently — see Stop if.)

Error-object shape pin (one test): whatever the failing case, stderr's
error lines are single-line JSON `{"error":{"code":…,"message":…}}`
(Decode each stderr line, assert the code field; codes above).

Cases for `internal/state/state_test.go` (new file section, existing
idioms):

- `Save` round-trips all five keys (url, container_id, backend,
  version, started_at) through `Load`.
- `Save` writes mode 0600.
- `Save` is atomic: overwrite a pre-existing file, assert the content
  is all-or-nothing new bytes and no `*.tmp`/residue entries remain
  in the dir besides the target file.
- `Save` creates parent directories.

Run the suite; every case must fail for its intended reason (absent
surface / absent Fake.Publish first, then behaviour once the writer's
stubs are understood), everything else green (`go build ./...`, `go
vet ./...`, `gofmt -l .` empty, the M1–M5 packages green). Commit the
frozen suite (one commit, subject
`0136 m6-instance-up: frozen test suite for instance up`).

## Read

- `work/0123-m6-instance.architect/job.md` — task 3 section (the
  contract; the case list above transcribes it, the DECISIONS/DESIGN
  pins win on any wording drift)
- `DESIGN.md` §9–§10 (the pins and the settings block), §3 (the
  stderr object), §11.3
- `internal/runtime/fake.go`, `internal/runtime/runtime.go` (the
  Backend surface, `NotFound`, seeding and failure injection)
- `internal/testutil/testutil.go` (`Start`, `Respond`,
  `RespondHealthz`, `Requests`)
- `internal/state/state.go`, `internal/state/state_test.go` (existing
  idioms)
- `internal/cli/cli.go` (`failAs` — the error object shape Up itself
  now writes to stderr)

## Done when

- both test files exist, in the existing idioms, table-driven where
  natural, and the whole-tree gate is green except the intended
  reds: `go build ./...` (internal/instance may fail to build only
  while the surface is absent), `go vet`, `gofmt -l .` empty
- the suite is committed on the task branch

## Stop if

- a case proves unsatisfiable against the frozen Backend surface
  (e.g. the Fake cannot express it) — report the measured conflict,
  do not invent a harness outside `runtime.Fake` + `testutil`
