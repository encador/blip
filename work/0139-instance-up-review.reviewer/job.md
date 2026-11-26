---
agent: reviewer
files: []
---

## Why

Task 3 of architect job 0123 (runner 0136): `internal/instance`
`up` plus `state.Save` and the Fake's `Publish` hook. The patch adds
the frozen suite (0137) and its implementation (0138) in one range.

Contract facts the corner-hunting needs:

- The Fake's daemon-pick port is `32768+n` by create order, `Publish`
  is one-shot; `FailNext` is consumed by whichever op runs next.
- The idiom for the error object is cli's `failAs`: single-line JSON
  `{"error":{"code","message"}}` on stderr, exit code returned by
  the function.
- `state.Load` requires only a non-empty `url`; `Up` owns the
  `container_id`/`backend` completeness check.
- The settings bytes embedded are DESIGN §10's YAML block verbatim
  (comments included), 426 bytes; the sha256 label is over those
  bytes.
- `egress.NewWithTimeout(dial, total, hosts...)` +
  `egress.NewRequest` (blip UA) is the only HTTP path the poll may
  take; the rule is `{127.0.0.1}`.
- Lock: blocking `gofrs/flock`, `$XDG_RUNTIME_DIR/blip/instance.lock`
  then `$TMPDIR/blip-$UID/` then `/tmp/blip-$UID/`, held for the
  whole flow.

## Do

Read the patch at `/tmp/0139/diff.patch` (range `7da86fa0e19d6bc2533c49d3db7a395823eac788..2d82f4883ac2cf4584f6a1ea90327d05c454ddd5`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Hunt in particular: decision-table orderings that a real input could
reach without a pin (adopt vs mismatch precedence, label compare
before the healthy short-circuit, stop-before-settings-write,
readiness-failure cleanup on every failure path); the error-code
registry staying closed (no invented code, no code on the wrong exit
code); the secret never reaching a file; the poll honouring its ctx
before its ceiling; `Save`'s rename being same-dir; `Publish` being
truly one-shot.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0139/diff.patch` - the patch under review
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/settings.yml` - changed by the patch
- `internal/instance/instance_test.go` - changed by the patch
- `internal/state/state.go` - changed by the patch
- `internal/state/state_test.go` - changed by the patch
- `internal/runtime/fake.go` - changed by the patch
- `go.mod` - changed by the patch
- `go.sum` - changed by the patch
- internal/instance/instance_test.go,internal/state/state_test.go - the contract


## Done when
