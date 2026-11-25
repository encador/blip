---
status: done
---
## State
Range: 5beb482..daf4648
Blocked: -
## Work
- read: work/0072-review-t0071.review/job.md
- read: /tmp/0071/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go
## Findings
- none. Verdict: the new keepVerbatimHref comment states the implemented rule. The scheme decides alone (rawScheme on stripURLSpace'd href, then httpScheme); http(s) is kept whatever follows the terminator; control bytes are scanned (hasOtherControlByte on raw) only when rawScheme returns "". The strip is classification-only. Checked against the frozen cases: ControlByteAfterSchemeKept (http scheme, \x01 after terminator, kept); LeadingControlByteDropped (\x01 before terminator, rawScheme "", dropped); TabInHTTPSchemeKeptAsWritten (tab in scheme, classifies http, emitted raw with tab); LFInMalformedRelativeKept (LF is not an "other" control, relative, kept); MalformedHrefKept (http and relative malformed escapes, kept). The diff is comment-only: every +/- line is a // line, and the code lines in the hunk are unchanged context. The url.Parse refusal of these inputs is taken from the test comments and Go net/url's control-byte check; net/url was not opened.
## Uncovered
- href="/deal%2&#1;" (relative, malformed escape, \x01 after the path) in a body that passes the threshold: url.Parse refuses, rawScheme is "", the scan finds \x01, so no link is emitted. No frozen case pins a scheme-less href with a non-tab/LF/CR control byte; the dropped-control pins all carry a scheme.
- href="HTTP://example.org/50%-off&#1;": refused, case-folded http scheme, control byte after the terminator, so kept as written with the \x01 in the URL. The frozen pins cover lowercase http with a trailing control byte and uppercase HTTP without one, never the two together.
- href="&#9;http://example.org/50%-off" (leading tab, malformed escape): articleLink's TrimSpace strips the leading tab before url.Parse, so the verbatim path emits "http://example.org/50%-off" with no tab. No pin covers leading or trailing tab/LF/CR, and the keepVerbatimHref comment's "never from the emitted text" does not mention this trim.
- href="ht&#9;tp://example.org/x&#1;": the tab is stripped for classification, the scheme reads http, and the \x01 sits after the terminator, so the link is kept as written with both bytes. The frozen tab case has no trailing control byte.
