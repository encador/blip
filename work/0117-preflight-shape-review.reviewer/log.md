---
status: done
---
## State
Range: c48458a2f6ec26c6231b8af1c2d8d60958a256d7..bd2e96c90681849d7429c2cd4c255bb919b2a628
Blocked: -
## Work
- read: /tmp/0117/diff.patch
- read: work/0117-preflight-shape-review.reviewer/job.md
- read: internal/search/instance.go (whole file)
- read: internal/search/search.go (whole file)
- read: internal/cli/doctor_test.go (lines 1-1329, plus grep matches and the wrong-shape case 1521-1532; lines 1330-1542 not read)
## Findings
- internal/search/instance.go:278 - the step decodes into []json.RawMessage, but search.Do decodes the same value into []rawResult (search.go, Do). Entry-level type errors pass Preflight and fail Do: {"results":[1,"x"]} or {"results":[{"title":5}]} gives Preflight nil, Do KindUnreachable. The doc's "never inspects entries" is a stated scope, but this is not search.Do's step, so the M2 decode is not matched.
- internal/search/instance.go:239-240 - the doc says Preflight "reuses search.Do's two results steps"; the second is a separate decode into a different type, not reuse, so the claim overstates the match.
## Uncovered
- Preflight 200 body {"results":[1,"x"]} with `doctor --probe --url <fake>` and a healthy /config: Preflight returns nil and probes run; exit 0, each enabled engine ok:true results:2, while search.Do returns KindUnreachable on the same body. No named test pins an entry-level shape.
- Preflight 200 body {"results":[],"unresponsive_engines":5} with `--probe`: Preflight returns nil (Do's top-level rawEnvelope decode is not mirrored); each Probe's struct decode fails, so every enabled engine entry is ok:false with error "search: unusable /search response: ...", while search.Do rejects the body as unreachable.
- Preflight 200 body {"results":5} with `--probe` and /config answering 404: both fail. The named tests pin each alone; the problem set when both fail is not pinned. The recording must still show no per-engine probe requests.
