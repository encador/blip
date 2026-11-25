---
status: done
---
## State
Range: 28b35ad..abf5cc0
Blocked: - (note: the job's Do section names internal/cli/read_test.go as a contract, but it is not in the Read list; not opened, so the CLI-level M3 pins are unchecked. No tests were executed; all judgements are by reading.)
Verdict: by reading, the frozen view cases in internal/read/extract_test.go look satisfied, and the default view is unchanged: Extract runs the same pipeline in the same order, and the only addition is articleLinks, computed and not emitted. Finding 1 is a behaviour gap on valid input, not a frozen-case failure.
## Work
- read: /tmp/0064/diff.patch
- read: internal/read/extract.go
- read: internal/read/views.go
- read: internal/read/model.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go
- read: /home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability/v2@v2.1.3/parser.go (lines 219-250, fixRelativeURIs; clean calls near 525-530)
- read: /home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability/v2@v2.1.3/utils.go (toAbsoluteURI, lines 55-120)
- read: /home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/convert.go (lines 40-54)
- read: /home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/converter/convert.go (lines 58-115)
- read: /home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/collapse/collapse.go (lines 20-82)
- grep/find (module trees and go.mod, for the names above): no further files opened
## Findings
- internal/read/extract.go:183 - articleLink drops an anchor when url.Parse(raw) fails, e.g. href "http://example.org/50%-off" (invalid %-escape in the path). readability's toAbsoluteURI returns http(s) hrefs unchanged before parsing (utils.go, "absolute HTTP(S) URI, return as it is"), so the link reaches articleLink and is silently omitted from --links.
- internal/read/extract.go:145-146 - the comment says "Navigation and footer never reach this node, so no further region filter is needed." readability removes footer and aside from the article (parser.go:528, 530) but nothing removes nav (its only mention is the inner-text list, render/inner_text.go:101). A <nav> inside the article candidate keeps its anchors, so --links returns them.
## Uncovered
- Outline view, first section alone over the cap: bigPage(3, 3000) with ViewOutline and maxChars 1000 gives outline = [S1] only, truncated true, content starting "… 2 sections omitted (" (chars = S2 + S3 chunks). Every frozen outline cap case keeps at least two entries.
- Links view, first link over the cap: linksCapPage with maxChars 30 gives links = [l1] only, truncated true, content "… 4 links omitted (164 chars)\n".
- Links view, cap at the boundary: linksCapPage with maxChars 205 (5 x 41) gives all five links, truncated false, content "". With 204 it gives four links and "… 1 links omitted (41 chars)\n".
- Links view, credentialed FinalURL: FinalURL "http://user:pw@example.org/dir/page" with an article containing <a href="next">Next page</a> gives Links[0].URL "http://example.org/dir/next" and no link containing "user:pw". The stripped base is pinned for content only (TestExtractBaseIsStrippedFinalURL).
- Links view, anchor text across a line break: <a href="/x">multi<newline>   line</a> inside the article gives Text "multi line" (collapseSpace). No frozen case has multi-word or multi-line anchor text.
