---
status: done
---
## State
Base: 36eee263d96b08c1de63f989568340fa33fad242
Done: 14 bounded invocations across three private-lab runs: offline help/version; literal positional search including Unicode, punctuation, interior and leading dashes, option terminator; trimmed stdin search; bare `-` among words; organic, recognized-empty, challenge, and immediate clean retry; removed search flag and ambient proxy handling; one-per-line read stdin with same-site redirect; search after read. All observed exits, streams, JSON, and request traces matched the stated contract.
Blocked: -
## Work
Artifact `/tmp/0431/blip`, SHA-256 `6ba64cacb076dd064be6d8559f8c8bba37daeec37ded60dbdaad029bdf3ca775` (matches job). Every call was `timeout --foreground 5s "$BLIP_ARTIFACT" ...` inside `unshare -Urnm sh /tmp/pi-tester-0437-kdi0yn5j/lab.sh`; lab rc 0 on all runs, 14 invocations total, no leftover origin/blip processes.

Run 1 (4 invocations, no wire requests):
- `--help` rc 0, 4768-byte usage text on stdout, empty stderr.
- `--version` rc 0, `blip dev` / `commit dev` / `date dev` on stdout, empty stderr.
- `search --help` rc 0, 597-byte search section on stdout, empty stderr.
- `read --help` rc 0, 3004-byte read section on stdout, empty stderr.

Run 2 (9 invocations; wire delta after each):
- `search -- café C++ a-b -q --version`: rc 0, query `café C++ a-b -q --version`, 2 organic results; wire +1 `GET /lite/?q=caf%C3%A9+C%2B%2B+a-b+-q+--version`.
- `printf '  spaced query \n' | search -`: rc 0, query `spaced query`, 2 results; wire +1 `GET /lite/?q=spaced+query`.
- `search empty-fixture`: rc 3, stdout `{"query":"empty-fixture","results":[]}`, stderr 0 bytes; wire +1.
- `search challenge-fixture`: rc 5, stdout 0 bytes, stderr `{"error":{"code":"invalid_response","message":"DuckDuckGo Lite returned a challenge page"}}`; wire +1.
- `search clean-retry` immediately after the refusal: rc 0, 2 results, empty stderr; wire +1. No retry of the failed request.
- `printf '…/read-start\n…/read-final\n' | read -`: rc 0, two-element JSON array in input order, both plain text `Independent read.\n`, first entry `final_url` `/read-final`; wire +3 (`/read-start` 302, its `/read-final` target with `Referer`, then the second input `/read-final`).
- `search after-read`: rc 0, 2 results; wire +1.
- `search --proxy socks5://127.0.0.1:9 literal`: rc 2, stdout 0 bytes, stderr `{"error":{"code":"invalid_flag","message":"unknown flag: --proxy"}}`; wire +0.
- `HTTPS_PROXY/HTTP_PROXY/ALL_PROXY=http://192.0.2.2:9 search ambient-proxy`: rc 0, 2 results; wire +1 direct origin request, no proxy attempt.

Run 3 (1 invocation):
- `search foo - bar </dev/null`: rc 0, query `foo - bar`, 2 results; wire +1 `GET /lite/?q=foo+-+bar`.

Wire totals: 10 logged requests across run 2, 1 across run 3; every search call produced exactly one origin request except valid reads, which produced one per hop/input.
## Findings
- none
## Not tested
- Search `status429` and `relative-redirect` fixture responses, 64 KiB stdin cap, 1–500-rune query boundaries, and blank stdin rejection: the job states individual status boundaries already have scripted acceptance; the invocation budget was spent on cross-invocation combinations.
- Legacy command names and legacy flags other than `--proxy`: exact names were not supplied by the public help or job, so guesses could not be judged against a contract.
- Read `--outline`, `--section`, `--for`, `--links`, `--max-chars`, and mixed success/failure multi-URL arrays: read is unchanged/out of the changed-feature scope, the fixture documents only plain-text read endpoints, and the budget was exhausted.
- Organic result URLs were intentionally not followed, per the job.
