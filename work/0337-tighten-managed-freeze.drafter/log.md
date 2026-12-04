---
status: done
---
## State
Base: d9611739f64610f4e7b93b95f792743880bcc9e5
Done: tightened the six M13 tests/helpers in `internal/instance/instance_test.go`; gofmt/vet/build clean; same six test names, same 13 subcases, same 3 green / 10 red baselines and reasons. No commit.
Blocked: -
## Work
- read: work/0337-tighten-managed-freeze.drafter/{job,log}.md
- read: work/0334-managed-instance-correctness.architect/job.md (Task 1)
- read: work/0336-pin-managed-instance.drafter/{job,log}.md
- read: work/0335-managed-instance-correctness.runner/{job,log}.md
- read: internal/instance/instance_test.go (helpers and the six M13 cases)
- read: internal/instance/instance.go (running path, writeSettings, waitReady, error messages)
- read: internal/runtime/fake.go, internal/runtime/runtime.go (Spec fields, call log)
- read: internal/testutil/testutil.go (Request shape: no method field)
- changed: internal/instance/instance_test.go - rewrote only the new M13 block (from `testRequestCount`, line 3524, to EOF); `diff` hunks all start at line >= 3521. Added a handler-recorded `testTrace` of "METHOD /path" for exact GET traces, `testWantReadOnly` (no pull, create, start, stop or remove), `testWantOrder`, and `testFile`/`testCaptureFile`/`testWantSameFile` (identity via `os.SameFile`, bytes, aged mtime, mode). `testObserveBackend` now records the file at the Create call's `spec.BindSource` (the actual mount) and at pull/stop/remove. URL refusals assert the stderr message names both the recorded url and the expected canonical endpoint. The transient redirect assertion records the stat error at the direct 204 and requires `os.ErrNotExist`. The persistent redirect case observes the request trace only and uses a public 1 s caller context with tolerant bounds (fail not before deadline-250 ms, not after 3 s). Transient running/cold and the three equal-bytes settings rows are table-driven. Net block size 595 lines (was 595).
- ran: `gofmt -l internal/instance/instance_test.go` -> no output.
- ran: `go vet ./internal/instance` -> no output; `go build ./...` -> ok; `go vet ./...` -> ok; `gofmt -l .` -> no output.
- ran: `go test ./internal/instance -run '^(TestUpIdempotentDirect204KeepsStateAndSettings|TestUpRecordedURLDisagreement|TestUpStoppedNoncanonicalURLRecreates|TestUpTransientRedirectThenDirect204|TestUpPersistentRedirectColdFailsAtCallerDeadline|TestUpSettingsEqualBytesMode)$' -count=1 -v` -> 3 green subcases PASS, 10 red subcases FAIL for the expected old behaviour (log /tmp/0335/new-cases.log).
- ran: `go test ./... -count=1` -> every package passes except `internal/instance`, whose only failures are the 10 expected red M13 subcases; all pre-existing instance tests and the wrong-port/malformed-url, differing-byte and write-failure controls pass (log /tmp/0335/full-suite.log).
- ran: achievability probe: copied the tightened test file into /tmp/0335/blip-new (the earlier drafter's scratch copy with only the specified canonical-URL, no-redirect-readiness and equal-bytes-chmod behaviours patched) and ran the six tests -> all 13 PASS; transient rows 0.21 s each (second GET /healthz after the 200 ms poll), persistent redirect 1.01 s (retried to the 1 s caller deadline), URL rows pass with a message naming recorded and canonical URLs (log /tmp/0335/accept-probe.log). The real tree keeps the old implementation, so its measured baseline is the 3/10 above.

### Fixture lint — measured facts
- URL disagreement: old flow returns the recorded noncanonical URL verbatim on stdout for every row (`http://example.invalid:<port>`, `https://127.0.0.1:<port>`, `.../searxng`, `.../?q=1`, `.../#top`), exit 0; so the recorded url is the fixture fact the red baseline reports. The probe passes with exit 5, empty stdout, zero recorded requests, and a message naming the recorded and expected URLs.
- Direct 204 / stopped recreate / already-0644: the handler-recorded trace equals exactly `[GET /healthz]`, proving the method capture and the absence of other requests; settings and state stay the same file (identity, bytes, aged mtime, mode) — these assertions pass green on the old tree.
- Transient redirect running/cold: old trace is `[GET /healthz GET /landing]`; the probe's trace is exactly `[GET /healthz GET /healthz]`. Cold's direct-204 stat is `file does not exist` (`os.ErrNotExist`) and the state is saved after success (probe pass).
- Persistent redirect: old trace `[GET /healthz GET /landing]`; probe trace is repeated `GET /healthz` only, exit 4 `start_failed`, empty stdout, stop before remove, no labelled container, no state file, at 1.01 s against the 1 s deadline.
- Equal-bytes settings: at Create the observed file is the flow's actual `spec.BindSource`; old mode there is 0600 (red), probe 0644 with the seeded file's identity, bytes and aged mtime unchanged; recreate observes the 0600 file at pull/stop/remove and pull -> stop -> remove -> create order; already-0644 stays unchanged (green on both trees).

### Baselines (unchanged verdicts)
- Green (3): `TestUpIdempotentDirect204KeepsStateAndSettings`; `TestUpStoppedNoncanonicalURLRecreates`; `TestUpSettingsEqualBytesMode/already_0644_stays_unchanged`.
- Red (10), intended reasons: URL disagreement 5 rows -> exit 0, want 5, printing the recorded URL; transient redirect running and cold -> followed `/landing` (`[GET /healthz GET /landing]`, want two `GET /healthz`); persistent redirect -> followed `/landing` instead of retrying; settings cold and stale-label recreate -> mode 600 at the bind source at create, want 0644.
