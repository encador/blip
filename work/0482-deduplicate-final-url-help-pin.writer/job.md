---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
---

## Why

One test overconstraint remains: the final_url help fact must say resulting URL and userinfo absent, once, not both synonymous phrasings.

## Do

Correct only the duplicate redaction phrase assertion in TestReadHelpContent's final_url case. Preserve the positive requirement and keep it red on baseline for missing help. Verify focused baseline; do not edit source/other tests, do not commit.

## Read

- `internal/cli/read_test.go` affected fact; `internal/cli/cli_test.go` helper semantics.

## Done when

One concise requirement, with red baseline and log.

## Stop if

A single localized assertion cannot fix the overconstraint.
