---
agent: tester
runner: 0512
files: []
---

## Why

Independent Task 1 delivery evidence: a signal while `read -` or `search -` is waiting on stdin should be an interrupted-input usage error, not a hang or a network error. Read still exits 4 when a request already in flight is interrupted. The binary's stderr carries the CLI's JSON errors, never standard transport log lines.

## Do

Verify the named binary by SHA-256 and run only that binary, with your own disposable fixture/script and fresh readiness per launch using the scratch below. Treat it as a black box: no source, repository tests, diffs, or worker records. Record each check's exit and stdout/stderr shape, signal timings relative to send, and any unexpected output.

- For `read --no-proxy -` and `search --no-proxy -`, four separate launches (SIGINT and SIGTERM each): give a fresh empty pipe whose writer remains open until exit is observed/reaped; allow the live process to reach its stdin wait (not startup), send the named signal, and require exit 2 within 2 s, empty stdout, and exactly one newline-terminated JSON line with `error.code` = `invalid_flag` and a message naming interrupted stdin. No request; no bytes or EOF to release the process before it exits.
- EOF controls for both commands from an empty pipe (existing `invalid_flag` empty-input diagnostic, exit 2), and a finite two-URL list to `read -` with EOF (loopback successes, ordered array and no stderr). Check the one-byte-over-cap refusals for read (1 MiB) and search (64 KiB); keep search offline using only empty/over-cap input and optionally the existing finite forbidden `site:` diagnostic, not a valid live search.
- Fresh loopback fixture accepts and reads the request to a `read --allow-private` URL but sends no headers. Signal once after acceptance. Require exit 4, empty stdout, and exactly one newline-terminated JSON `unreachable` error.
- Fresh raw loopback HTTP/1.1 fixture sends `HTTP/1.1 304 Not Modified\r\nContent-Length: 5\r\n\r\nredir` in one write and leaves the connection persistent (no Connection: close). A single URL exits 5 with empty stdout and exactly one newline-terminated JSON `http_error` carrying status 304. Mixed run names that bad URL followed by an independent loopback success: keep bad socket open and delay the success response briefly (150 ms after receipt is sufficient for this fixture) to allow the idle transport to process the extra body. Expect exit 0, ordered failure/success array and empty stderr. The fixture's pre-fix baseline has already been measured; do not run an older binary.

Only disposable loopback HTTP is authorized; no live provider, public DNS, installation, persistent config, or fake proxy needed. Clear ambient proxy configuration (BLIP and standard proxy env), force `--no-proxy`, and add `--allow-private` only for loopback read URLs. Use `timeout --foreground 5s` to bound ordinary CLI launches; signal fixtures must send the intended signal with a kill/reap backstop, and the held-pipe writer must stay open through exit. Bound the whole smoke with `timeout --foreground 90s`, and clean up any fixture and process on failure.


## Read

- Artifact at `3838b2cc5e97b2ae05361a69639c789e158109c4`: /home/pi.guest/dev/blip/bin/blip (SHA-256 efff5938720c1a3c07ac804b3dde77d552b8823a8fe875ce9dc8e44686888cbd; vcs.revision 3838b2cc5e97b2ae05361a69639c789e158109c4, vcs.modified=false)
- Scratch: `/tmp/0512/pi-tester-0517-77ozgubr`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
