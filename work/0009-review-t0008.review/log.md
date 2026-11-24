---
status: done
---
## State
Range: bf12cc5..64c09e4
Blocked: -
## Work
- read: work/0009-review-t0008.review/job.md
- read: /tmp/0008/diff.patch
- read: internal/cli/config_test.go
- read: internal/cli/cli.go
## Findings
- none
## Uncovered
- `--url=http://[]:8080 search x`: url.Parse accepts the bracketed empty host, Hostname() returns "", so expect exit 2 with code invalid_flag; no test covers an empty bracketed host.
- `--url=http://:8080 search x` with `BLIP_SEARXNG_URL=http://env.example` set: expect exit 2 invalid_flag, not fall-through to env; the env-precedence test only uses `--url=garbage`.
- `--url=http://user@:8080 search x`: userinfo before a port-only host; Hostname() is still empty, so expect exit 2 invalid_flag.
- `--url=http://localhost:8080 search x` (host with port, must be accepted): expect the not_implemented code (exit 2), not invalid_flag; no test pins that the Host→Hostname change still accepts host:port.
- `--url=http://[::1]:8080 search x` (IPv6 literal with port, must be accepted): expect not_implemented, not invalid_flag; the patch's Hostname() path for bracketed hosts is untested on the accept side.
