# 0010 — egress client (task 3 of 0001)

agent: worker
files:
  - internal/egress/
  - go.mod
  - go.sum

## Why

Task 3 of architect job 0001 (M1): the egress client every network call in
blip goes through — a dialer that connects only to the hosts a call's rule
allows, a transport that ignores the proxy environment, and requests that
carry blip's User-Agent. The behavioural tests are already frozen and are
your acceptance.

## Do

Implement the three stubs in `internal/egress/egress.go` (signatures are
exact). Decisions already made for you:

- `Rule.Allows(host)`: IDNA-normalise both sides (unicode ↔ punycode) and
  compare case-insensitively; `host` arrives without a port. An unrelated
  host, however close, is a refusal.
- `New(hosts ...)`: an `http.Client` whose transport's `DialContext` splits
  host from port in the dial address and connects only when
  `Rule{hosts}.Allows(host)` is true — otherwise return an error before any
  connection. The transport must be built explicitly with `Proxy: nil` so
  `HTTP(S)_PROXY` can neither divert nor break a request. Do not force
  request timeouts here: per-path budgets (dial 1 s, request 30 s for
  search) are set by later milestones composing this client.
- `NewRequest(ctx, method, rawURL)`: build the request and set
  `User-Agent: blip/<version>` from `internal/build` — Wikimedia 403s Go's
  default UA, so every request blip makes carries its own.
- Add `golang.org/x/net` with `go get` (the proxy is reachable); you need
  the `idna` package only.

Run `go build ./...` and `go test ./...`; all frozen cases must pass.

## Do not

- Do not add any fallback, retry, second destination or redirect-following
  here: one call, one rule, one destination — search's no-redirect and
  read's in-domain policy are later milestones on top of this client.

## Read

- `internal/egress/egress_test.go` — the frozen cases; your acceptance
- `internal/egress/egress.go` — the stubs with the exact signatures
- `go.mod`

## Write

- `internal/egress/`, `go.mod`/`go.sum` (the `x/net` requirement), and
  your own log

## Done when

- `go build ./...` clean and `go test ./...` green — the whole suite
- your log records each command you ran and its result

## Stop if

- a frozen case cannot pass without changing a test or a decision above
  conflicts with what the tests demand
- the same failure survives two fixes
