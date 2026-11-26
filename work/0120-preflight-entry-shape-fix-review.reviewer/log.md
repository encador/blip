---
status: done
---
## State
Range: f7d9bbea4f7bf5fd5032662381bc31e0df0976b9..1577c300e4360f5a75d9f338e8b558c82dd41118
Blocked: -
## Work
- read: work/0120-preflight-entry-shape-fix-review.reviewer/job.md
- read: /tmp/0120/diff.patch
- read: work/0120-preflight-entry-shape-fix-review.reviewer/log.md (scaffold)
- read: internal/search/instance.go (lines 200-310; Preflight and the Probe decode it is compared with)
- read: internal/search/search.go (whole file: Do, rawEnvelope, rawResult, resultsValue, usableResults)
- read: work/0117-preflight-shape-review.reviewer/log.md
- read: internal/cli/doctor_test.go (lines 1-1329 and 1515-1574; the wrong-shape pins and the 0105/0109 fixtures they reuse; 1330-1514 not read, not needed for the entry-shape judgement)
- Checked: patch touches only internal/search/instance.go, only Preflight's body and doc comment; search.Do untouched. The new target []rawResult is the same type and the same json.Unmarshal call on the same resultsRaw as search.Do (search.go, Do), placed after resultsValue, same KindUnreachable mapping; the decoded list is discarded. Doc claims at instance.go:239-245 about the results steps are true. Not run: no shell.
## Findings
- internal/search/instance.go:238 - the header says "a 2xx body unusable as a search response is KindUnreachable", but search.Do also rejects a body whose top-level decode into rawEnvelope fails (search.go, Do: `json.Unmarshal(body, &raw)`), e.g. {"results":[],"unresponsive_engines":5} or {"results":[],"query":5}. Preflight accepts those, so the general claim is false and doctor --probe runs the probes, each failing in Probe's decode (instance.go:213-216). The results-step scope at 239-245 is accurate; only the general sentence overstates.
## Uncovered
- Preflight 200 body {"results":[{"title":5}]} (object entry, mistyped field), with healthy /config and `doctor --probe --url <fake>`: exit 5, problems exactly [search.unavailable], engines [] present, version/limiter/public_instance present, zero per-engine probe requests. search.Do rejects the same body via []rawResult; the pins cover only the non-object entry [1,"x"].
- Preflight 200 body {"results":[null,{"title":"t","url":"u"}]} with `doctor --probe --url <fake>`: exit 0, both enabled engines ok:true results:2. A null entry decodes into a zero rawResult in both preflight and search.Do, so the preflight must not reject it; no pin covers null entries.
- Preflight 200 body {"results":[{"title":"t","url":"u","template":5}]} with `doctor --probe --url <fake>`: exit 0, both enabled engines ok:true results:1. An unknown per-entry key of any JSON type must not fail the decode (rawResult drops it); a stricter decode would break this; no pin covers it.
- Preflight 200 body {"results":[],"unresponsive_engines":5} with `doctor --probe --url <fake>`: search.Do treats this body as unusable (rawEnvelope decode), so the parity the patch aims at would give exit 5, problems [search.unavailable], no probes. Today the preflight accepts it and each enabled engine reports ok:false with "search: unusable /search response" (instance.go Probe). No named test pins this.
