---
status: done
---
## State
Range: 541a18fb68c1185ef3df04ee59c939e29c000542..907d76737a0e5b07eed4d824fb1cba0046683fc6
Blocked: -
## Work
- read: work/0122-preflight-doc-scope-review.reviewer/job.md
- read: /tmp/0122/diff.patch (one hunk, instance.go @@ -235,14 +235,18 @@; 8 comment lines removed, 12 added, no code line)
- read: internal/search/instance.go (whole file; Preflight, instanceURL, instanceGet, resultsValue call sites)
- read: internal/search/search.go (whole file; Do, rawEnvelope, rawResult, resultsValue, usableResults)
- read: work/0120-preflight-entry-shape-fix-review.reviewer/log.md (background finding only)
- read: work/0122-preflight-doc-scope-review.reviewer/log.md (scaffold)
- Not opened: DESIGN.md §8 and DECISIONS ddd9c68, named by the job but excluded by the addendum; the judgement below uses only the code and comment, which the job's checks are measured against.
- Checked: the patch is comment-only (every +/- line is a `//` line; hunk counts 14→18 consistent with 8 removed, 12 added). Comment claims verified against code: 403→KindFormatRefused; other non-2xx and 3xx (CheckRedirect returns ErrUseLastResponse) →KindHTTPError; bad base URL, transport error →KindUnreachable; resultsValue rejects non-object, missing lowercase `results`, null/empty (usableResults); []rawResult unmarshal rejects {"results":5} and {"results":[1,"x"]}; Do's rawEnvelope decode (Query string, UnresponsiveEngines [][]string) is not in Preflight, so {"results":[],"query":5} and {"results":[],"unresponsive_engines":5} pass Preflight as the comment says; Preflight never reads unresponsive_engines and discards the decoded list. Not run: no shell.
## Findings
- none
## Uncovered
- none
