---
agent: reviewer
files: []
---

## Why

Architect job 0123 task 2: this patch implements the nerdctl CLI backend (`internal/runtime/nerdctl.go` new; `runtime.go` loses the stub). The frozen contract is `internal/runtime/nerdctl_test.go` (7 cases / 26 subtests, commit 945d5e3). Measured facts the argv rests on (real nerdctl 2.4.2, read-only): docker-shape `inspect --format {{json .}}` with a sha `.Image` (the ref lives in the `com.blip.image` label), `ps -a --filter label=<k=v> -q`, `stop -t <n>`, docker-CLI `create -p/-e/-l/-v`; the port is allocated in Go (no `--rm`, no restart flag, file bind `:ro`).

## Do

Read the patch at `/tmp/0132/diff.patch` (range `945d5e380c6a2e0597e89003d77700017e55a4c4..b851ff5e5654565dd0fc1de661108eeb0a2e3d86`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0132/diff.patch` - the patch under review
- `internal/runtime/nerdctl.go` - changed by the patch
- `internal/runtime/runtime.go` - changed by the patch
- internal/runtime/nerdctl_test.go - the contract


## Done when

- every in-scope constructible corner is either pinned or named in a finding with evidence; uncovered cases composed of already-pinned rules may be named as one representative pin
- no finding proposes editing a frozen test or a file outside the patch's scope

## Stop if

- the patch contradicts a frozen pin — name the pin and the evidence
