---
status: done
---
## State
Range: 780d4d8a8f9c8d0646e989ca9d2057b84e369ac2..73683650e601e9c293330c58dd4a6301bbc948d8
Blocked: -
## Work
- read: work/0418-managed-search-proxy-source-review.reviewer/job.md
- read: /tmp/0416/pi-reviewer-0418-r5oxfrex/diff.patch
- read: internal/proxyconfig/config.go
- read: internal/cli/instance.go
- read: internal/cli/help.go
- read: internal/instance/instance.go
- read: internal/state/state.go
- read: internal/cli/instance_test.go
- read: internal/cli/cli_test.go
- read: internal/cli/doctor_test.go
- read: internal/cli/search_test.go
- read: internal/state/state_test.go
- read: internal/instance/settings.yml (embedded surroundings of renderSettings/proxySettingsKey)
- read: internal/runtime/runtime.go, internal/runtime/nerdctl.go (Spec read-only bind), go.mod
- grep: internal/cli for fail/codeInvalidFlag/exitError
- limitation: -
## Findings
- none
## Uncovered
- material: healthy proxied instance (record proxy_file=A), `instance up --proxies` with a different, nonexistent path B -> expect exit 5 state_mismatch with the down-then-up hint, no pool open, no pull, no HTTP; pinning that the winning pool is read only on cold creation. Existing mismatch cases all use valid pools, so loading the pool before the refusal would exit 2 invalid_flag unnoticed.
- material: a loopback TCP listener on 127.0.0.1:1080, `instance up --proxy socks5://127.0.0.1:1080` -> expect zero connections to that listener plus the normal installed proxy_url and one-entry all:// list; no named test observes endpoint-validation traffic directly, only healthz-fixture requests.
- material: only `BLIP_SEARCH_PROXY=socks5://127.0.0.1:1080` set (no flags, no pool env), `instance up` -> expect cold create persisting exactly that proxy_url, one-entry all:// list and `proxy_url=...` in status. URL env is exercised only as an invalid winner or a lower-priority loser, so a successful env-URL-winner install has no check.
- material: pool containing `socks5://proxy.example:1080`, blanks, and `socks5h://PROXY.Example:1081`, `instance up --proxies` -> expect both installed in order and original spelling with no DNS traffic; every installed endpoint in the named tests is an IP literal, so the IDNA hostname path and spelling preservation on real hostnames are unchecked.
- optional: `--proxies` pointing at a FIFO with a writer, `instance up --proxies <fifo>` -> expect a prompt exit 2 invalid_flag naming --proxies and no settings/state files; the non-regular-file pin uses a directory, so the nonblocking open/fstat path has no direct case.
