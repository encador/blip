---
agent: reviewer
files: []
---

## Why

Task 4 of architect job 0221 (runner 0247): `needs_js` returns content.
A below-threshold scripted body with real content now returns flagged
(`needs_js: true`, fixed bool key on every URL object, false default);
the hard error keeps only empty or placeholder-shell bodies (plain
prose ≤ 20 runes, the runner's measured operationalization: shells
measured 0/7/12/14, shortest real stub 43) while scripts exist; the
empty-no-script path stays `empty`; the message must never claim
script-built text for a body blip actually extracted.

## Do

Read the patch at `/tmp/0250/diff.patch` (range `ad5a9bb5b41b7a17899634b2d5c287b1e984a999..ff9d0af1967e05c015c38defdf8cb8604b1017d1`). Judge the change against the frozen cases
(`internal/read/extract_test.go`, `internal/cli/read_test.go`); every
finding with evidence, up to five composed uncovered cases.

Measured pipeline facts your corners may lean on:

- readability drops a `<noscript>` body entirely (plain 0) and an empty
  `<article>` extracts to empty markdown — both are the shell/empty
  error path, pinned;
- the flag flows through `extraction.document()`, so every view
  (default, outline, section, for, links) and the passthrough branch
  carry the key; `extractionFailure` (parse/render failure) keeps the
  script→needs_js shape by construction;
- the boundary pins measure 20 plain runes → exit 3, 23 → exit 0
  flagged (`chars: 24`).

Corners worth judging (non-exhaustive): the flag's presence on the
passthrough and view payloads (case 6's shape assertion covers only
the default view); a shell body whose page carries an inline (src-less)
script only; `plainBody`'s prose measure interacting with the shell cut
(a body that is one long word, or whitespace-only prose with markdown
syntax left over); the error precedence between needs_js and empty when
the body is empty and scripts exist (pinned) versus shell-without-scripts
(falls through to content — is that reachable and honest?).

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0250/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/model.go` - changed by the patch
- internal/read/extract_test.go,internal/cli/read_test.go - the contract
- work/0221-m9-bounded-truths.architect/job.md - task 4, the contract
- DECISIONS.md 2026-11-28 row; DESIGN.md §7 taxonomy row

## Done when

- every finding carries evidence, and every uncovered case is stated so
  a drafter can transcribe it without re-deriving it
