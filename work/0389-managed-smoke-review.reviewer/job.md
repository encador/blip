---
agent: reviewer
files: []
---

## Why

Linux stdlib-only setup/cleanup helper for a trusted scenario, not an egress sandbox. Preserve prototype isolation, 240s default/1–900s interface, rootless preflight, redacted trace (`op`, optional ref, existing create-pull-flag), scoped operations, read-only and deny-pull phase rules. No change to Blip/Go dependencies. Before any create attempt only scratch cleanup is allowed; preflight namespace collision must never delete it; a reported create failure after preflight needs the partial-namespace check. After ownership, first SIGINT/SIGTERM selects 130/143 once teardown succeeds, but must never skip bounded teardown; failures must report failed steps and retained scratch. A scenario and its non-detached children must stop before cleanup, including timeout/leader exit. Review source and controlled executable fixture, especially signals and ownership. POSIX wrapper runs the four literal stages in order, stops on failure including vet/formatter diagnostics with exit 0, prints diagnostics, never rewrites.

Independent exact project gate and seven PATH wrapper rows green. On uid 501/rootless nerdctl 2.4.2 live acceptance cold default pull/create, read-only reuse, denied different-tag pull, down, recreate and seven enabled engines passed. Only the default ref reached Docker Hub; no public engine queries. Scoped namespace, bridge, scratch and both listeners gone. Frozen suite produced all authorized fault cases without daemon/network, including marker-synchronised cleanup signals; note any material gap and limit rather than treating live success as proof of all fault paths.

## Do

Review `09b6a34ec74014721cb7d2dacd109ab5423e621d..e8b5a8233eb241ebe98c454cdb00be151cc03f91` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0389-jjzk9rs0/diff.patch` - patch
- `AGENTS.md` - source at review head
- `scripts/check` - source at review head
- `cmd/managed-smoke/main_linux.go` - source at review head
- `cmd/managed-smoke/main_linux_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
