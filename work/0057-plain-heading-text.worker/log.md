---
status: done
---
## State
Done: all four named failing cases green; the ten named green neighbours still green; `go build ./...`, `go vet ./...`, `gofmt -l .` empty, `go test ./... -count=1` fully green.
Blocked: -
## Work
- read: work/0057-plain-heading-text.worker/job.md
- read: internal/read/slug.go
- read: internal/read/extract_test.go
- read: work/0056-review-t0055.review/log.md
- read: go.mod, internal/read/extract.go (articleMarkdown) - to see which converter emits the heading source.
- read: $GOMODCACHE/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/convert.go - to call the same converter from scratch.
- changed: internal/read/slug.go - rewrote `plainHeadingText`/`linkLabel` into token pieces so emphasis runs are dropped only as balanced same-char pairs and lone/mid-word runs stay literal; code spans now match equal-length backtick runs (keeping inner backticks), unmatched backticks stay literal; link labels skip escaped `\]`, destinations scan balanced parens and escaped `\)`, and `<url>` autolinks reduce to the URL; `slugify` now returns empty when the slug contains no letter/digit, so a marks-only heading takes the `section` id fallback.
- ran: scratch `/tmp/0057/main.go` with html2md v2.5.2 -> confirmed html2md emits `config\_load`, `[a\]b](http://x)`, and escapes every backtick (``the \`\`a\`b\`\` flag``); this is why escaped backticks are un-escaped before code-span scanning - otherwise the frozen `TestExtractCodeSpanWithBacktick` cannot see a delimiter.
- ran: `go test ./internal/read/ -run 'TestExtract(...four failing + ten green...)$' -count=1 -v` -> all 14 PASS.
- ran: `gofmt -l .` -> no output.
- ran: `go build ./... && go vet ./...` -> OK.
- ran: `go test ./... -count=1` -> all packages ok, `internal/read` ok.
