# blip — project instructions for agents

Go project. From the repository root, run `task check` as the acceptance gate
when validating changes to implementation, tests, dependencies, the Go
toolchain, or build tooling, and at every runner task close and milestone
close. In newly drafted jobs, cite `task check` rather than copying its
underlying Go commands.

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

None of those tasks invokes nerdctl or requires a daemon. `task build` alone
never runs teardown.

- `task install` is a manual dev-VM convenience, not an official install
  path. It builds `./bin/blip`, attempts `instance down` with the installed
  CLI (or the candidate if no installed executable exists), and copies the
  candidate to `$(go env GOBIN)/blip`, the native `go install` destination.
  It prints the installed path and does not change PATH; add the directory
  to PATH if needed to run `blip` by name.

Install teardown uses the normal nerdctl configuration and can stop the
managed instance. It never restarts it. If teardown fails, install shows
its diagnostic and warns but still attempts the copy. Successful teardown
leaves the instance stopped; a warning is not proof that it stopped.

Approved live managed-instance checks on the dedicated dev VM use the
current user's normal rootless nerdctl/containerd configuration and normal
Blip state. **A live run may take down an existing managed Blip instance.**
After `task build`, run `./bin/blip instance up` and `./bin/blip instance down`
directly as the job specifies, and attempt teardown with the same binary
even if a scenario step fails. No runtime shim, separate namespace or
state/data root, CNI setup, registry or runtime resource pruning, or rootful
fallback. Follow the job's required assertions, authorized services and time
limits. Use `timeout --foreground` for CLI and runtime command bounds, bound
HTTP requests, and preserve evidence of failed checks or incomplete teardown.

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
