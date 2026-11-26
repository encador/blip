---
status: done
---
## State
Base: 71b12e4581db7323235cc112a81680f5f614c117
Done: `instance up` implemented (lock, state read/Save, §9 decision table, cold start with the embedded settings, readiness poll), `state.Save`, `Fake.Publish`; the whole gate is green, M1–M5 pins untouched.
Blocked: -
## Work
- read: work/0138-instance-up-impl.writer/job.md - the task.
- read: internal/instance/instance_test.go - the frozen contract (17 Up cases + the stderr-shape pin).
- read: internal/state/state.go, internal/state/state_test.go - Load/DefaultPath and Save's four frozen cases.
- read: internal/runtime/runtime.go, internal/runtime/fake.go - Backend, Detect, NotFound, Spec, the Fake's create/start/pending-port and call-log behaviour.
- read: internal/egress/egress.go - NewWithTimeout/NewRequest (the UA pin is automatic).
- read: internal/cli/cli.go - failAs and the §3 error-object shape, reimplemented here because the package cannot import cli.
- read: internal/testutil/testutil.go - beyond `## Read`: case 1/11/16 assert the recorded path and User-Agent, so I checked what the server records and how Respond replaces per-path answers.
- read: DESIGN.md §9–§10, §12; DECISIONS.md (2026-11-26 entries); work/0123-m6-instance.architect/job.md task 3 - the pins transcribed by the tests.
- read: go.mod - to see the existing require blocks before adding flock.
- read: $(go env GOMODCACHE)/github.com/gofrs/flock@v0.13.2/flock.go, flock_unix.go - beyond `## Read`: case 16 runs two Ups in one process, so I confirmed Lock() blocks in unix.Flock with no in-process short-circuit that would let the second Up through (it does block per open file description; only a *reused* Flock short-circuits).
- changed: internal/instance/settings.yml - new file, the §10 block; byte-compared against the test's `testEmbeddedSettings` literal before running anything (426 bytes, identical).
- changed: internal/instance/instance.go - new package: `UpOptions{Runtime, Image, Backend}`, `Up`, and the flow split into run (list + state.Load + `fs.ErrNotExist` vs malformed), decide (§9 step 2 in order: completeness, inspect/NotFound, owner label, state-url port, leftover labelled containers, settings label, image label, running, healthz), recreate (stop 5 s → remove → cold start, one plain-text notice per mutation), coldStart (settings compare/write 0700/0644, fresh 32-byte crypto/rand hex secret, pull progress to stderr verbatim, create with HostPort 0 + three labels + the file bind at /etc/searxng/settings.yml, start, inspect for the port, readiness poll, state.Save, URL line only), waitReady (egress.NewWithTimeout(1 s, 30 s, "127.0.0.1") + egress.NewRequest, 200 ms, 30 s ceiling, ctx checked every iteration and carried by each request), the runtime value check, the XDG lock acquisition with its two fallbacks, and a local failAs. Down/DownOptions deliberately not declared (task 4).
- changed: internal/state/state.go - `Save`: json.Marshal, MkdirAll(parent, 0700), os.CreateTemp in the same dir, 0600, close, rename, temp removed on every path.
- changed: internal/runtime/fake.go - one new field `published` and `Publish(port)`: the next zero-HostPort Create records that port as pending (applied on Start) and clears it, so the following zero-HostPort create resumes 32768+n; a nonzero Spec.HostPort is untouched and does not consume it. Nothing else in the Fake changed.
- changed: go.mod, go.sum - `github.com/gofrs/flock v0.13.2` as a direct require (plus `golang.org/x/sys v0.50.0` indirect), added from the module cache with `GOPROXY=off go get` + `go mod tidy`; no other module versions moved.
- ran: `GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off go get github.com/gofrs/flock@v0.13.2` -> added; then `go mod tidy` -> no error, flock direct, x/sys indirect.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> GATE-OK (empty gofmt output).
- ran: `go test ./internal/instance/ ./internal/state/ ./internal/runtime/ -count=1` -> ok all three (instance 4.7 s).
- ran: `go test ./internal/instance/ ./internal/state/ -count=1 -v` -> every frozen case and sub-case PASS, none skipped.
- ran: `go test ./internal/instance/ ./internal/state/ -count=1 -race` -> ok (the lock case's two goroutines are clean).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> green across the whole tree: cli, config, egress, instance, read, runtime, search, state (M1–M5 pins unchanged, no test or fixture touched).

Spec/test notes (no unresolved conflict, nothing stops):

- The architect job 0123 task 3 line "labels match but stopped → stop/rm/recreate, **no `start` call ever recorded**" cannot hold against the Fake: Create leaves a container stopped and only Start publishes the pending port, so the cold start must start the *fresh* container. The frozen case 9 already transcribes the corrected pin ("the recorded container is never started", exactly one start call, the fresh one), and the writer job's `## Do` says "start; inspect for the published port" — I implemented that, so the job text and the test agree.
- DESIGN §9's "recorded backend cannot inspect the recorded id" is implemented as the job's table spells it: the record's `backend` is checked for presence only (empty → 5 `state_mismatch`), not compared to the detected backend's name, because one backend is in play per run and no frozen case exercises a name mismatch. Flagging it so a later task can pin it deliberately.
- One detail no frozen case pins: when `state.Save` fails after a successful readiness, the container just started is stopped and removed too, so the promise "a failed `up` leaves no container" holds for the `settings_write` path as well. The error object still carries `settings_write`/5 naming instance.json.
- Notices: `blip: recreating container <id>: <reason>`, `stopped`, `removed`, `creating`, `starting`, `removed` — plain text, one line per mutation (plus the one recreate reason line); only the error object is JSON and it is always stderr's last line, which the stderr-shape pin checks.
