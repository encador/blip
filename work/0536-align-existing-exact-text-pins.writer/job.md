---
agent: writer
mode: tests
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

Test maintenance explicitly allowed by Task 3: measured interim gate has exactly two old assertions contradicting intentional byte-for-byte pass-through. Both conflict only because they expect prior newline normalization. All new freeze pins are green.

## Do

Update only these expectations and their accompanying comments/messages: `TestExtractLinearCapKeepsWholeSections` has full fitted decoded body 1,356,890 runes including its existing two trailing LFs (old assembly dropped one), preserving all heading and outline controls. `TestReadPassthroughNeedsJSKeyPresentAndFalse` receives the exact 29-rune no-LF text it served (old preview assembly had one synthetic LF); retain needs_js and metadata pin. Keep fixtures unchanged and do not relax any assertion or change source. No additional external or multi-URL coverage. Run `GOPROXY=off GOSUMDB=off task check` and log the outcome; no commits.

## Read

- The two allowed files, the two named cases.
- work/0511-read-stress-followups.architect/job.md — only Task 3.

## Done when

Gate green, only the two conflicting assertions plus necessary related prose changed.

## Stop if

Another check fails for a different reason; report it without widening the job.
