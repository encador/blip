---
status: done
---
## State
Base: d9611739f64610f4e7b93b95f792743880bcc9e5
Done: extended the allowed test file with six cases (13 subcases); gofmt-clean and compiling; every new subcase run against the old implementation and matching its red/green baseline for the intended reason.
Blocked: -
## Work
- read: work/0336-pin-managed-instance.drafter/job.md
- read: work/0336-pin-managed-instance.drafter/log.md
- read: internal/instance/instance_test.go
- read: internal/instance/instance.go
- read: internal/runtime/fake.go
- read: internal/testutil/testutil.go
- read: internal/egress/egress.go
- read: internal/egress/egress_test.go
- read: work/0334-managed-instance-correctness.architect/job.md
- read: go.mod
- changed: internal/instance/instance_test.go - added the M13 canonical-URL, redirect-readiness, and equal-bytes-settings cases plus their request/mode observation helpers.
- ran: `go test ./internal/instance -run '^$' -count=1` -> ok (test file compiles).
- ran: `gofmt -l internal/instance/instance_test.go` -> no output.
- ran: `go vet ./internal/instance` -> no output.
- ran: `go test ./internal/instance -run '^(TestUpIdempotentDirect204KeepsStateAndSettings|TestUpRecordedURLDisagreement|TestUpStoppedNoncanonicalURLRecreates|TestUpTransientRedirectThenDirect204|TestUpPersistentRedirectColdFailsAtCallerDeadline|TestUpSettingsEqualBytesMode)$' -count=1 -v` -> new cases: 3 green subcases PASS; 10 red subcases FAIL for the expected old behaviour. Scratch log: /tmp/0335/new-cases.log.

### Green baselines measured
- `TestUpIdempotentDirect204KeepsStateAndSettings` -> PASS. One `/healthz` request, exact canonical URL line, no mutation calls, state bytes unchanged, settings bytes/mtime unchanged at 0600.
- `TestUpStoppedNoncanonicalURLRecreates` -> PASS. Stopped port-0 record with `https://example.invalid:41000/old?q=1#top`; call order pull, stop, remove, create, start; direct 204; state saved with the new canonical URL.
- `TestUpSettingsEqualBytesMode/already_0644_stays_unchanged` -> PASS. Equal embedded bytes at 0644 remain 0644 with unchanged bytes and mtime, mode 0644 observed at create.

### Red baselines measured (old implementation)
- `TestUpRecordedURLDisagreement/{foreign_host,https_scheme,path_added,query_added,fragment_added}` -> each FAIL: exit 0, want 5, printing the recorded noncanonical URL (`http://example.invalid:<port>`, `https://127.0.0.1:<port>`, `.../searxng`, `.../?q=1`, `.../#top`).
- `TestUpTransientRedirectThenDirect204/running` and `/cold` -> FAIL: healthz server recorded 1 `/healthz` and 1 `/landing`, want exactly 2 and 0 (the old client followed the redirect).
- `TestUpPersistentRedirectColdFailsAtCallerDeadline` -> FAIL: healthz server recorded 1 `/healthz` and 1 `/landing`, want repeated `/healthz` attempts and no `/landing` (old followed the redirect and would exit 0).
- `TestUpSettingsEqualBytesMode/cold` and `/stale_settings_label_recreate` -> FAIL: settings mode at create 600, want 0644 (old left equal bytes at 0600; recreate order and old-at-stop/remove observations passed before this point).

### Controls re-run (still green)
- `go test ./internal/instance -run '^(TestUpStateMismatch|TestUpUnparseableStateURL)$' -count=1 -v` -> PASS (wrong-port and malformed-URL refusals).
- `go test ./internal/instance -run '^(TestUpSettingsCompare|TestUpSettingsModeOnRewrite|TestUpSettingsWriteFails)$' -count=1 -v` -> PASS (differing-byte rewrite and write-failure controls).
- `go test ./internal/instance -run '^TestUpIdempotent$' -count=1 -v` -> PASS (existing running-record control).

### Scratch achievability probe
- ran: `/tmp/0335/blip-new` (a repo copy outside the work tree, not the draft) with only the specified canonical-URL, no-redirect-readiness and equal-bytes-chmod behaviours patched -> all six new cases PASS; `go test ./internal/instance -count=1` -> ok (17.59s). Logs: /tmp/0335/new-behaviour-probe.log and /tmp/0335/new-behaviour-full-package.log. The real tree keeps the old implementation, so its new-case baseline is the red/green result above.
