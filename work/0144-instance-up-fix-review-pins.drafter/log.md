---
status: done
---
## State
Base: c5c6562bde9209c6ce9b57de99ea73a7525e3699
Done: the three pins exist in `internal/instance/instance_test.go`'s idioms
  (appended after the job-0140 pins, nothing before them altered):
  `TestUpPostStartInspectFailureCleansUp` (pin 1), `TestUpUnparseableStateURL`
  (pin 2, table of 2 sub-cases), `TestUpCleanupFailureNamesLeftover` (pin 3).
  Follow-up: pin 3 was sharpened so the naming plain-text line must appear
  after the JSON error object; pin 3 is now red for that reason. Red/green
  measured per pin below. Gate: `go build ./...` and `go vet ./...` clean,
  `gofmt -l .` empty, `go test ./... -count=1` red only in `internal/instance`
  and only on the two intended pins (pin 1, the fix pending in the writer job,
  and pin 3, the sharpened silence pin); every other package and every
  pre-existing instance case green.
Blocked: -
## Work
- read: work/0144-instance-up-fix-review-pins.drafter/job.md
- read: work/0144-instance-up-fix-review-pins.drafter/log.md
- read: work/0143-instance-up-fix-review.reviewer/log.md
- read: internal/instance/instance.go (coldStart, cleanup, removeQuietly, decide, waitReady)
- read: internal/instance/instance_test.go (all 1437 pre-existing lines: helpers, cases 1-17, job-0140 pins, ctx-guard backend)
- read: internal/runtime/fake.go (Seed/Publish/Fail/record; Create leaves stopped, Start publishes, Remove ignores Running, nameConflict)
- read: internal/runtime/runtime.go (Backend surface, Container/Spec shapes)
- read: internal/state/state.go (Instance shape, Load/Save, DefaultPath)
- read: internal/testutil/testutil.go (Start, Respond, RespondHealthz, Requests)
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md (drafter log/status conventions)
- changed: internal/instance/instance_test.go - appended three pin sections at
  end of file (pin 1 derives the started id from the Fake's single `start` call
  and asserts `stop:<id>` before `remove:<id>`; pin 2 is a 2-row table on
  running/hostPort with state url "not-a-url"; pin 3 decodes every stderr line
  into a JSON object and asserts exactly one object plus a plain-text line
  naming the labelled leftover).
- ran: `go test ./internal/instance/ -count=1` (before any change) -> ok 8.766s (baseline green)
- ran: `gofmt -l internal/instance/instance_test.go` -> empty
- ran: `go test ./internal/instance/ -count=1 -run
  'TestUpPostStartInspectFailureCleansUp|TestUpUnparseableStateURL|TestUpCleanupFailureNamesLeftover' -v`
  -> pin 1 FAIL, pin 2 (2/2 subtests) PASS, pin 3 PASS
- ran: scratch measure (temporary t.Logf, reverted from
  /tmp/0144-instance-up-fix-review-pins.drafter/instance_test.go.bak) for pins
  2 and 3 -> measured facts below
- ran: `go build ./... && go vet ./...` -> clean; `gofmt -l .` -> empty
- ran: `go test ./... -count=1` -> cli/config/egress/read/runtime/search/state
  ok; internal/instance FAIL on pin 1 only (10.768s)
- follow-up: sharpened pin 3 (job 0144 follow-up): the naming plain-text line
  must now appear after the JSON error object, so the earlier "starting
  container" notice no longer satisfies it; comment updated to say the case is
  red against a silent cleanup. Removed the separate `plain` slice in favour
  of remembering the object's line index and scanning only lines after it;
  single-object decode, leftover assertion and `testOnlyLabelled` unchanged.
- ran: `gofmt -l internal/instance/instance_test.go` -> empty
- ran: `go test ./internal/instance/ -count=1 -run
  'TestUpCleanupFailureNamesLeftover' -v` -> FAIL at instance_test.go:1585:
  `no plain-text stderr line after the error object names the leftover
  container fake-1`; measured stderr ends with the `start_failed` object and
  has no line after it
- ran: `go build ./... && go vet ./...` -> clean; `gofmt -l .` -> empty
- ran: `go test ./... -count=1` -> cli/config/egress/read/runtime/search/state
  ok; internal/instance FAIL on pin 1 (pre-existing expected red) and pin 3
  (now red for the sharpened reason) only (10.751s)
## Follow-up (pin 3 sharpened)

- **Pin 3 — now red, for the sharpened reason.** The case list requires the
  naming plain-text line to appear *after* the JSON error object, i.e. a line
  emitted by the failed cleanup itself, not the earlier `blip: starting
  container fake-1` notice. Measured stderr of the same cold start (healthz
  500, both `fake.Fail("stop")` and `fake.Fail("remove")` armed):
    "Pulling docker.io/searxng/searxng:2026.11.23-a7163d091\n
     blip: creating container blip-searxng-501\n
     blip: starting container fake-1\n
     {\"error\":{\"code\":\"start_failed\",\"message\":\"container fake-1 never
     answered http://127.0.0.1:43947/healthz\"}}\n"
  Exactly one JSON object (`start_failed`), every other line plain text, and
  `testOnlyLabelled` still confirms `fake-1` is the leftover — but there is no
  line after the object, so the pin fails at instance_test.go:1585 with
  `no plain-text stderr line after the error object names the leftover
  container fake-1`. This is the intended red: `cleanup` stays silent when
  both stop and remove fail.

## Measured red/green per pin (original run)

- **Pin 1 — red, for the intended reason.** Cold start, `fake.Fail("inspect")`,
  healthz 200, port published. Exit 4 `runtime_error` (green part, via
  `testWantFailure`). Call log:
  `[list pull:docker.io/searxng/searxng:2026.11.23-a7163d091
  create:blip-searxng-501 start:fake-1 inspect:fake-1 remove:fake-1]`.
  No `stop:fake-1` at all: `coldStart`'s Inspect-failure path calls
  `removeQuietly`, which removes the container it just started with no stop
  first — the defect review 0143 reported. Failure line:
  `instance_test.go:1474: call log [...], want a stop and a remove of the
  started container fake-1`. The Fake's `Remove` deletes a running container
  (no 409 model), so `testNoLabelled` passes today; the stop-before-remove
  order assertion is the pin that fires.
- **Pin 2 — green (coverage pin), both sub-cases.** Measured:
  - running, HostPort 41000, state url `"not-a-url"` -> exit 5, stdout empty,
    stderr `{"error":{"code":"state_mismatch","message":"state url
    \"not-a-url\" does not match the published port 41000 of container
    seeded-1"}}`, calls `[list inspect:seeded-1]` — no mutation.
  - stopped, HostPort 0, same state url -> exit 0, stdout
    `http://127.0.0.1:43503`, stderr `blip: recreating container seeded-1: the
    container is not running` + stop/remove/pull/create/start lines, calls
    `[list inspect:seeded-1 stop:seeded-1 remove:seeded-1 pull:<default image>
    create:blip-searxng-501 start:fake-1 inspect:fake-1]` — recreate, not 5.
  So the `Running` gate's `!ok` branch on both sides is already implemented as
  the case lines say.
- **Pin 3 — superseded by the follow-up measurement above.** In the original
  run the case was green because the `blip: starting container fake-1` notice
  (before the error object) named the leftover; per the sharpened case line
  that pre-object notice does not count. Measured exit 4; exactly one JSON
  object; `testOnlyLabelled` confirms fake-1 is the one still labelled because
  both stop and remove failed.
