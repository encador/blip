# 0012 — per-label IDNA normalisation (fix-forward for 0010)

agent: worker
files:
  - internal/egress/

## Why

Fix-forward for review 0011 in architect job 0001: the host normalisation in
`internal/egress/egress.go` falls back to plain lowercasing for the whole
host when `idna` rejects any label, which breaks the unicode↔punycode
equivalence for hosts that mix an IDNA-invalid label with IDNA labels. The
frozen case `TestMixedIDNAEquivalence` in `internal/egress/egress_test.go`
pins the correct behaviour and currently fails:
`Rule{Hosts: ["a_b.bücher.example"]}` must allow
`a_b.xn--bcher-kva.example`.

## Do

Normalise per label, not per host: split the host on `.`, run
`idna.Lookup.ToASCII` on each label, and for a label `idna` rejects fall
back to ASCII-lowercasing that label alone. The frozen cases to keep green
show the full expected behaviour: pure-unicode↔punycode equivalence both
directions, case-insensitivity, trailing-dot tolerance, empty-host
refusal, IPv6 literal exact match, and the mixed case above. Failing
closed stays the rule: anything that still does not match is a refusal.

Run `go build ./...` and `go test ./...`; the failing case must turn green
and no other case may regress.

## Do not

- Do not touch any other file or any test, and do not change the dialer,
  transport or `NewRequest`.

## Read

- `internal/egress/egress_test.go` — the failing frozen case and its
  neighbours
- `internal/egress/egress.go` — the current normalisation

## Write

- `internal/egress/egress.go` (the normalisation only), and your own log

## Done when

- `go build ./...` clean and `go test ./...` green — the whole suite
- your log records the commands and results

## Stop if

- the case cannot pass without changing a test
- the same failure survives two fixes
