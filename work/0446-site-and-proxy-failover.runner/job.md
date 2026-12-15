---
agent: runner
architect: 0443
task: 2
files:
  - work/
---

## Why

M24 Task 2: measured challenge outcomes are exit-dependent (the M23 close
recorded HTTP 202 through the first proxied attempt and success through a
different endpoint), so a winning pool recovers by rotating. Frozen rules
(DESIGN §§4, 6, 7, 11; DECISIONS 2026-12-14): an ordered random selection
without replacement from distinct endpoints — one initial plus at most
three alternates per invocation, dedup by host and numeric port across
`socks5`/`socks5h`, DNS case and equivalent numeric/IP spellings, no name
resolution, first trimmed spelling reported. Advance on failures a
different exit could realistically solve: proxy resolution or connection
failure; network failure through the proxy (including an interrupted
otherwise-successful body the transport identifies); explicit SOCKS
CONNECT rejection; TLS verification failure; terminal HTTP error
statuses including 202; search's unexpected redirects; and search's whole
`invalid_response` class (an upstream markup change is an accepted bounded
cost). Route-independent refusals (site rule, private-address guard,
redirect refusal, local target DNS), oversized bodies, unsupported
content types and extraction outcomes stay terminal; classifications and
exits are unchanged, reported from the last attempt on exhaustion. Retry
only the failed GET — read: the failed hop only, no replay; budgets
unchanged (30 s request/chain including retries, 1 s/5 s connect clipped).
Search's envelope gains `proxy_url` (proxied only); both commands add
always-present `proxy_rotations` on stdout payloads, per-entry for read;
stderr error bodies unchanged. Only a winning pool rotates; single
`--proxy` and direct never retry; no direct fallback.

## Do

Run task 2 of `work/0443-site-and-proxy-failover.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0443-site-and-proxy-failover.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
