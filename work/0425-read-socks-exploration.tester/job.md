---
agent: tester
runner: 0421
files: []
---

## Why

The built `read` workflow now takes `--proxies FILE` > `--proxy URL` > `BLIP_READ_PROXIES` > `BLIP_READ_PROXY` > direct. Winning input is validated with no fallback; a pool draws one SOCKS5 route for all URLs and redirects in that invocation, resolving target names locally. Proxy infrastructure may be private; destinations still need `--allow-private` for private addresses. A proxied stdout entry identifies the chosen route in `proxy_url`, including failed entries of a multi-read. Single failure keeps empty stdout and a JSON stderr envelope; direct entries omit `proxy_url`.

## Do

Exercise only the committed artifact and its help with disposable loopback-only fixtures under the private scratch directory. Choose realistic workflow combinations beyond a one-page smoke, e.g. stdin job list, toggling routes between calls, broken winning env pool against a viable lower source, or IPv6 literal refusal. You may run local temporary HTTP origins and synthetic unauthenticated SOCKS listeners; any CONNECT must stay on loopback. No public traffic, external pool or route report, managed commands, source, diffs or worker logs. Bound every binary call with `timeout --foreground` (max 15s), at most 10 invocations and 2 minutes of runtime exploration. Clean up fixture processes; write only this job's log in the repository.


## Read

- Artifact at `2a1fb68507a654e05442cc94f9b89a502c9bbd99`: /home/pi.guest/dev/blip/bin/blip
- Scratch: `/tmp/pi-tester-0425-y_z792fj`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
