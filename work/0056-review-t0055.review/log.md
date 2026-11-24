---
status: done
---
## State
Range: 213fb35..9168278
Blocked: -
## Work
- read: work/0056-review-t0055.review/job.md
- read: /tmp/0055/diff.patch
- read: internal/read/slug.go
- read: internal/read/extract_test.go
## Findings
- internal/read/slug.go:190 - `case c == '*' || c == '_' || c == '~': i++` drops every `*`, `_` and `~`, not only emphasis/strikethrough delimiters: "## foo_bar" now titles "foobar" and slugs "foobar" (was "foo-bar"); "5 * 3" titles "5  3". Breaks "no other behaviour may change"; no frozen pin catches it.
- internal/read/slug.go:171-172 - an unmatched backtick hits the else branch and is dropped unwritten: "## Press ` to run" titles "Press  to run"; CommonMark renders a lone backtick literally. Contradicts "the text it renders as".
- internal/read/slug.go:168-170 - a code span closes at the first following backtick, so "``foo`bar``" yields "foobar" (renders "foo`bar"). Contradicts "code-span backticks carry no text" / code span reduced to its text.
- internal/read/slug.go:217-221 - the link destination ends at the first ')': "[x](http://en.wikipedia.org/wiki/Foo_(bar))" titles "x)". Contradicts "a link label replaces its destination".
## Uncovered
- Heading "## [a\]b](http://x)": linkLabel ignores backslash escapes, so the escaped `]` closes the label, the next byte is not `(`, and the link is not recognised. Title is "[a]b](http://x)", expected "a]b".
- Heading "## \u0301" (only a combining mark): IsMark admits the mark, slugify returns it, and id() skips the "section" fallback. Slug is the bare mark; expected "section".
- Heading "## Foo \u0301bar" (mark after a space, no base letter): the mark is written after a dash and kept in the slug, giving "foo-\u0301bar" where the prior code gave "foo-bar". Contradicts "marks belong to their base letters".
- Heading "## [Docs][1]" (reference link) or "## <https://example.org>" (autolink): the inline-only reduction leaves the markup literal; title "[Docs][1]", slug "docs-1", expected plain "Docs".
