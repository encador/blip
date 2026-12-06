---
status: done
---
## State
Base: 52a03aad91028748dc1828c049c991055b85ed92
Done: all four pins in `internal/instance/instance_test.go`; fixture lint measured per fixture; scoped tests and the exact gate green; no commit.
Blocked: -
## Work
- read: work/0383-pin-review-compositions.drafter/job.md
- read: work/0383-pin-review-compositions.drafter/log.md
- read: work/0382-review-pull-on-create.reviewer/log.md
- read: internal/instance/instance_test.go
- read: internal/instance/instance.go
- read: internal/runtime/fake.go
- changed: internal/instance/instance_test.go - item 1: `TestUpFailedPullDeletesStateOfGoneContainer` is now a two-row table ("pull error", "caller cancelled after a successful pull"); the cancelled row wires `testPullContextBackend{cancelAfterPull}` to a stale record and pins exit 4 pull_failed, empty stdout, zero create/start attempts, no mutations, stale state deleted.
- changed: internal/instance/instance_test.go - item 2: `testNerdctlOnPath` takes the selected `ref` (the inspect answer labels it), and `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef` is a three-row table: implicit default, explicit dated tag, explicit immutable digest, each through Detect and the real nerdctl argv; default port-retry pin preserved (2 creates, 1 pull).
- changed: internal/instance/instance_test.go - item 3: `TestUpSettingsLabelMismatchRecreates` keeps its replacement assertions and adds one representative healthy repeat on the replacement: same id/URL, both files same identity/bytes/mtime/mode, list+inspect only, no pull (deny-and-record wrapper), only the replacement's one pull in the log.
- changed: internal/instance/instance_test.go - item 4: `testWantNoPull` helper added; `TestUpAdoptRefused` and every `TestUpStateMismatch` row now assert zero pull attempts (the Fake's Pull would succeed); URL rejection left to its existing `testWantReadOnly` pin, not duplicated; refusal no-probe/no-write pins untouched.
- ran: `go test ./internal/instance/ -run 'TestUp(FailedPullDeletesStateOfGoneContainer|SettingsLabelMismatchRecreates|AdoptRefused|StateMismatch|DefaultNerdctlPullsOnceAndCreatesBySelectedRef)$' -count=1` -> ok, all rows PASS (baseline for every case: green).
- ran: fixture lint, temporary `t.Logf` instrumentation through the real pipeline, then reverted (diff vs backup empty; no LINT lines remain):
  - nerdctl implicit default: `[ps -a --filter label=com.blip.searxng=501 -q, pull docker.io/searxng/searxng:latest, create ...docker.io/searxng/searxng:latest, create ...same ref, start ctr-1, inspect --format {{json .}} ctr-1]` -> 1 pull, 2 creates (port retry), label `com.blip.image=:latest`, no --pull/tag/image/images/stop/rm.
  - nerdctl explicit dated tag: same shape with `docker.io/searxng/searxng:2026.11.23-a7163d091` as pull arg, both create args' last argument and the `com.blip.image` label; state version measured that ref.
  - nerdctl explicit immutable digest: same shape with `docker.io/searxng/searxng@sha256:0b104e...b856229a`; no digest resolution.
  - stale + cancelled: `pulled=[:latest] attempts=[] ctxErr=context canceled mutations=[] stateExists=false stdout=""` -> exit 4 pull_failed, state deleted, zero create/start.
  - stale + pull error (existing row, re-measured): `pulled=[] mutations=[] stateExists=false stdout=""`.
  - replace/reuse: replacement container `fake-1`; repeat `repeatCalls=[list inspect:fake-1] pulled=[:latest] denied=[]` -> same id/URL, files untouched, no pull.
  - adopt refusal / state-mismatch rows: pull attempts measured 0 in the Fake call log.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean build, no vet output, no gofmt hits, every package ok (instance 46.653s).
- scratch: /tmp/0383-pin-review-compositions.drafter/instance_test.go.bak (pre-instrumentation copy, restored and verified identical to the committed draft).
