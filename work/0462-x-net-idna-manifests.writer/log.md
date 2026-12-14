---
status: blocked
---
## State
Base: d9c0e251686f9ee56a6b2ebd315971419acf29ba
Done: Manifests updated to golang.org/x/net v0.64.0 with obsolete v0.63.0 x/net checksums removed; `task check` passed; module and graph deltas recorded. Not complete: selected modules also change golang.org/x/crypto v0.59.0 -> v0.60.0, violating the sole-selection-change acceptance condition.
Blocked: golang.org/x/net v0.64.0's go.mod requires golang.org/x/crypto v0.60.0 (base selected v0.59.0 via v0.63.0), so MVS raises x/crypto to v0.60.0. This is an unrelated dependency selection change; keeping x/crypto at v0.59.0 would require a replace/downgrade outside a normal module update. Go floor/toolchain stays 1.27.3, no Go version bump. Left the in-scope manifest update intact.
## Work
- read: work/0462-x-net-idna-manifests.writer/job.md; go.mod; go.sum; AGENTS.md; Taskfile.yml; work/0462-x-net-idna-manifests.writer/log.md; /tmp/0461/modules.before; /tmp/0461/graph.before; /tmp/0461/go.before; /home/pi.guest/go/pkg/mod/cache/download/golang.org/x/net/@v/v0.64.0.mod (beyond Read: verify Go floor and new requirements before updating); /home/pi.guest/go/pkg/mod/cache/download/golang.org/x/net/@v/v0.63.0.mod (beyond Read: compare requirements)
- changed: go.mod - golang.org/x/net v0.63.0 -> v0.64.0, only line changed
- changed: go.sum - x/net v0.63.0 h1 and /go.mod sums replaced by v0.64.0 sums via go mod tidy, no other entries changed
- ran: `go version` -> go1.27.3-X:nodwarf5 linux/arm64 (matches /tmp/0461/go.before)
- ran: `go mod download -json golang.org/x/net@v0.64.0` -> fetched/verified v0.64.0; cached go.mod requires go 1.26.0 and golang.org/x/crypto v0.60.0
- ran: baseline `go list -mod=readonly -m all` and `go mod graph` -> identical to /tmp/0461 snapshots (diffs empty)
- ran: `go get golang.org/x/net@v0.64.0` -> upgraded golang.org/x/net v0.63.0 => v0.64.0
- ran: `go mod tidy` -> removed obsolete x/net v0.63.0 checksums, added v0.64.0 checksums, no other manifest changes
- ran: `go list -mod=readonly -m all` after -> only deltas: golang.org/x/net v0.63.0 -> v0.64.0 and golang.org/x/crypto v0.59.0 -> v0.60.0
- ran: `go mod graph` after -> main edge x/net@v0.64.0; x/net node v0.63.0 edges replaced by v0.64.0 edges; `golang.org/x/net@v0.64.0 golang.org/x/crypto@v0.60.0` (was v0.59.0); all other edges unchanged
- ran: `task check` -> exit 0 (build ./..., vet/gofmt quiet stage clean, uncached tests: internal/cli, internal/egress, internal/read, internal/search ok)
