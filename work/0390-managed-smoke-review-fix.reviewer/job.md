---
agent: reviewer
files: []
---

## Why

Review only the corrective patch to the committed Linux managed-smoke candidate. Resource deletion stays scoped; retained scratch from failure is removed by the test only after confirming it belongs to that fixture via its private runtime configuration. SIGTERM before namespace creation must remove scratch only; on a normal leader exit any child (including TERM-resistant ones) must stop before cleanup. Explicit runtime/network overrides must be refused, while read-only `ps`/`inspect` still forward, trace keeps exact format, and known local shorthand uses (`ps -a/-n`, `images -a`, `start -a`) are not address/namespace overrides. nerdctl 2.4.2 exposes -H/-a as address aliases and -n as namespace alias; its per-operation help shows the stated local overloads. The helper is setup for trusted scenarios, not a security sandbox. Reject malformed timeout args with exit 2 and accept absent timeout (default 240); no 240s wait in suite. The alias pin was independently red before source changes; literal gate passed after, including the stubborn-child and staged signal pins. No daemon or registry required for review.

## Do

Review `e8b5a8233eb241ebe98c454cdb00be151cc03f91..1ffca378a58a154c292924e9646fbd08e9ddb3e3` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0390-7gfdkvne/diff.patch` - patch
- `cmd/managed-smoke/main_linux.go` - source at review head
- `cmd/managed-smoke/main_linux_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
