---
status: done
---
## State
Base: 794c215d0dd49b4ec938b2fa4dcbd36c871801ed
Done: the readiness poll bounded per attempt (2 s) with the 30 s ceiling left as the loop deadline plus the caller's ctx; gate green
Blocked: -
## Work
- read: work/0142-healthz-attempt-budget.writer/job.md — the task
- read: internal/instance/instance.go (waitReady, the readiness const block) — the one file changed
- read: internal/instance/instance_test.go (TestUpHealthzFlakyThenReady, TestUpReadinessTimeout, TestUpUnhealthyRecreates, and the testutil healthz helpers) — to check whether any green case parks a handler
- read: internal/egress/egress.go (NewWithTimeout) — confirms the second argument is `http.Client.Timeout`, i.e. the per-request total, independent of the dial timeout
- read: internal/testutil/testutil.go (Respond, RespondHealthz) — beyond `## Read`: needed to see whether the fake server can park a handler; it cannot, `RespondHealthz` writes the status at once and only `Respond` takes a handler
- read: DESIGN.md §9 readiness paragraph (lines 486-497) — beyond `## Read`: to confirm the pin is "dial 1 s per attempt, 200 ms interval, 30 s ceiling", with no per-request total pinned, so no doc contradicts the new attempt budget
- changed: internal/instance/instance.go — added `healthzAttemptTimeout = 2 * time.Second` and passed it as `NewWithTimeout`'s total instead of `healthzCeiling`; the 1 s dial, the 200 ms interval and the 30 s loop deadline are untouched, and the const/doc comments now say the total bounds one attempt while the ceiling is the loop deadline
- why 2 s: the 30 s ceiling is now only the loop deadline, so the worst-case overshoot past it is one attempt. 2 s is ~7% of the ceiling (a request begun just before the deadline can no longer add ~30 s, which is finding 6), it is comfortably above the 1 s dial timeout so a slow-but-working connect is not cut off by its own total, and it still leaves ~10 attempts' worth of a hanging-port window inside the 30 s poll; the caller's ctx still ends the poll at once because every request carries it
- no parked handler: `RespondHealthz` writes its status immediately and `TestUpHealthzFlakyThenReady` answers 500/500/200 instantly, so no readiness case depends on a single attempt outliving 2 s — no `Stop if` case, nothing left blocked
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean build, empty vet, no gofmt hits, all packages ok (instance 8.77s, cli, config, egress, read, runtime, search, state)
- ran: go test ./internal/instance -count=1 -run 'TestUpReadinessTimeout|TestUpUnhealthyRecreates|TestUpHealthzFlakyThenReady' -v -> PASS, PASS, PASS (2.01s / 2.01s / 0.42s; the two ceiling cases are still ended by their 2 s ctx, the flaky one by its third 200)
- not run: nothing in the job's gate was skipped
