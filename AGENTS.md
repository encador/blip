# blip — project instructions for agents

Go project. The acceptance gate, run as written, for every task and
every milestone close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

A task may extend it (a live smoke, a grep, an egress assertion); it
never replaces it. The tree is expected clean: `go vet` output, any
`gofmt -l` hit, or a failing package is a failed run.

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
