---
status: done
---
## State
Range: not given in job; patch index lines: sanitise.go a6a92bd..a0aea98, search.go 20d12ae..4daf89c
Blocked: -
## Work
- read: /tmp/0017/diff.patch
- read: internal/search/search_test.go
- read: internal/search/sanitise.go
- read: internal/search/search.go
## Findings
- internal/search/search.go:161 - `"results": null` passes the `raw.Results == nil` check: json.RawMessage receives the literal `null` (non-nil bytes), json.Unmarshal yields a nil slice with no error, so the body is a successful empty search. Requirement 1 lists `{}`, `null` and key-less objects as unreachable and treats key presence as the test; the key-present-with-null case is neither pinned nor rejected. Architect to decide whether it should be KindUnreachable.
- internal/search/sanitise.go:33 - stripTags forwards only TextToken; CommentToken is dropped, and the tokenizer emits one for `</` followed by a non-letter, `<!` and `<?`, reading to the next `>` or EOF. So "Use a </ b" becomes "Use a " and "x <! y" becomes "x ", losing trailing text although that `<` does not start a tag (requirement 2: a bare `<` stays visible).
## Uncovered
- "a < b" (bare `<` followed by a space) -> "a < b"; no frozen case contains a `<` that does not start a tag.
- "x<!-- a > b -->y" -> "xy"; no frozen case pins comment stripting or a `>` inside a comment.
- "&amp;lt;b&amp;gt;" -> "&lt;b&gt;"; the frozen escaped-tag case pins only "&lt;b&gt;", not the single decode of an escaped ampersand.
- "fl\u009b31" (C1 CSI with no final byte, at end of string) -> current output "fl31"; requirement 3 is pinned only for the terminated sequence.
- `{"query":"x","results":{}}`, `{"results":5}` and `{"results":[1]}` -> KindUnreachable via the second json.Unmarshal; no frozen case reaches that failure path.
