---
status: done
---
## State
Base: 4069b8a63c4b66f59689243f5a0962301ff76863
Done: Start/Stop/Remove in internal/runtime/fake.go now resolve an abbreviated id like Inspect (exact key first, else unique either-direction prefix via `resolvePrefix`); ambiguous/non-matching stay NotFound; mutation hits the resolved stored key; the call log still records the caller's id. The pin TestDownSweepsLabelledShortListedID is green and the full gate is green.
Blocked: -
## Work
- read: internal/runtime/fake.go — Inspect/resolvePrefix, ListByLabel, Start/Stop/Remove and the doc comments to update
- read: internal/runtime/nerdctl.go — confirms start/stop/rm pass the id the caller gave to the CLI, so the Fake must model abbreviation resolution rather than rewriting the id
- read: internal/runtime/fake.go (whole file) — needed the Seed/Create/pending/env bookkeeping so Remove deletes the resolved key from every map, not just containers
- read: internal/instance/instance_test.go — TestDownSweepsLabelledShortListedID (pinned call log `stop:<12-char>` then `remove:<12-char>`, stop seconds 5 on the short id, both stderr lines naming the short id, full id gone after down) plus testCallLog/testStopSeconds/testNoLabelled helpers, and the neighbouring down/up pins
- read: internal/instance/{instance.go,down.go} (grep, body context) — beyond `## Read`: the job's claim that `down` hands the listed 12-char id straight to Stop/Remove is what the pin rests on; the grep confirmed downFlow.stopAndRemoveBestEffort passes `id` unchanged and tolerates NotFound, so a Fake that answers NotFound silently drops the container
- changed: internal/runtime/fake.go — added `lookup` (exact key, else `resolvePrefix`) and routed Inspect, Start, Stop and Remove through it; Start publishes the pending port and Stop rewrites the container under the resolved stored id; Remove deletes the resolved id from containers, env, pending and order, so the 12-char listed id really stops and removes the stored 64-char container while the recorded Call.ID stays the caller's short id
- changed: internal/runtime/fake.go — doc comments: Inspect now names `lookup`; resolvePrefix describes itself as lookup's fallback; Start/Stop/Remove state the abbreviated-id rule as nerdctl CLI behaviour and that the call log keeps the caller's id. Fake's header comments the call log and documents no exact-key lookup, so it was left alone.
- ran: `go test ./internal/instance/ -run 'TestDownSweepsLabelledShortListedID|TestDown|TestUp' -count=1 -v` -> PASS; TestDownSweepsLabelledShortListedID PASS, all TestUp*/TestDown* pins PASS, ok github.com/encador/blip/internal/instance 14.081s
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build/vet clean, gofmt printed nothing, all packages ok (cli, config, egress, instance 14.101s, read, runtime, search, state)
