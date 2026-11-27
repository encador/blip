---
status: done
---
## State
Range: 945d5e380c6a2e0597e89003d77700017e55a4c4..b851ff5e5654565dd0fc1de661108eeb0a2e3d86
Blocked: -
## Work
- read: work/0132-m6-nerdctl-review.reviewer/job.md
- read: /tmp/0132/diff.patch (nerdctl.go new-file hunk, runtime.go stub removal; line numbers below are from the new file, ±1)
- read: work/0132-m6-nerdctl-review.reviewer/log.md (opened template)
- read: internal/runtime/nerdctl_test.go (frozen contract, cases 1-7)
- read: internal/runtime/runtime.go (Backend, Container, Spec, NotFound/ErrNoRuntime docs, Detect/scan)
- not opened, referenced by the patch: enginePort, labelImage, searxngPort, newEngineClient (docker.go); the acceptance gate was not run.
## Findings
- internal/runtime/nerdctl.go:167,173,179 - Start/Stop/Remove pass nerdctl's error through unmapped; only Inspect (nerdctl.go:82) maps a no-such-object exit 1 to NotFound. runtime.go's NotFound doc says nerdctl's no-such-object stderr wraps it and Remove's doc leaves "already gone" to the caller, so a `down` that classifies via errors.Is(err, NotFound) cannot recognise a missing container from Remove/Stop. Measured no-such-object shape is only for inspect (job Why), so the stderr of rm/stop is unverified.
- internal/runtime/nerdctl.go:297 - allocationShaped's "bind:" marker (also contradicting its doc at 287-289 "rather than a missing image or a name clash") matches any stderr containing "bind:", not only port allocation; a non-port failure of create (e.g. the `-v ...:ro` file bind) gets the one port retry, so create runs twice before the error surfaces.
## Uncovered
- Remove on a missing id: fake rm exits 1 with stderr `Error: no such container: cid`; action Remove; expected errors.Is(err, runtime.NotFound) per the NotFound contract. Current code: false (see finding 1). No frozen case covers Start/Stop/Remove NotFound.
- Create, first failure not allocation-shaped: fake create exits 1 with stderr `Error: name "blip-searxng-1000" is already in use`; action Create; expected exactly one create invocation and an error carrying that stderr. Case 3 covers only allocation-shaped first failures.
- Create with pinned HostPort 9001 and an allocation-shaped first failure: expected both invocations carry `-p 127.0.0.1:9001:8080` (the retry repeats the pin, per the doc at nerdctl.go:151-152) and the outcome is the second attempt's result. No frozen case pins HostPort nonzero.
- Inspect of a stopped container: JSON with `"State":{"Running":false}` and `"NetworkSettings":{"Ports":{}}`; action Inspect; expected Running false, HostPort 0, nil error. The frozen inspect case only covers a running container with a published port.
- Pull with progress nil: fake pull exits 1 with stderr `Error response from daemon: manifest unknown`; action Pull(ctx, ref, nil); expected no panic and an error carrying the stderr text. Case 1 always passes a writer.
