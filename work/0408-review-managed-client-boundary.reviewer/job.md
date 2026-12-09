---
agent: reviewer
files: []
---

## Why

Search and doctor must verify managed state read-only before HTTP, without locking or sending a readiness request of their own. Valid non-default images are accepted when the record matches the label. Reuse `up`'s structural decision order without changing its diagnostics, readiness, creation or reuse. No record plus a positively found current-user label is invalid; missing runtime or unsuccessful label lookup with no record still means `no_url` (4). A malformed/non-regular record is invalid; missing runtime or a failed backend query with a readable record is unverified (4), never an HTTP fallback. Preserve `up`'s `adopt_refused` vs the clients' `state_mismatch`/`state.invalid` (5).

Keep search's one stderr JSON error and empty stdout on refusal. Doctor's managed refusals stay in its stdout envelope, `ok:false`, `reachable:false`, one problem (`state.invalid` with the same reason/reset hint, or `runtime.unavailable`), usable record and URL/source retained, no probe or stderr diagnosis. Usage errors still precede verification. `--url` > `BLIP_SEARXNG_URL` > `SEARXNG_URL` > managed state; any explicit URL, even equal to the record, remains user-managed with no runtime/settings check, no local mutation and no gate from doctor's existing file-only diagnostic. `read` is independent. Composed help routing and section byte embedding must hold.

Measured on the committed candidate: literal gate green, no vet/formatter output; fixture non-default image gives `/search`, `/healthz`, or `/healthz` then `/config` and three `/search` calls under probe, without extra readiness. For stopped and other invalid fixtures that would otherwise answer, no HTTP. Built help with an empty PATH embeds the exact command sections. The rootless approved live scenario passed including cold/reuse/refusal/down/recreate, anonymous-volume cleanup, and same-binary final teardown. Judge the patch and acceptance coverage; no live runtime actions in review.

## Do

Review `6fb50946a9671aa62644f7ac1c727b9aab864cf3..c3e5ec259e136f40d8c11018740e4f58ab046d28` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0408-ciso555a/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/doctor.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/config/config.go` - source at review head
- `internal/instance/instance.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/config_test.go` - source at review head
- `internal/cli/doctor_test.go` - source at review head
- `internal/cli/instance_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/config/config_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
