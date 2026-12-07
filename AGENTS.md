# blip — project instructions for agents

Go project. The acceptance gate, run as written, for every task and
every milestone close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

A task may extend it (a live smoke, a grep, an egress assertion); it
never replaces it. The tree is expected clean: `go vet` output, any
`gofmt -l` hit, or a failing package is a failed run. From the repository
root, `scripts/check` is a convenience wrapper for the same four checks;
it rejects vet and formatter output and never rewrites files.

For approved live managed-instance checks on rootless nerdctl/containerd,
reuse the setup helper, once per required acceptance run:

    go build -o /tmp/<job-id>/managed-smoke ./cmd/managed-smoke
    /tmp/<job-id>/managed-smoke --timeout 240 -- /tmp/<job-id>/scenario.sh /tmp/<job-id>/blip

Build the Linux-only helper once into job scratch and run it directly (not
via `go run` or a wrapper), so signals, exit status and shim dispatch reach
the intended binary.

The job still specifies the artifact, scenarios, assertions, authorized
services and run limits. The helper sets up and cleans up a fresh containerd
namespace, nerdctl data root, CNI bridge/IPAM, and Blip state under `/tmp`;
it does not run assertions or replace either acceptance gate. The trusted
scenario inherits the shim on `PATH`, `BLIP_SMOKE_DIR` for scratch and
`BLIP_SMOKE_TRACE` for a redacted nerdctl call log. Prefix a command with
`BLIP_SMOKE_READ_ONLY=1` to allow only `ps`/`inspect`, or
`BLIP_SMOKE_DENY_PULL=1` to inject a pull refusal; attempts are recorded.
Keep evidence you need outside the disposable directory. Use
`timeout --foreground` for per-command limits so child processes stay in
the scenario's group. Do not bypass the shim, detach processes, use
existing state, or contact unauthorized services; this helper isolates
resources, not network access. A setup or cleanup failure is not a passing
smoke. SIGINT and SIGTERM stop the scenario group and let bounded cleanup
finish. Incomplete cleanup reports the retained scratch path. SIGKILL and
system crashes are not recoverable by the helper. No rootful fallback.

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
