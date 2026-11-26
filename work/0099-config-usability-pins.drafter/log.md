---
status: done
---
## State
Base: 573f91da86ea1d636e6b5a31e142b68c707f3aa3
Done: All four review-0098 cases measured through the real pipeline, then
  written as table entries appended to `TestConfigUsabilityErrors`; no
  existing case touched; all four pins green; full gate green
  (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`,
  gofmt empty, every package ok).
Blocked: -
## Work
- read: work/0099-config-usability-pins.drafter/job.md
- read: work/0099-config-usability-pins.drafter/log.md
- read: work/0098-config-usability-review.reviewer/log.md
- read: internal/search/instance.go (Config, usableEngines, rawInstanceConfig, InstanceConfig)
- read: internal/search/search_test.go (TestConfigUsabilityErrors/Decode region 900-1050,
  TestWhitespaceAroundNullResultsIsUnreachable, onlyRequest, TestConfigErrors/Asleep)
- read: work/0096-config-usability-tests.drafter/log.md
- read: /home/pi.guest/dev/blip/go.mod (module path + deps, for the scratch copy)
- read: internal/testutil/testutil.go (header, Request, Start/Respond/Requests signatures)
- changed: internal/search/search_test.go - appended four entries to the
  `TestConfigUsabilityErrors` table (insertion only, the two 0096 entries
  untouched): case-variant `{"Engines":[...]}`, scalars + `"engines":null`,
  whitespace-padded null, top-level `null`; each asserts error non-nil +
  `onlyRequest(t, s, "/config")`, hand-written JSON body, no ConfigBody.
- ran: scratch module /tmp/0099 (repo go.mod/go.sum + internal/{build,egress,search,testutil}
  copied wholesale, module path unchanged) -> `go build ./...` OK
- ran: `go test ./internal/search -run TestMeasureReview0098Cases -v -count=1` in
  /tmp/0099 (real search.Config + real egress client + testutil httptest) ->
  all four error, one `/config` request each (facts below; log at /tmp/0099/measure.log)
- ran: `gofmt -l internal/search/search_test.go` -> empty
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` ->
  all silent/clean, `internal/search ok 1.543s`, cli/config/egress/read/state ok
- ran: `go test ./internal/search -run TestConfigUsability -v -count=1` ->
  6/6 error subtests PASS, 2/2 decode subtests PASS

## Measured facts (scratch /tmp/0099, real pipeline: search.Config + real egress client + httptest)

Body served at 200 with `Content-Type: application/json`; one request recorded to
`/config` in every run; `cfg` nil in every run:

1. `{"Engines":[{"name":"brave","enabled":true}]}` ->
   `err="search: /config carries no engines key as a non-null array"`, requests=[/config].
2. `{"version":"2024.11.1+5f1c2d9","limiter":{"enabled":true},"public_instance":true,"engines":null}` ->
   `err="search: /config carries no engines key as a non-null array"`, requests=[/config]
   (present scalars do not rescue the null key).
3. `{"engines":` + newline + ` null ` with the closing `}` ->
   `err="search: /config carries no engines key as a non-null array"`, requests=[/config].
4. `null` (whole body) -> `err="search: /config carries no engines key as a non-null array"`,
   requests=[/config]; not a zero-value success.

No Stop condition: every case errors today, as the job requires.

## Pins

`internal/search/search_test.go`, `TestConfigUsabilityErrors` table, appended in the
0096 idiom (name + handler, hand-written body, error + `onlyRequest`):

- `config 200 {"Engines": [{"name":"brave","enabled":true}]}` — case-variant key, raw-object probe guard.
- `config 200 scalars present, {"engines": null}` — scalars must not rescue null engines.
- `config 200 {"engines": whitespace-padded null}` — usableEngines trim (mirror of the Do results case).
- `config 200 top-level null` — null body is an absent key, not a zero-value success.

Discarded per the job (not transcribed): the fifth reviewer case (302 to a same-server
path), already covered by `TestInstanceSurface302`.
