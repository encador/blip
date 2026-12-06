---
agent: reviewer
files: []
---

## Why

Official fully qualified SearXNG `:latest` remains default; any nonempty override (tag/digest) has the same lifecycle. Healthy matching owner/canonical URL/ref label/settings and direct `/healthz` reuse without a pull, file rewrite, mutation, or digest comparison, even when a prior M16 container was created by digest or the tag moves. Cold/stale start settings then one pull, then create by the selected ref and direct readiness; replacement (legacy dated label, changed ref/settings, stopped or actually unhealthy) pulls once before stop/remove, then provisions then creates by selected ref. Port retry must not repull. No special nerdctl flags, digest lookup, alias, tag commands or cache cleanup; down unchanged, then up refreshes even if cached. Pull failure/cancellation is exit 4 `pull_failed`, no stdout or destruction; nil pull from a canceled caller is rejected before stop/create; cleanup is only detached bounded operation. Preserve ownership/state rejections, direct readiness/no redirects, stale-state cleanup, schema, label/state selected ref, and URL-only stdout. Composed help explains default/selected lifecycle and upgrade sequence.

Measured at candidate: exact project gate and formatter clean; 19 intended M16 red leaves now green. Readiness fixture waited 30.12s before M16's digest create and candidate successfully replaces with selected ref; M16 reuse PATH fixture's pull is denied and candidate uses only ps/inspect; M16 attempted stop after canceled pull and candidate does not. PATH cold fixture forces port retry; one pull, two ordinary creates, same ref, no digest/alias operations. Three runtime files byte-identical to pre-M16, source-only delta beyond pre-M16 is latest/comments/post-pull guard and help. Real isolated migration and down/up verified separately by runner, not part of this static review.

## Do

Review `333d8eb0a2627af30d5694161e9e1ed381f40539..29166db380d4fce1dba99fbeb3035ec501167719` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0382-68iku2ie/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/runtime/runtime.go` - source at review head
- `internal/runtime/nerdctl.go` - source at review head
- `internal/runtime/fake.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
