# blip — project instructions for agents

Use [GitHub Issues](https://github.com/encador/blip/issues) as the project
backlog. Start approved jobs from `main` on an issue-linked feature branch
and deliver them through a pull request for human review and merge.

Go project. From the repository root, run `task check` as the acceptance gate
when validating changes to implementation, tests, dependencies, the Go
toolchain, or build tooling, and at every runner task close. If any of these
conditions apply or the job requires the gate, verify a pass on the final
candidate before publishing its PR. In newly drafted jobs, cite `task check`
rather than copying its underlying Go commands.

Do not run the gate just to answer questions, plan work, draft or revise an
unstarted job, or make a standalone docs-only edit. Use targeted checks as
needed. A task may extend the gate (a live smoke, a grep, an egress assertion)
but never replaces it.

From the repository root, use Task v3 (`task --list`):

- `task build` builds `./bin/blip`.
- `task test` runs the uncached Go tests.
- `task check` runs build, vet, a formatter check, and uncached tests in that
  order. It stops on failure, rejects any vet or formatter output on either
  stream, and never rewrites files.

- `task install` is a manual convenience that builds `./bin/blip` and
  copies it to `$(go env GOBIN)/blip`. It requires a nonempty Go install
  directory, prints the installed path, and does not change PATH or invoke
  the previous executable.

For an authorized CLI smoke test, use the built candidate, not the installed
CLI. Follow the job's service and time limits; use `timeout --foreground`
for CLI command bounds and preserve evidence of failed checks.

Run `govulncheck ./...` from the repository root for security reviews
and when changing dependencies or the Go toolchain. Report findings
and any scan failure. This is an additional check, not a replacement
for the acceptance gate. Install it if needed with
`go install golang.org/x/vuln/cmd/govulncheck@latest`.

Tests are behavioural contracts: table-driven, at package boundaries
(public API or CLI), never internal structure. New cases join the
existing test files' idioms rather than inventing new harnesses.

Measured pipeline traps, for anyone writing test fixtures — measure a
fixture through the real pipeline before pinning it, never assume:

go-readability strips headings similar to the page title (similarity
0.75, containment not exact match — a fixture whose heading repeats the
title loses it); relative hrefs resolve against the final URL after
redirects; readability leaves `#fragment` hrefs unresolved, so fragment
detection must see the raw href; html2md escapes literal backticks,
percent-encodes parentheses and other special characters in link
destinations, and answers embedded code fences with longer backtick
runs, never tildes.
