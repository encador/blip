---
status: done
---
## State
Base: 3838b2cc5e97b2ae05361a69639c789e158109c4
Done: Verified artifact SHA-256 and exercised stdin signals/EOF/caps, loopback read successes, in-flight cancellation, raw 304 handling, and mixed 304/success behavior via disposable loopback fixtures in scratch.
Blocked: -
## Work
- Artifact: `sha256sum /home/pi.guest/dev/blip/bin/blip` -> `efff5938720c1a3c07ac804b3dde77d552b8823a8fe875ce9dc8e44686888cbd`. All launches cleared `BLIP_PROXIES` (only ambient BLIP/proxy var present; standard proxy env scrubbed), forced `--no-proxy`, and added `--allow-private` only for loopback read URLs. Fixtures/scripts/results: `/tmp/0512/pi-tester-0517-77ozgubr/smoke.py`, `results.json`, `smoke.out`.
- Whole smoke: `cd /tmp/0512/pi-tester-0517-77ozgubr && timeout --foreground 90s python3 smoke.py > smoke.out 2> smoke.err`; outer exit 0, empty smoke.err. Ordinary CLI launches wrapped in `timeout --foreground 5s`; signal fixtures sent direct signals with 2 s kill/reap backstop. All fixtures/threads/processes cleaned up; no leftovers.
- Stdin signals: fresh empty pipe, writer kept open through exit/reap; live process idle at stdin wait (alive at 0.35 s, state S, wchan `futex_do_wait`, fd0 pipe, 0 CPU ticks over 100 ms) then signaled. read SIGINT: exit 2 in 0.0021 s; read SIGTERM: exit 2 in 0.0024 s; search SIGINT: exit 2 in 0.0022 s; search SIGTERM: exit 2 in 0.0018 s. All four: stdout 0 bytes, stderr exactly one newline-terminated JSON line with `error.code` `invalid_flag` and message `interrupted while reading URLs from stdin` (read) or `interrupted while reading query from stdin` (search); no input bytes/EOF sent.
- EOF empty-pipe controls: read exit 2, stdout empty, one JSON line `invalid_flag` message `no URL: stdin carries no URL lines`; search exit 2, stdout empty, one JSON line `invalid_flag` message `no query: pass query words or '-' to read stdin`.
- Finite two-URL `read -` EOF: loopback `/one` then `/two`; exit 0, stdout 2-element ordered array (`/one` then `/two`, titles `One Page`/`Two Page`), stderr 0 bytes; fixture requests `[/one, /two]`.
- Over-cap one byte over: read 1048577 bytes -> exit 2, stdout empty, one JSON line `invalid_flag` message `URL list from stdin exceeds the 1 MiB cap (1048576 bytes)`; search 65537 bytes -> exit 2, stdout empty, one JSON line `invalid_flag` message `query from stdin exceeds the 64 KiB cap`. Search stayed offline with over-cap filler only.
- In-flight read signal: fresh raw loopback fixture accepted and read full GET request, sent no bytes; SIGINT sent once after acceptance -> exit 4 in 0.0022 s, stdout empty, one JSON line `unreachable` message `fetching http://127.0.0.1:45585/inflight: the request failed`; fixture sent nothing.
- Single 304: fresh raw fixture sent exact 53-byte `HTTP/1.1 304 Not Modified\r\nContent-Length: 5\r\n\r\nredir` in one write, no `Connection: close`, kept socket open through CLI end. Exit 5, stdout empty, one JSON line `http_error` message `http://127.0.0.1:42635/bad304: status 304` (status 304 carried in message).
- Mixed bad 304 then independent loopback success: bad socket kept persistent/open through CLI end; separate success fixture delayed 0.1504 s after request receipt then sent 200 HTML. Exit 0 in 0.1653 s, stdout ordered array [first failure `http_error` message status 304, second success content containing `MIXED\_SUCCESS\_MARKER\_0517` (underscored markdown-escaped)], stderr 0 bytes. No standard transport log lines appeared on stderr in any case.
- Note: two script-local structural assertions in `results.json` (`single_304_extra_body` status-key check, `mixed_304_then_success` raw-marker substring check) flagged false positives because status 304 is in `error.message` and html2md escaped underscores as `\_`; raw stdout/stderr evidence above matches the expected behavior.
## Findings
- none
## Not tested
- Optional existing finite forbidden `site:` diagnostic (explicitly marked optional; not needed for the named checks).
