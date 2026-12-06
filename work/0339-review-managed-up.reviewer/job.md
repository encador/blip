---
agent: reviewer
files: []
---

## Why

A running record must exactly match `http://127.0.0.1:<published-port>` with port 1–65535; URL disagreement is exit 5 state_mismatch with empty stdout, no probe, pull, mutation, settings change or state rewrite; backend and label checks stay, stopped/portless recreates, gone follows absence rules. Readiness is GET /healthz with direct 2xx only on this same canonical endpoint; 3xx (even same-origin) retries without following. Keep 1 s dial, 2 s attempt, 200 ms poll, 30 s ceiling, caller cancellation and cleanup. New state/stdout are success-only after direct readiness. Settings bind source must be exactly 0644 before create; equal bytes retain inode, content and mtime, already-0644 unchanged; healthy running is untouched, recreate pulls then stops/removes before provisioning, differing bytes retain old rewrite behavior, provisioning error is settings_write exit 5 without create. No doctor, backend wire or schema change.

Independent full old-source freeze: 10 intended failures (five wrong URLs printed, three followed landing, two create at 0600), three new greens and all controls green. Candidate full gate passes without formatter/vet output. Inspect any test fixture race or unreachable/missing public coverage; specifically consider full Linux mode versus ordinary permission bits and malformed runtime port. Required seven-scenario isolated CLI smoke remains pending; don't claim it passed. Review source and tests only; any job record content in the patch is out of review scope.

## Do

Review `d9611739f64610f4e7b93b95f792743880bcc9e5..817f3a05e47a8bd3e84a3868254a2c21383dca38` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0339-hwnkgt3u/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
