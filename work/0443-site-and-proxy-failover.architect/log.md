---
status: working
---
## State
Base: `96747f0` on `redesign`
Integration: `redesign`
Active: -
Done: contract freeze (DESIGN §§4, 6, 7, 11; DECISIONS M24 approval entry; PLAN M24 opened); job approved for execution
Remaining: Task 1 (site: rejection), Task 2 (pool rotation + debug fields)
Blocked: -
## Work
- 2026-12-14: owner steered the draft before approval — rotation now also covers terminal HTTP error statuses (including the 202 challenge), explicit SOCKS CONNECT rejection, and TLS verification failure; route-independent local refusals stay terminal by the owner's choice of the proxy-attributable option.
- 2026-12-14: owner challenged the status-only rotation limit; the check showed the shipped parser already pins DDG's challenge-page forms, so a recognized 200 challenge now rotates; generic unrecognized pages stay terminal as plausibly route-independent (markup change).
- 2026-12-14: owner extended rotation to any detected external error for both commands — search's whole invalid_response class and unexpected redirects rotate, with the markup-change retry accepted as a bounded cost; too_large stays terminal as a disproportionate re-download; read already rotates on every external error class it detects.
- 2026-12-14: owner asked for debug routing visibility — search's envelope gains `proxy_url` (mirroring read's entries) and both commands add an always-present `proxy_rotations` count on stdout payloads; stderr error bodies stay unchanged.
## Decisions
