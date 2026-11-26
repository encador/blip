---
agent: reviewer
files: []
---

# 0117 — review the preflight results-shape guard (job 0091)

Architect job 0091 (`work/0091-m5-doctor.architect/`), the follow-on
fix of the accepted task 3: the contract line (DESIGN §8, the
ddd9c68 pin) says the preflight owns body usability under **M2's
`results`-key rules** — the key probe (`resultsValue`: present,
non-null, exact lowercase spelling) **and** the unmarshal of the raw
value into the results list (`search.Do`'s step). The shipped
`search.Preflight` did only the probe; this patch adds the missing
unmarshal step in `Preflight` alone.

## Do

Read the patch at `/tmp/0117/diff.patch` (range
`c48458a2f6ec26c6231b8af1c2d8d60958a256d7..bd2e96c90681849d7429c2cd4c255bb919b2a628`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The frozen contract (internal/cli/doctor_test.go, the pins the patch
must keep green and the one it must turn green):

- `TestDoctorProbePreflightWrongShapeResults` — preflight 200 with
  body `{"results":5}` → problems `[{code:"search.unavailable"}]`,
  `engines: []`, exit 5, no per-engine probe requests. Red before
  the patch, green after.
- Its neighbours `TestDoctorProbePreflightForbidden` (403 →
  `settings.formats`), `TestDoctorProbePreflightServerError` (500 →
  `search.unavailable`), `TestDoctorProbePreflightUnusableBody`
  (200, no results key → `search.unavailable`) — all must stay green.
- The M2 pins in `internal/search/search_test.go` — `search.Do` is
  frozen as-is; the patch must not touch it.

Measured library facts (encoding/json, measured on this machine):
`json.Unmarshal` of the raw value `5` into `[]json.RawMessage` fails
(`cannot unmarshal number into …`), while `[]`, `[1,2,"x"]` and
`[["nested"]]` all unmarshal cleanly — so the new step rejects
exactly the non-list shapes and never inspects entries, as the doc
comment claims. `resultsValue` (unchanged, `internal/search/
search.go`) already rejects a missing or null key and the
case-insensitive `Results` spelling.

Judge in particular: the unmarshal step's placement and error kind
against `search.Do`'s own results decode (the M2 idiom the contract
names); that the patch's blast radius is `Preflight` alone —
`search.Do`, `Config`, `Probe`, `Healthz` and every constant
untouched; and the doc comment's honesty after the change.

## Read

- `/tmp/0117/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- internal/cli/doctor_test.go - the contract
- `internal/search/search.go` — `resultsValue` and `search.Do`'s
  results decode, the M2 steps the preflight must match and not
  disturb.

## Done when

- Every finding carries its evidence, and each uncovered case is a
  composition a real input can reach.
- The report names what you checked, not only what you found.

## Stop if

- The patch's range or files do not match the job above → name the
  mismatch, review nothing.
