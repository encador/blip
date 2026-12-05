---
status: done
---
## State
Range: d9513baee62bbde78ecabd4f7982e1ac5cc3c3d3..0ac8c1890f40d786ad8fa98c186cd88ef1769815
Blocked: -
## Work
- read: work/0375-review-native-digest-dedup.reviewer/job.md
- read: /tmp/pi-reviewer-0375-op5vs7d5/diff.patch
- read: work/0375-review-native-digest-dedup.reviewer/log.md
- read: internal/runtime/nerdctl.go lines 1-260 (ResolveDigest at review head, lines 163-200; the rest of the file is outside the patch)
- read: internal/runtime/nerdctl_test.go (whole file; no ResolveDigest case in it)
- read: internal/instance/instance_test.go lines 1-1419 and 5250-5400 (TestUpDefaultHealthyReusesAfterOneRefresh, incl. the "duplicate identical target lines" row); lines 1420-5249 and 5401-6108 not read; grep for ResolveDigest|different repository|mixed|duplicate in this file returned only the lines above
- limitation: the caller of ResolveDigest (internal/instance flow) is not in the read list. The claim that an empty answer "fails caller validation" and that the new multi-digest error is classified correctly by the caller is unjudged.
- limitation: the rest of the repo's test files for the instance flow were not read; any mixed-digest refresh case there is not seen. The job names the mixed-digest failure as runner-verified; I have no file evidence for it.
- limitation: the go.mod toolchain version (the `slices` import needs Go 1.21+) is not in the read list; the job states the gate is green, so not judged.
## Findings
- none
## Uncovered
- Refresh of `repo:latest` where the native target lookup answers `sha256:A\nsha256:B` (two distinct digests): expect non-zero exit, no stop/remove/create calls, no tag or verify call. Named tests cover only the agreeing duplicate row.
- ResolveDigest answer `sha256:A \r\n\r\nsha256:A\r\n` (CRLF, trailing spaces, blank row between agreeing rows): expect `sha256:A` and no error. No named test pins whitespace or blank-row tolerance.
- Refresh where the native lookup answers only blank rows (`""` or `"\n\n"`): ResolveDigest returns "" with nil error, so the flow must fail caller validation with zero create/stop/remove. No named test pins this path.
- ResolveDigest answer `<no value>\nsha256:A` (one malformed row, one valid): expect an error, not `sha256:A`. Mixed malformed/valid rows are not tested.
- ResolveDigest with `image inspect` exit 1 and stderr `no such image`: expect an error carrying that stderr. nerdctl_test.go has no ResolveDigest case at all.
