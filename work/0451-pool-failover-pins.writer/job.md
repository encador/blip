---
agent: writer
mode: tests
files:
  - internal/egress/egress_test.go
  - internal/search/search_test.go
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Freeze M25 Task 1 behavior at real HTTP/TLS/SOCKS and CLI boundaries. Complete bad gzip has the same final EOF error value as an actually truncated wire body. A reused HTTP/1.1 read GET and an HTTP/2 refused stream may be replayed invisibly. A mapped alias may spend a second pool attempt. Preserve status precedence and decoded caps.

## Do

Use only the four listed tests files; reuse existing boundary fixtures. For each of search and read, serve a valid gzip success, a valid member with four trailer bytes removed and matching Content-Length, and the same bytes with Content-Length four larger. Assert gzip advertisement, distinct payloads/endpoint GETs, no rotation and the unchanged body-read kind/message for complete-invalid, exactly one rotation and winning payload/spelling on wire shortfall. Keep plain short-body and decoded cap coverage green (add compressed cap control for read if absent). Test terminal status with failing body, success on the alternate and distinct last status on exhaustion; make status-before-body observable (bounded stall if useful). For read, a longer mixed-route case must pin HTTP/1.1 /first then /second then /later: first endpoint closes on its first /second regardless of tunnel freshness; trap repeated /second on that endpoint; alternate succeeds and remains selected, paths, payloads and rotations [0,1,0], no pin on successful tunnel counts. Baseline must expose a same-endpoint replay. Test trusted HTTP/2 over SOCKS and a pre-header REFUSED_STREAM with a same-route replay trap and a healthy HTTP/2 alternate (see search's existing framer fixture and CLI TLS subprocess/root injection idiom; no production seams required). Keep same-hop redirects, Referer, named/private refusal, no-fallback, cancellation green. CLI mapped IPv4 alias: rejecting proxy named by padded first IPv4 and mapped IPv6 at same port, two URLs exit 7, one accept per named URL, per-URL errors, rotations [0,0], first trimmed spelling twice, empty stderr; different ports are distinct with no order assumption. Replace or update the old egress equality-only classifier test if needed: real production path tests supersede it; don't pin helper internals or add new source seams. All traffic synthetic loopback inside tests; no live provider or real pool. Write only test files and your own log. Don't commit.

## Read

- `work/0449-pool-failover-contract.architect/job.md` Task 1.
- The four scoped test files and their corresponding implementation; read `internal/proxyconfig/config.go` for spelling/selection behavior. Go net/http and existing HTTP/2 test patterns as needed.

## Done when

Run `task check` against baseline, with new negative tests independently red for intended outcomes (gzip complete-invalid, same-route read replay and alias dedup), relevant controls and existing tests green. Log commands, measured actual results (including negotiated protocol, HTTP request/stream counts and replays), and any fixture limitations. Keep tests behavioral.

## Stop if

A required case cannot be produced with existing boundaries or the scope prevents the test; report the narrow issue and evidence without changing source.
