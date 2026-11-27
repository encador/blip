---
status: done
---
## State
Range: ff85d14..64fcb7a
Blocked: -
Verdict: the frozen cases (TestExtractLinksMalformedHrefKept, TestExtractLinksFiltering, TestExtractLinksMainContentOnly, TestExtractLinksView) reach the branches they pin, by reading; not run. The patch is not free of extra behaviour: unparseable non-http hrefs with a control byte inside the scheme are now kept (finding 1), which the skip list forbids. The comment's readability claim is true; its "(a malformed escape)" parenthetical is narrower than the code.
## Work
- read: /tmp/0067/diff.patch
- read: internal/read/extract.go
- read: internal/read/views.go
- read: internal/read/extract_test.go
- read: go.mod
- read: /home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability/v2@v2.1.3/parser.go (fixRelativeURIs 218-260, prepArticle 514-560, call 1202)
- read: /home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability/v2@v2.1.3/utils.go (toAbsoluteURI 60-107)
- read: /usr/lib/golang/src/net/url/url.go (getScheme 369-390, Parse 399-412, parse CTL check 436, parseHost 549, stringContainsCTLByte 1317)
## Findings
- internal/read/extract.go:191 - rawScheme stops at the first control byte (default case, line 222-223 returns ""), so an href such as `java&#x09;script:alert(1)` (tab decoded by the tokenizer) gets scheme "" and is kept as Link.URL "java\tscript:alert(1)"; before the patch it was dropped. url.go:436 makes Parse fail on the tab; readability's fixRelativeURIs (parser.go:220-255, "javascript:" prefix check) and toAbsoluteURI (utils.go:95-106) leave the string unchanged, so it reaches articleLink. Breaks the non-http(s) skip list; browsers strip tab/newline inside URLs, so it is a live javascript: target. Same for a leading \x01.
- internal/read/extract.go:175 - comment says url.Parse refuses an href "(a malformed escape)", which understates the cause: parse also refuses control bytes (url.go:436), invalid hosts (url.go:549) and bad fragment escapes (Parse, setFragment). The control-byte case is the one behind finding 1.
## Uncovered
- `<article><p>See <a href="ftp://example.org/%zz">files</a> and more prose…</p></article>`, links view: expected the anchor is dropped (unparseable non-http scheme). No frozen case reaches rawScheme's drop branch; Filtering uses a parseable mailto.
- `<article><p>See <a href="java&#x09;script:alert(1)">x</a> and more prose…</p></article>`, links view: expected dropped (non-http scheme). Currently kept (finding 1). No frozen case carries a control byte.
- `<article><nav><a href="/x">Menu</a></nav><p>prose…</p></article>`, links view: expected the anchor kept as http://<base>/x, the in-article nav claim in the comment. linksNavPage has the nav outside the article only.
- `<article><aside><a href="/side">Side</a></aside><p>prose…</p></article>`, links view: expected the anchor dropped (readability's aside clean, parser.go:530). Likewise an in-article footer (parser.go:528). The comment's footer/aside claim is pinned nowhere.
- `<a href="HTTP://example.org/50%-off">sale</a>` in article, links view: expected kept as written, uppercase scheme not normalised. httpScheme's case fold on the raw path is untested; the frozen malformed case is lowercase only.
