# 0036 — job 0032 fix-forward: review 0035 finding

agent: worker
files:
  - internal/cli/cli.go

## Why

Fix-forward for worker job 0034 (named in
`work/0034-json-always-retry.worker/`): review 0035 found one literal
contract miss — `failAs` keeps a `blip: <message>` text fallback on
the `json.Marshal` error branch. The branch is unreachable (marshalling
a struct of two strings cannot fail), so this is a code-level contract
cleanup with **no behaviour change**: no test can reach it, and none
is written for it. The acceptance is the command below, per the
protocol for a task that changes no behaviour.

## Do

Remove the text fallback from the error path in `failAs`
(`internal/cli/cli.go`): on a `json.Marshal` failure, write a
hand-built single-line JSON object instead — for example
`{"error":{"code":<code>,"message":"blip internal: error rendering
failed"}}` — so the error path never emits non-JSON under any
circumstance. Do not change the reachable behaviour by a byte: the
frozen suite must stay exactly as green as it is.

Acceptance (run it and record the output in your log):

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
    grep -n '"blip:' internal/cli/cli.go

The grep must return nothing: the only `blip: ` prefixes left in the
CLI are the warning lines in `search.go` (warnings are text by
contract), and none in `cli.go`'s error path.

## Do not

- Do not touch any test, `internal/cli/search.go` (its `blip: ` lines
  are warnings, which stay), or any reachable behaviour; do not add
  dependencies.

## Read

- `internal/cli/cli.go` — `failAs` and the `errorPayload` struct
- `DESIGN.md` §3 — "errors always as a single-line object… the mode
  does not exist"

## Write

- `internal/cli/cli.go`
- your log at `work/0036-fix-review-0035.worker/log.md`

## Done when

- the acceptance commands pass as stated and the grep is empty
- the frozen suite is exactly as green as before your change

## Stop if

- the change would alter any reachable output byte → stop and report
  which, rather than proceeding
