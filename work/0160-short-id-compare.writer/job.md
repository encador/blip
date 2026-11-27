---
agent: writer
files:
  - internal/instance/instance.go
  - internal/runtime/fake.go
---

## Why

The closing smoke measured it live: `nerdctl ps -a --filter label=… -q`
lists **short ids** (12 hex chars) while the state record carries the
full 64-char id, and `decide`'s labelled loop in
`internal/instance/instance.go` compares exactly — so a perfectly
healthy recorded container exits 5 `state_mismatch`. Two ids name the
same container when either is a prefix of the other (docker CLI
short-id semantics); the comparison must be prefix-equal, and a
genuinely different container — short or long — still mismatches.

## Do

Fix the labelled-id comparison in `internal/instance/instance.go`
(`decide`'s `for _, id := range labelled` loop, the `id !=
inst.ContainerID` test): two ids are the same container when they are
equal or when either is a prefix of the other. A genuinely different
id still yields the 5 `state_mismatch` it does today. Use whatever
shape fits the file (a small `sameContainer`-style helper with a
comment naming the wire fact is fine); do not change any message
wording beyond what the ids in it already are, do not change any other
comparison (labels, port, digests), and do not change `down`.

`internal/runtime/fake.go` is in your scope only if the drafter's
fixture mode needs a correction to make a frozen case constructible —
the drafter already added it (`ShortIDs`, prefix-resolving `Inspect`);
prefer not touching it at all.

The frozen cases (commit 6eb9fd6, all in
`internal/instance/instance_test.go`) are your contract:

- `TestUpIdempotentShortListedID` — currently red: the list answers the
  12-char prefix of the recorded full id → must exit 0, URL line, zero
  mutations.
- `TestUpIdempotentShortRecordedID` — currently red: the state records
  the short form, the list answers the full id → must exit 0, URL
  line, zero mutations.
- `TestUpStateMismatch`'s short-id row — currently green: a short id
  with no prefix relation to the recorded one → stays 5
  `state_mismatch`.
- Every other pin in the tree stays green, untouched.

Run the gate as you loop:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Everything stays fake-tested; do not touch the live blip-searxng-501
container or the state file the failed smoke left on this machine.

## Read

- `internal/instance/instance.go` — `decide`, the labelled loop
- `internal/instance/instance_test.go` — the three frozen cases
- `internal/runtime/fake.go` — the fixture mode, read-only unless a
  frozen case demands a correction
- `work/0123-m6-instance.architect/job.md` — task 5 (the contract)

## Done when

- the two red cases are green and the mismatch row stays green
- the whole gate is green, tree clean
- your log records what you changed and the gate's result

## Stop if

- a frozen case cannot be made green without changing another pin or
  contradicting the contract
