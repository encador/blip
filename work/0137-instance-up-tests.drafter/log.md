---
status: done
---
## State
Base: a88270d08dd2b116f5c700591983f43808433de1
Done: both frozen test files are written — `internal/instance/instance_test.go`
  (27 cases/subtests: cold start, fresh secrets, idempotent, adopt refused, five
  `state_mismatch` shapes, stale-state cold start, settings-label recreate,
  image mismatch recreate, stopped-container recreate, settings compare,
  flaky healthz, readiness timeout, pull/create failure, name conflict,
  blocking lock, unhealthy recreate, plus the stderr-object shape pin) and
  the `state.Save` section in `internal/state/state_test.go` (round-trip of
  all five keys, 0600, atomic overwrite, parent dirs). Fixture lint: the whole
  suite run verbatim against a scratch reference implementation of the case
  list (`/tmp/0137-instance-up-tests/scratch`, never committed) — all 35
  PASS lines (27 instance, 8 state) and no skips; the measured ids, ports, modes, labels, digests, call
  orders and error objects are in `## Fixture lint` below. Repo gate:
  `go fmt`/`gofmt -l .` empty, `go build ./...` rc 0, `go vet` and
  `go test ./... -count=1` red only in `internal/instance` and
  `internal/state` for the intended absent surface (undefined `Up`,
  `UpOptions`, `state.Save`, `Fake.Publish`); cli, config, egress, read,
  runtime, search green.
Blocked: one case line is unsatisfiable as literally written — case 9's
  parenthetical "the calls contain no `start` op at all in this flow". The
  frozen Fake cannot produce that: `Fake.Create` adds the container stopped
  and only `Start` publishes its port (measured: create → `port-before-start=0
  running=false`; after Start → `port=32768 running=true`), and DESIGN §9
  step 3 pins "create … start, wait for `/healthz`" — so any correct cold
  start records exactly one `start`, of the *fresh* container. The case's own
  subject (a single-run container is never restarted) is what is asserted:
  no `start` of the recorded id, exactly one `start` overall, and the fresh
  id after stop/remove. That reading needs the runner's confirmation; the
  literal reading would pin a flow that never starts its own container.
  Nothing else blocked.
## Work
- read: `work/0137-instance-up-tests.drafter/job.md` - the task, case list,
  file allowlist, freeze and stop conditions
- read: `work/0137-instance-up-tests.drafter/log.md` - the `Base:` stamp
- read: `work/0123-m6-instance.architect/job.md` - task 3 section (the
  contract), the shared library surface, the 2026-11-26 pins
- read: `work/0136-m6-instance-up.runner/job.md`, `.../log.md` - runner
  scope and state
- read: `work/0130-m6-nerdctl-tests.drafter/log.md` - the fixture-lint idiom
  (scratch reference implementation, probe output, no git)
- read: `internal/runtime/fake.go` - `Call`, `Seed`, `Fail`, `FailNext`,
  `Calls`, `Env`, `Pulled`, both port modes, `nameConflict`, `record`
- read: `internal/runtime/runtime.go` - `Backend`, `Container`, `Spec`,
  `NotFound`, `Detect`
- read: `internal/testutil/testutil.go` - `Start`, `Respond`,
  `RespondHealthz`, `Requests`, `Request` (path + User-Agent recording)
- read: `internal/state/state.go` - `Instance`, `Load` taxonomy,
  `DefaultPath`
- read: `internal/state/state_test.go` - the existing case idiom the Save
  section joins
- read: `internal/cli/cli.go` - `fail`/`failAs`, the error object shape,
  exit constants
- read: `internal/cli/cli_test.go` - `decodeErr` idiom
- read: `internal/egress/egress.go` - `NewRequest`'s `blip/<version>` UA pin,
  `NewWithTimeout` rule API (read only; the tests never import egress)
- read: `internal/build/build.go` - `Version` = "dev" in dev builds
- read: `internal/runtime/runtime_test.go`, `docker_test.go` - table/subtest
  idiom and the measured-fixture comment style
- read: `DESIGN.md` §3, §3.1, §5, §9, §10, §11 - output split, names, exit
  map, the decision table and pins, the settings block, the egress rule
- changed: `internal/instance/instance_test.go` - new frozen file, in-package
  (`package instance`), table-driven where natural; helpers prefixed `test*`
  so they cannot collide with the implementation's unexported identifiers
- changed: `internal/state/state_test.go` - appended the `state.Save` section
  (round-trip, 0600, atomic overwrite + no residue, parent directories) in
  the file's existing `state_test` idiom
- changed: `/tmp/0137-instance-up-tests/scratch/...` - scratch only, never
  committed: copies of runtime/Fake(+a `Publish` hook), testutil, state(+a
  reference `Save`), build, a reference `Up` written from the case list, and
  a probe test; the lint harness
- ran: `cp` of DESIGN §10's yaml fence -> `settings.yml`, 20 lines, 428 bytes,
  trailing newline, sha256 `0af3d583…92c83e` (the literal the test pins)
- ran (scratch lint): `go test ./internal/instance/ ./internal/state/
  -count=1` -> `ok … 6.770s`, `ok … 0.002s`: every frozen case green against
  the reference implementation (per-case timings: healthz 0.41s, readiness
  timeout 2.00s, unhealthy recreate 2.00s, lock 0.31s, the rest < 10ms)
- ran (scratch probe): `go test ./internal/instance -run TestProbe -v` ->
  measured output in `## Fixture lint`
- ran (repo, intended-red): `go test ./... -count=1` -> FAIL
  `internal/instance` (undefined `Up`, `UpOptions`; `Fake.Publish` absent)
  and `internal/state` (undefined `state.Save`); cli, config, egress, read,
  runtime, search ok; testutil no test files
- ran (repo gate): `go build ./...` rc 0; `go vet ./...` red only on those
  two packages (`undefined: UpOptions`, `undefined: state.Save`);
  `gofmt -l .` empty
- ran: no git operation of any kind (the drafter role forbids them; the
  commit and tree check are the runner's). Working tree: the two test files
  and this log.

## Cases as written

`internal/instance/instance_test.go`, in-package:

1. `TestUpColdStart` — exit 0; stdout exactly `http://127.0.0.1:<port>\n`;
   one created container, running on the healthz port, name
   `blip-searxng-<uid>`, labels owner/image/settings-sha256 (hex of the
   embedded bytes); non-empty `SEARXNG_SECRET` in the created env and in
   neither file; state loads with url/container_id/backend `fake`/version =
   pinned default ref, mode 0600; state dir holds only `instance.json` and
   `settings.yml`; settings file = embedded bytes at 0644; stderr carries the
   verbatim `Pulling <ref>` line; the recorded `/healthz` request carries
   `blip/<version>`.
2. `TestUpFreshSecrets` — two cold starts (second after `Remove` of the first)
   → two ids, both secrets non-empty and different.
3. `TestUpIdempotent` — seeded healthy agreeing container → 0, the URL line,
   no create/start/stop/remove at all (list and inspect only), settings mtime
   untouched.
4. `TestUpAdoptRefused` — labelled container, no state → 5 `adopt_refused`,
   message names `blip instance down`, no mutations.
5. `TestUpStateMismatch` (5 subtests) — unlabelled recorded id; state url port
   ≠ published port; labelled leftover that is not the recorded id; malformed
   `{`; url-only record → each 5 `state_mismatch`, no mutations.
6. `TestUpStaleStateColdStarts` — state present, container gone, no labelled →
   0, one create, stale `container_id` overwritten with the new id.
7. `TestUpSettingsLabelMismatchRecreates` — wrong settings label, disk settings
   differing → 0, order stop(recorded)/remove(recorded)/create, disk bytes
   rewritten to the embedded bytes at 0644, recreated label = correct sha.
8. `TestUpImageMismatchRecreates` — seeded container labelled with the pinned
   default, `UpOptions.Image` = `docker.io/searxng/searxng:9.9.9` → recreate
   (stop, remove, create), new image label and state `version` equal 9.9.9.
9. `TestUpStoppedContainerRecreates` — stopped container, labels/state agree →
   stop, remove, cold start, 0; no `start` of the recorded id, exactly one
   `start` (the fresh container). See `Blocked:` for the case-line wording.
10. `TestUpSettingsCompare` (2 subtests) — equal bytes: not rewritten (aged
    mtime unchanged); differing bytes: rewritten to the embedded bytes, 0644.
11. `TestUpHealthzFlakyThenReady` — 500, 500, 200 → 0, the URL line, ≥3
    recorded requests (0.41s measured).
12. `TestUpReadinessTimeout` — always 500, ctx 2s → 4 `start_failed`, no
    labelled container left.
13. `TestUpPullFailure` — 4 `pull_failed`, zero creates, no state file.
14. `TestUpCreateFailure` — 4 `start_failed`, no state file.
15. `TestUpNameConflict` — unlabelled squatter holding `blip-searxng-<uid>` →
    4 `start_failed`, exactly one create attempt, nothing under the label, the
    squatter untouched, no state file.
16. `TestUpLockSerialises` — gated healthz holds the first `Up` inside its
    poll; the second `Up` is proven blocked for 300ms, then both return 0,
    both print the URL line, exactly one create across both, no stop/remove.
17. `TestUpUnhealthyRecreates` — running but `503`-shaped (healthz 500), ctx 2s
    → stop/remove of the seeded container before create, then 4 `start_failed`,
    no labelled container left.
18. `TestUpErrorsAreJSONObjects` — the shape pin: pull-progress text then a
    create failure, and adoption refused; one single-line JSON object, last
    line, code field the pinned code, message non-empty.

`internal/state/state_test.go`: `TestSaveRoundTrip` (all five keys),
`TestSaveMode` (0600), `TestSaveAtomicOverwrite` (old bytes gone, one decodable
record, no `.tmp` residue), `TestSaveCreatesParentDirectories`.

## Fixture lint: measured through the real pipeline

The real `instance.Up`/`state.Save`/`Fake.Publish` do not exist yet, so the
repo's only measurable output is the compile failure. Every fixture was
measured by running this same frozen test file verbatim against a scratch
reference implementation of the case list (`/tmp/0137-instance-up-tests/
scratch`, never committed — the 0130 idiom), with the Fake patched with the
`Publish` hook the job pins. Probe output (uid 501 on this machine):

- cold start: `exit=0 stdout="http://127.0.0.1:40401\n"
  stderr="Pulling docker.io/searxng/searxng:2026.11.23-a7163d091\n"`;
  created `id="fake-1" name="blip-searxng-501" running=true port=40401
  image-label="docker.io/searxng/searxng:2026.11.23-a7163d091"
  settings-label="0af3d583…92c83e"`; env keys `[SEARXNG_SECRET]`, secret
  64 hex chars; embedded settings 428 bytes, trailing newline, sha256
  `0af3d583…92c83e`; state file mode 0600, `settings.yml` mode 0644 and
  byte-equal; state dir entries `[instance.json settings.yml]`; state record
  `url="http://127.0.0.1:40401" id="fake-1" backend="fake" version=<ref>`;
  call log `[list pull:<ref> create:blip-searxng-501 start:fake-1
  inspect:fake-1]`; one `/healthz` request, UA `blip/dev`.
- fresh secrets: `first-id="fake-1" second-id="fake-2" differ=true
  both-nonempty=true` (Fake ids are `fake-N`; `Remove` drops the env, so the
  first secret is read before it).
- idempotent: `exit=0 stdout="http://127.0.0.1:36083\n" stderr=""
  calls=[list inspect:seeded-1] mutations=[]`, settings mtime before == after.
- mismatch: malformed `{` → `exit=5 stderr={"error":{"code":
  "state_mismatch","message":"state: parse …: unexpected end of JSON
  input"}}`; url-only → `exit=5 state_mismatch`; adopt → `exit=5` message
  contains `blip instance down`.
- recreate: `calls=[list inspect:seeded-1 stop:seeded-1 remove:seeded-1
  pull:<ref> create:blip-searxng-501 start:fake-1 inspect:fake-1]`,
  disk settings rewritten (`equal-embedded=true mode=644`), new id `fake-1`,
  settings label = the embedded sha.
- stopped: `calls=[list inspect:seeded-1 stop:seeded-1 remove:seeded-1
  pull:<ref> create:… start:fake-1 inspect:fake-1] starts=1` — one start, of
  the fresh container (the measured reason for the case 9 reading).
- failures: pull → `exit=4 {"error":{"code":"pull_failed"…}} creates=0`, no
  state; create → `exit=4 start_failed` with the `Pulling <ref>` line before
  it; name conflict → `exit=4` message `fake: create blip-searxng-501: engine
  status 409: container name "blip-searxng-501" is already in use`,
  `labelled=0`.
- Fake mechanics: create without `Publish` → `id="fake-1" port-before-start=0
  running=false`; after `Start` → `port=32768 running=true`.
- readiness timeout: `exit=4 elapsed=2.01s {"code":"start_failed"}
  labelled-left=0`, call log ends `… stop:fake-1 remove:fake-1`.
- measured per-case wall time (scratch): cold start/fresh/idempotent/adopt/
  mismatch/stale/recreate/settings-compare/pull/create/conflict < 10ms;
  flaky healthz 0.41s; lock 0.31s; readiness timeout 2.00s; unhealthy
  recreate 2.00s.

## Notes for the runner / writer

- **Case 9 wording.** See `Blocked:`. If the runner wants the literal pin
  ("no `start` op at all"), the case is unsatisfiable against `runtime.Fake`
  and DESIGN §9 step 3; the assertion is written to the pin's subject instead
  and the two lines in the test's doc comment say so.
- **The embedded settings fixture is a literal.** The job says "compare
  against the `go:embed` variable in-package", but the variable's identifier
  is not pinned anywhere and a guessed name would break the package for a
  reason unrelated to the contract. The test therefore carries DESIGN §10's
  block verbatim (one trailing newline, no leading blank line; 428 bytes,
  sha256 `0af3d583…92c83e`) as `testEmbeddedSettings`; the settings file,
  the `com.blip.settings-sha256` label and the "differing bytes" cases all
  compare against it. A writer whose `settings.yml` differs (extra text, no
  trailing newline) fails loudly with both byte strings, which is the
  contract the writer job states ("embedded verbatim from DESIGN §10").
- **Helpers are `test*`-prefixed** because the file is in-package: a plain
  `containerName`, `labelOwner` or `defaultImage` would collide with the
  implementation's own unexported identifiers (the scratch reference
  implementation collided immediately, which is how this was found).
- **stdout is asserted as the URL line plus `"\n"`** — "the URL line" in
  DESIGN §3/§9 and the `SEARXNG_URL=$(blip instance up)` rationale.
- **Shape pin placement.** Every failing case decodes stderr through the same
  helper (exactly one JSON object, code non-empty), and
  `TestUpErrorsAreJSONObjects` pins the "single line, last line, text around
  it stays text" shape on two flows.
- **No commit.** The drafter role forbids all git operations. Suggested
  subject for the runner: `0136 m6-instance-up: frozen test suite for
  instance up`; body points at `work/0137-instance-up-tests.drafter/log.md`.
