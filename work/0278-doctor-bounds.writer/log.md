---
status: done
---
## State
Base: 9d50602674f27582a102d20e3be70f4724bffbeb
Done: The six frozen red doctor cases are green (`TestConfigBodyOverCapIsUnusable`, `TestPreflightBodyOverCapIsUnreachable`, `TestProbeBodyOverCapIsNotOK`, `TestConfigEngineNameCappedAtFiveHundredRunes`, `TestProbeUnresponsiveReasonCappedAtFiveHundredRunes`, `TestProbeTransportErrorBoundedAtFiveHundredRunes`), the seventh pinned case `TestConfigAtCapStillDecodes` stays green, the full gate passes, the tree carries only `internal/search/instance.go` plus this log.
Blocked: -
## Work
- read: work/0278-doctor-bounds.writer/job.md - the task.
- read: work/0278-doctor-bounds.writer/log.md - the stamped base.
- read: work/0221-m9-bounded-truths.architect/job.md - task 7's contract, its cases and acceptance.
- read: DESIGN.md - §8 (revised 2026-11-28): the 8 MiB body cap per step, the 500-rune name/error echo, order and budgets unchanged, no cross-engine deadline.
- read: internal/search/search_test.go - the frozen doctor and probe pins (lines ~1060-1510), including the exact error strings the older cases still hold me to (`http 500`, `context deadline exceeded`, the short reason verbatim).
- read: internal/search/instance.go - the file to change.
- read: internal/search/search.go - `maxBodyBytes`, the `io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))` pattern and its `too_large` mapping to copy.
- read: internal/search/sanitise.go - `capRunes` and its `maxTextRunes` (500); reused the helper, not the result-text constant.
- read: internal/cli/doctor.go - the consumer: any `/config` error becomes `config.unreadable`, the preflight error becomes `search.unavailable` unless it is `KindFormatRefused`, the probe `Error` is echoed per engine into the payload.
- changed: internal/search/instance.go - bounded body read for Config, Preflight and Probe through a new `readBounded` helper carrying search.Do's cap+1 pattern, each site mapping over-cap to its existing finding; `/config` engine names and every `ProbeResult.Error` capped at 500 runes via `capRunes` with a new `maxEchoRunes = 500`; doc comments updated. Healthz untouched; order, precedence and budgets untouched (status before body, as before).
- ran: `go test ./internal/search/ -count=1` -> 6 failures, exactly the intended frozen cases (the over-cap bodies decoded as valid today; names/reasons/transport error echoed 8388319/8388228/8388733 runes).
- ran: `go test ./internal/search/ -run 'TestConfigBodyOverCapIsUnusable|TestPreflightBodyOverCapIsUnreachable|TestProbeBodyOverCapIsNotOK|TestConfigEngineNameCappedAtFiveHundredRunes|TestProbeUnresponsiveReasonCappedAtFiveHundredRunes|TestProbeTransportErrorBoundedAtFiveHundredRunes|TestConfigAtCapStillDecodes' -count=1 -v` -> all 7 PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build, vet and gofmt clean (no output), every package ok: cli, config, egress, search, read, runtime, state, instance; no test files for blip, build, testutil.
- ran: `grep -rn "io.ReadAll" internal/search/` -> only `instance.go:317` (`readBounded`, LimitReader) and `search.go:181` (the existing bounded read); no bare `io.ReadAll` on an instance body remains.

Cap-error wording chosen (the pins check only "8 MiB" and the finding, so these are mine):
- Config over cap: `search: /config body over the 8 MiB cap` - an error, folded into `config.unreadable` by the CLI.
- Probe over cap: `search: /search response body over the 8 MiB cap` - not ok, contains "8 MiB".
- Preflight over cap: `&Error{Kind: KindUnreachable}` - the existing finding, message `unreachable`; no new wording.

Decisions the job left open:
- The "8 MiB" text is rendered from `maxBodyBytes>>20` rather than hardcoded, so the message cannot drift from the constant while still containing the pinned "8 MiB".
- The probe error cap lives in the existing named-return `defer` in `Probe`, so every path out (bad base URL, transport error, `http <status>`, read error, unusable JSON, unresponsive reason) is covered by one line; per-site capping would leave a future return path uncapped.
- A separate `maxEchoRunes = 500` in instance.go rather than reusing `maxTextRunes`: same value, different contract (echo bound, not result text), and the reviewer can see the two bounds are independent. `capRunes` itself is reused as the job allows.
- `readBounded` exists so the cap+1 pattern is written once; the three call sites still do their own mapping, which is where the contract differs.
- Consequence recorded, not hidden: the `/config` name cap happens at decode, so doctor validates and probes with the capped name. That follows from the contract ("the engine name decoded from /config caps"), and the doctor Fake suite stays green.
