---
status: done
---
## State
Range: 78147c8..a0a3662
Blocked: -
## Work
- read: /tmp/0069/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go
- read: /usr/lib/golang/src/net/url/url.go (Parse cut at '#', CTL check, getScheme; lines 369-401, 436)
- grep: internal/read/extract.go (line numbers only)
## Findings
- internal/read/extract.go:215 - keepVerbatimHref's comment says an href carrying another ASCII control byte is not emitted, but line 222 returns httpScheme(s) before the control-byte scan at line 224, so `http://example.org/50%-off` plus a raw 0x01 is emitted with the byte in Link.URL. The pre-patch code also kept it, so the comment disagrees with the behaviour; the job's "http(s) kept as written" reads as the intent, so the comment is the defect.
- internal/read/extract.go:190 - the control-byte rule runs only when url.Parse fails. net/url cuts at '#' before its CTL check (url.go:401, 436), so `/one#<0x01>` parses, resolves, and is emitted as http://example.org/one#%01, while `/one%zz#<0x01>` is dropped. The rule "no-scheme href with another control byte is dropped" holds only for hrefs that fail to parse. Output is escaped, so consumer impact is low.
## Uncovered
- `<a href="&#1;javascript:alert(1)">x</a>`: a leading C0 byte before the scheme survives TrimSpace; expected no link. No case covers a leading control byte.
- `<a href="ht&#9;tp://example.org/50%-off">x</a>`: a tab inside an http scheme; expected kept as written with the tab in Link.URL, not normalised to http://. Every frozen tab case is non-http.
- `<a href="/deal%2&#10;x">y</a>`: an LF in a malformed relative href; expected kept with the LF in Link.URL (tab/LF/CR are not "other" controls). No relative href with tab/LF/CR is pinned.
- `<a href="http://example.org/50%-off&#1;">x</a>`: an http href with a control byte after the scheme; outcome unpinned, current code keeps it (see finding 1).
- `<a href="/one#&#1;">x</a>` (parseable): a control byte in the fragment of a parseable relative href; outcome unpinned, current code emits http://example.org/one#%01 (see finding 2).

Verdict (by reading; nothing run): the four frozen fix cases are satisfied. TestExtractLinksControlByteSchemeDropped: "java\tscript:alert(1)" fails Parse on CTL, rawScheme of the stripped form is "javascript", dropped. TestExtractLinksMalformedHrefKept: both hrefs fail Parse; the http one is kept by scheme, "/deal%2" is relative with no other control byte, kept. TestExtractLinksUnparseableFTPDropped: "ftp" is not http, dropped. TestExtractLinksUppercaseSchemeKeptAsWritten: EqualFold keeps "HTTP", raw kept. The parseable path (lines 201-205) and the filtering and view cases are unchanged by the diff. Behaviour changes beyond the named classification: none found; finding 1 is comment-only, finding 2 is an existing gap in the parseable path, not a new change.
