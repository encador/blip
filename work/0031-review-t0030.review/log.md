---
status: done
---
## State
Range: not stated in job; patch read from /tmp/0030/diff.patch (single hunk, internal/cli/cli.go only)
Blocked: -
## Work
- read: /tmp/0030/diff.patch
- read: internal/cli/cli.go
- read: internal/cli/search_test.go
- read: internal/cli/cli_test.go
- read: internal/cli/config_test.go
## Findings
- internal/cli/cli.go:202-204 - the `--` terminator is lost before the up/down dispatch: `ifs.Args()` no longer contains `--`, so `runStubCommand` re-parses `words[1:]` as flags. `instance up -- --help` prints usage and exits 0 (should be the stub, exit 2); `instance up -- --url=garbage` exits 2 invalid_flag (should be the stub). `read -- --help` is not affected because `runStubCommand` receives the raw args there. Basis: pflag drops `--` from Args; that is standard pflag behaviour, not shown in the named files, so treat it as unverified until checked.
## Uncovered
- `--url=http://ok.example instance --url=garbage up` → exit 2 invalid_flag (post-word bad URL overrides a valid pre-word URL). No case pins a pre-word valid URL with a post-word bad one.
- `instance up --url ""` → exit 2 invalid_flag (empty post-word URL is a bad value, not a fall-through to env/state). Only the pre-word empty form is pinned, and only for search.
- `instance xyz --help` → exit 0 with usage (help wins over an unknown word inside the instance branch). Pinned only for `instance --help` with no word.
- `instance down --bogus` → exit 2 invalid_flag, and `instance --version down` → exit 0 with version text. No case exercises up/down with an unknown flag or with version.
- `--url=garbage instance` → exit 2 invalid_flag (bad URL beats the unknown-command error, M1 order). The only bare-instance cases have no URL, or a valid one.
