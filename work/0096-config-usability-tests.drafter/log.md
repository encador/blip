---
status: done
---
## State
Base: 8c63239014f5f308cb6e1a44642edd550a36814d
Done: All 4 frozen cases written into internal/search/search_test.go in the
  file's idiom (`TestConfigUsabilityErrors` table of 2, `TestConfigUsabilityDecode`
  table of 2), no existing case touched; gofmt clean; 4/4 cases measured through
  the real pipeline first; cases 1+2 fail for exactly the intended reason (no
  error returned where the fix must error), cases 3+4 green; all 47 pre-existing
  top-level tests in the package green (49 defs, 49 RUN lines, the only FAIL
  lines are the two new subtests). Full `go test ./... -count=1` red only in
  `internal/search`, only on those two.
Blocked: -
## Work
- read: work/0096-config-usability-tests.drafter/job.md
- read: work/0096-config-usability-tests.drafter/log.md
- read: work/0091-m5-doctor.architect/job.md (task 1b section + phase-0 pins)
- read: internal/search/instance.go (Config, rawInstanceConfig, InstanceConfig/InstanceEngine, Probe)
- read: internal/search/search.go (rawEnvelope note, resultsValue, usableResults)
- read: internal/search/search_test.go (idiom + all 47 pre-existing cases, whole file)
- read: internal/testutil/testutil.go (Start, Respond, respondPath, Requests, ConfigBody, RespondConfig, RespondHealthz)
- read: DESIGN.md §8 config.unreadable line; DECISIONS.md 2026-11-25 entries (probe-step usability, registry, selection)
- read: /tmp/0096/probe/main.go (my own scratch probe)
- changed: internal/search/search_test.go - appended the 4 frozen /config usability
  cases after `TestConfigAsleep` (insertion only, nothing before/after altered):
  `TestConfigUsabilityErrors` (subtests `config 200 body {}`, `config 200 {"engines": null}`
  → error non-nil + exactly one `/config` request) and `TestConfigUsabilityDecode`
  (subtests `config 200 engines present, scalars absent` → nil error, Version "",
  Limiter false, PublicInstance false, 3 engines exact and in order; `config 200
  {"engines": []}` → nil error, zero engines). Bodies are hand-written literals in
  the handler, never testutil.ConfigBody.
- ran: `go run ./probe` in /tmp/0096 (scratch module: repo go.mod/go.sum + internal/build,
  internal/egress, internal/search non-test files copied; real egress client, real
  httptest server) -> measured facts below.
- ran: `gofmt -l internal/search/search_test.go` -> empty (exit 0)
- ran: `go vet ./... && go build ./...` -> clean
- ran: `go test ./internal/search/ -count=1 -v` -> only the two new usability subtests FAIL,
  exact text below; everything else PASS.
- ran: `go test ./... -count=1` -> FAIL only `github.com/encador/blip/internal/search`;
  cli, config, egress, read, state all ok.

## Measured facts (scratch /tmp/0096, real pipeline: search.Config + real egress client + httptest)

Today's `Config` (internal/search/instance.go), body served at 200 with
`Content-Type: application/json`, exactly 1 request recorded to `/config` in every run:

1. body `{}` (no engines key, no scalars):
   `err: <nil>`, `cfg.Version="" cfg.Limiter=false cfg.PublicInstance=false`,
   `cfg.Engines=[]search.InstanceEngine{} len=0 nil=false`.
   → The defect: a 2xx `{}` decodes as a clean bill, nil error. Case 1 must fail today.
2. body `{"engines": null}`:
   `err: <nil>` (Unmarshal does NOT error), `Version="" Limiter=false PublicInstance=false`,
   `Engines=[]search.InstanceEngine{} len=0 nil=false` (the `make(...,0,len(nil))` in
   Config makes it an empty non-nil slice, so null is indistinguishable from absent).
   Also measured with scalars set (`{"version":"2024.11.1+5f1c2d9","limiter":{"enabled":true},
   "public_instance":true,"engines":null}`): `err: <nil>`, scalars decoded
   (version verbatim, limiter true, public_instance true), `Engines` len 0.
   → Null engines decodes cleanly; case 2 is distinguishable from malformed JSON
   (which does error today, cf. TestConfigErrors/malformed_json), so no Stop condition.
   Case 2 must fail today.
3. body `{"engines":[{"name":"brave","enabled":true},{"name":"duckduckgo","enabled":false},
   {"name":"wikipedia","enabled":true}]}`:
   `err: <nil>`, `Version="" Limiter=false PublicInstance=false`,
   `Engines=[{brave true},{duckduckgo false},{wikipedia true}] len=3 nil=false`
   — order preserved, absent scalars zero. → Case 3 passes today; the fix must not over-reject.
4. body `{"engines": []}`:
   `err: <nil>`, all scalars zero, `Engines=[]search.InstanceEngine{} len=0 nil=false`.
   → Case 4 passes today.

Report-only measurements (NOT pinned — the case list is the contract):
- body `{"Engines": []}` (capital E): `err: <nil>`, engines len 0. Confirms
  encoding/json matches struct fields case-insensitively, so a struct-field decode
  cannot enforce the literal upstream spelling; the raw-object probe (the M2 pattern)
  is what enforces it. No pin added for the case-variant spelling.
- body `{"engines": {}}`: `err: "search: /config is not usable JSON: json: cannot
  unmarshal object into Go struct field rawInstanceConfig.engines of type
  []struct {...}"` — wrongly shaped values already error today; not in the case list,
  not pinned.

M2 precedent read, not re-measured (internal/search/search.go:104-112, 220-239):
`rawEnvelope` deliberately omits the `results` key ("encoding/json would match it
case-insensitively, and usability requires the upstream spelling"), `resultsValue`
unmarshals the body into `map[string]json.RawMessage`, looks up the literal lowercase
key `fields["results"]`, requires presence (non-nil RawMessage) and `usableResults`
rejects a value that TrimSpace-equals `null`; a wrongly shaped value is left to the
caller's unmarshal. That is exactly the shape the writer mirrors for `engines`.

## Freeze honesty

`go test ./internal/search/ -count=1 -v`, the only FAIL lines:

    --- FAIL: TestConfigUsabilityErrors (0.00s)
        --- FAIL: TestConfigUsabilityErrors/config_200_body_{} (0.00s)
            search_test.go:978: config 200 body {}: no error, want error (/config without engines as a non-null array is not usable)
        --- FAIL: TestConfigUsabilityErrors/config_200_{"engines":_null} (0.00s)
            search_test.go:978: config 200 {"engines": null}: no error, want error (/config without engines as a non-null array is not usable)

Both fail on the nil-error check — the intended reason (the fix makes Config error
here), not on any other assertion.

Green: `TestConfigUsabilityDecode/config_200_engines_present,_scalars_absent`,
`TestConfigUsabilityDecode/config_200_{"engines":_[]}`, and every pre-existing case
in the package — 47 pre-existing top-level tests (M2 search pins + the task-1
healthz/config/probe pins + the 0095 instance-surface cases), all PASS.

Case-list points found ambiguous/unsatisfiable: none. Everything the four cases
assume is in the measured output above; no assertion was relaxed, invented or
extended (in particular: no case-variant-spelling pin, no nil-vs-empty-slice pin
on case 4 — "zero engines" is asserted as len 0 only).
