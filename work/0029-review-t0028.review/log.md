---
status: done
---
## State
Range: not stated in job.md (patch read from /tmp/0028/diff.patch, 62 lines)
Blocked: -
## Work
- read: work/0029-review-t0028.review/job.md
- read: /tmp/0028/diff.patch
- read: internal/cli/cli.go
- read: internal/cli/search_test.go
- read: internal/cli/cli_test.go
- read: internal/cli/config_test.go
- grep: internal/cli/cli.go (line numbers only: case "instance", positional[1] check, joinCommand call, SetInterspersed)
## Findings
- internal/cli/cli.go:171 - the instance dispatch tests only positional[1] before the globals parse, and top-level parsing is non-interspersed (cli.go:131), so `instance --url X up` and `instance --url=garbage up` never reach the up/down branch; they fall to runUnknownCommand (cli.go:175) and return exit 2 unknown_command "instance up" (cli.go:216), so `--url=garbage` yields unknown_command, not invalid_flag. `--url X instance up` and `instance up --url X` both run the stub, so placement of --url changes the outcome, against the either-position requirement.
- internal/cli/cli.go:216 - joinCommand(fs.Args()) takes post-`--` tokens as positional, so `frobnicate -- --bogus` returns unknown_command "unknown command \"frobnicate --bogus\"", naming a flag-shaped token, which the "never flags" requirement forbids. Boundary case; the architect decides whether `--` is in scope.
## Uncovered
- `--url=garbage frobnicate --url http://ok` (exit 2 unknown_command naming "frobnicate"): post-word valid URL replaces a bad pre-word one for unknown commands; the frozen last-url-wins case covers only search, and the stubs.
- `frobnicate --url=garbage --version`: exit 0, "blip dev" on stdout, empty stderr; no frozen case has version after an unknown word with a bad URL (the frobnicate pin uses --help).
- `--url=http://ok frobnicate --url` (dangling --url, no value): expected exit 2 invalid_flag from the globals parse; no unknown-command case covers a flag missing its value.
- `instance --help up` (no URL flag): expected exit 0 usage text, not unknown_command or a stub run; no frozen case puts a flag between `instance` and `up`, which is where finding 1 lives.
- bare `instance` with no flags and nothing configured: expected exit 2 unknown_command naming "instance" (not exit 4); the only bare-instance pin passes --url=http://x.
