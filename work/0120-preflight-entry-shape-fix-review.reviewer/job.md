---
agent: reviewer
files: []
---

# 0120 — review the preflight entry-shape fix (job 0091)

Architect job 0091 (`work/0091-m5-doctor.architect/`), the fix round
of the follow-on to task 3. Review 0117 of the first guard (bd2e96c)
found that the preflight's unmarshal decoded into
`[]json.RawMessage` while the contract line (DESIGN §8, the ddd9c68
pin) names `search.Do`'s step — the `[]rawResult` results decode —
so a body whose entries no search result can be
(`{"results":[1,"x"]}`) passed the preflight while `search.Do`
rejected it. This patch implements the adjudicated fix: the
unmarshal target becomes `[]rawResult`, the same type and step
`search.Do` uses, with the failure kind and placement unchanged, and
the comments rewritten to be true.

## Do

Read the patch at `/tmp/0120/diff.patch` (range
`f7d9bbea4f7bf5fd5032662381bc31e0df0976b9..1577c300e4360f5a75d9f338e8b558c82dd41118`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The frozen contract (internal/cli/doctor_test.go, the pins the patch
must keep green):

- `TestDoctorProbePreflightWrongShapeEntries` — preflight 200 with
  body `{"results":[1,"x"]}` → problems `[{code:"search.unavailable"}]`,
  `engines: []`, exit 5, no per-engine probe requests. Red before
  this patch, green after — the patch's reason to exist.
- `TestDoctorProbePreflightWrongShapeResults` — `{"results":5}` →
  likewise; green before and after.
- The neighbours `TestDoctorProbePreflightForbidden` (403),
  `TestDoctorProbePreflightServerError` (500),
  `TestDoctorProbePreflightUnusableBody` (no results key) — green
  before and after.
- The M2 pins in `internal/search/search_test.go` — `search.Do` is
  frozen as-is; the patch must not touch it.

Measured library facts (encoding/json, measured on this machine):
the raw value `5` fails the `[]rawResult` unmarshal
(`cannot unmarshal number …`), and so does the list `[1,"x"]`
(number and string entries cannot decode into the `rawResult`
struct); a real-shaped entry list decodes cleanly. `resultsValue`
(unchanged) already rejects a missing or null key and the
case-insensitive `Results` spelling. `rawResult`
(`internal/search/search.go`) drops unknown keys, so extra
per-entry keys never fail the decode.

Judge in particular: that the preflight's decode now mirrors
`search.Do`'s results decode exactly (same type, same error kind,
same placement after the `resultsValue` probe) while the decoded
list is discarded — no cap, no sanitise, no reuse; that the blast
radius is `Preflight`'s body and comments alone; and that the
comments' claims are true after the change.

## Read

- `/tmp/0120/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- internal/cli/doctor_test.go - the contract
- `internal/search/search.go` — `search.Do`'s results decode and
  `rawResult`, the step the preflight now mirrors; `resultsValue`,
  unchanged.
- `work/0117-preflight-shape-review.reviewer/log.md` — the finding
  this patch implements.

## Done when

- Every finding carries its evidence, and each uncovered case is a
  composition a real input can reach.
- The report names what you checked, not only what you found.

## Stop if

- The patch's range or files do not match the job above → name the
  mismatch, review nothing.
