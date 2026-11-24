---
status: done
---
## State
Range: not given in job; patch read from /tmp/0026/diff.patch
Blocked: -
## Work
- read: /tmp/0026/diff.patch
- read: internal/cli/cli_test.go
- read: internal/cli/config_test.go
- read: internal/cli/search_test.go
- read: internal/cli/cli.go
- read: internal/cli/search.go
- read: internal/search/search.go
## Findings
- internal/cli/cli.go:162 (with search.go:100-101 and cli.go:215-218, 166, 168) - the pre-command `--url` is no longer validated before dispatch; a valid post-word `--url` replaces it and the bad one is ignored. M1 ran `fs.Changed("url") && !usableHTTPURL(*url)` at top level before the switch (removed in the hunk @@ -142), so `--url=garbage search x --url=http://ok` and `--url=garbage read --url=http://ok` were exit 2 invalid_flag in M1 and are exit 0 / exit 2 not_implemented now. No frozen case pins this; the requirement "a bad pre-command --url is still rejected" reads against it.
- internal/cli/cli.go:175-177 and :180-182 - with `--url=garbage` before `instance` or an unknown word, `--help`/`--version` after the word are never parsed; the result is invalid_flag exit 2, not usage/version exit 0. Requirement 2 ("win in every position") read literally fails here. M1 also gave unknown_command for `instance --help` with no --url, so no M1 pin decides it; spec question for the architect.
## Uncovered
- `read --url=garbage` (post-word bad URL on a stub): expect exit 2 invalid_flag. Only the pre-command form is pinned (TestBadURLFlagInvalidAlsoForRead).
- `read --url=garbage --version` and `doctor --url=garbage --help`: expect exit 0 with version/usage text. No frozen case covers post-word help/version against a bad URL on a stub.
- `doctor --help` with nothing configured (isolate): expect exit 0 usage, not the exit-4 no_url hint. Stub help must not reach requireInstance.
- `doctor --bogus` and `instance up --bogus` with nothing configured: expect exit 2 invalid_flag, not exit 4. Argument errors must win over resolution; only read --bogus is pinned, and not with an unconfigured environment.
- `BLIP_SEARXNG_URL=http://env.example`, then `doctor --url=garbage`: expect exit 2 invalid_flag, not env-resolved to exit 0/2 not_implemented. Bad-beats-env is pinned for search (pre-command) only.
