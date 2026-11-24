---
status: done
---
## State
Range: fb7e958..b4f4107
Blocked: -
## Work
- read: work/0003-review-t0002.review/job.md
- read: /tmp/0002/diff.patch
- read: internal/cli/cli_test.go
- read: internal/cli/cli.go
- read: main.go
- read: internal/build/build.go
- read: go.mod
- read: go.sum
## Findings
- internal/cli/cli.go:117 - `-h` is not defined on the flagset; pflag (ContinueOnError) reports it as ErrHelp ("pflag: help requested") through the Parse error path, so `blip -h` exits 2 with an invalid_flag error instead of printing the usage text as `--help` does. Based on pflag's behaviour as I know it; not run-verified.
- none further.
## Uncovered
- Run(["-h"]) with a bytes.Buffer stdout: expected exit 0 with usage text on stdout and empty stderr; the diff gives exit 2 with an invalid_flag error (see finding 1).
- Run(["--help","--version"]): expected usage text and exit 0 (help checked first); no test pins this precedence.
- Run(["--url"]) with no value, stdout a buffer: expected exit 2, single-line JSON on stderr with code "invalid_flag"; no test checks the URL-without-value path.
- Run(["--bogus"]) with stdout a buffer: expected single-line JSON on stderr with code "invalid_flag"; TestUnknownFlagExits2 only checks that stderr is non-empty, not its JSON shape.
- Run(["--url=http://x","instance"]) with stdout a buffer: expected exit 2, code "unknown_command", message naming "instance" (joinCommand with a single positional); no test covers a bare `instance` or a global flag placed before a command.
