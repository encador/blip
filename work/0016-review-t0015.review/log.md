---
status: done
---
## State
Range: not stated in job (patch at /tmp/0015/diff.patch; base and head not given)
Blocked: - (one limit, not a block: the job's ## Read names DESIGN.md §6/§11 and work/0015-search-client.worker/job.md, which the reviewer addendum excludes. I did not open them. Contract claims are checked against the patch, the frozen tests, testutil and the touched source only. Where a finding depends on DESIGN wording, it says so.)
## Work
- read: /tmp/0015/diff.patch
- read: internal/search/search_test.go
- read: internal/testutil/testutil.go
- read: internal/egress/egress.go
- read: internal/search/search.go
- grep -n: internal/search/search.go, internal/search/sanitise.go (line numbers only)
## Findings
- internal/search/search.go:158 - a 2xx body that decodes without error but is not a search response (`{}`, `null`, or an object without `results`) returns success with an empty envelope; only non-JSON 2xx reaches the unreachable branch at :161. A non-search 200 is reported as zero results with exit success.
- internal/search/search.go:150 - a 3xx with no Location header yields external_bang with Target "", and a relative Location is passed through unresolved. The caller gets an external_bang with no target to name.
- internal/search/sanitise.go:17 - tagRE `</?[a-zA-Z][^>]*>` ends at the first `>`, including one inside a quoted attribute. `<a title="a>b">link</a>` leaves `b">link` as visible text, so tags are not fully stripped.
- internal/search/sanitise.go:22,34 - ansiRE matches only ESC-introduced sequences. The 8-bit C1 CSI (U+009B) is removed by unicode.IsControl at :34, but its parameter bytes stay: "\u009b31mred" becomes "31mred", so the ANSI sequence is not stripped.
- internal/search/sanitise.go:34-35 - the control pass deletes \n and \t with no replacement, so "foo\nbar" becomes "foobar" and words are glued. Whether DESIGN §6 wants a space here could not be checked (DESIGN not opened).
- internal/search/search.go:126 - errBadScheme and errNoHost (search.go:21-22, returned at :203 and :205) are discarded by Do, which returns KindUnreachable. A base such as "localhost:8080" fails with no request and reports the same kind as an outage; the reason is lost.
- internal/search/search.go:180 - a negative Limit is clamped to 0 and returns an empty success. The Params doc comment says negative values are the caller's validation error, so the client silently returns zero results instead.
## Uncovered
- Base `http://127.0.0.1:<port>/searx/` (path prefix, trailing slash), query "x": the request path must be `/searx/search` with q and format set. No frozen case uses a base with a path.
- Instance answers 200 with `<html>…</html>` (no `format=json`): expected unreachable, per the search.go:158-161 branch. No frozen case covers a 2xx non-JSON body.
- Upstream result with no `engines`, response with no `unresponsive_engines`, echoed query with no bangs: the marshalled JSON must carry `"engines":[]`, `"unresponsive_engines":[]`, `"unknown_bangs":[]`, never null. TestZeroResults checks only Results; the other empty lists are unpinned.
- Content of 600 raw runes with 120 runes of `<b>…</b>` tags (480 after sanitising): content is 480 runes and truncated is false, since the cap counts sanitised text. Content `&lt;b&gt;x` must stay visible as "<b>x". Neither the cap-after-sanitise order nor the escaped-tag case is pinned.
- Instance accepts TCP and never responds, with a background context: Do returns unreachable after about 30 s (client Timeout). An unroutable dial target gives unreachable after about 1 s. Neither the 1 s dial nor the 30 s whole-call bound is pinned by any frozen case.
