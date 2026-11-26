---
status: working
---
## State
Base: c4a99d56a6cf4cfea61eb3811df1e9777fa7d363
Done: measured every fact in the job's Do; wrote all 19 frozen cases in internal/cli/doctor_test.go (package cli_test, existing idioms); gate run (build/vet/gofmt clean, only the new file's cases fail, all pre-existing tests green); pass/fail-against-stub report below.
Blocked: -
## Work
- read: work/0102-doctor-offline-tests.drafter/job.md
- read: work/0102-doctor-offline-tests.drafter/log.md
- read: work/0091-m5-doctor.architect/job.md (task 2 section + whole file)
- read: DESIGN.md (§3.1, §4, §5, §8 — lines 93-132 and 323-417)
- read: internal/state/state.go
- read: internal/config/config.go
- read: internal/cli/cli.go (Run, runStubCommand, checkURLFlag, requireInstance, notImplemented)
- read: internal/cli/cli_test.go (runCLI, decodeErr)
- read: internal/cli/config_test.go (isolateConfigEnv, state-fixture idiom)
- read: internal/cli/search_test.go (idioms, help/stub/argument tables; lines 1-140, 483-612, 699-948)
- ran: grep '^func ' internal/cli/read_test.go -> no symbol collides with the new file's helpers
- read: internal/search/search_test.go (lines 300-330, the closed-port idiom)
- read: internal/testutil/testutil.go
- read: internal/search/instance.go (Healthz, instanceURL, instanceGet)
- read: go.mod (pflag v1.1.0, go 1.27.3)
- read: AGENTS.md (project instructions)
- changed: internal/cli/doctor_test.go - new file, package cli_test: 19 frozen offline cases, local fixture/decoder helpers at the top; nothing in internal/cli referenced.
- changed: work/0102-doctor-offline-tests.drafter/log.md - this log.
- ran: scratch copy (rsync of the tree minus work/.git) at /tmp/0102/probe; `go build ./...` -> BUILD_OK
- ran: /tmp/0102/probe probe TestStartedAtRoundTrip (8 candidates, real state.Load + encoding/json)
- ran: /tmp/0102/probe probe TestPflagStringSlice (pflag.StringSlice)
- ran: /tmp/0102/probe probe TestResolveStateFixtures (real config.Resolve, XDG_STATE_HOME per fixture)
- ran: /tmp/0102/probe probe TestHealthz (real search.Healthz + testutil fake recording)
- ran: /tmp/0102/probe probe TestPayloadBytes (encoding/json rendering of the frozen struct order)
- ran: /tmp/0102/probe probe TestFixtureLint (the exact doctor_test.go fixture builders through state.Load/config.Resolve/search.Healthz)
- ran: `go vet ./internal/cli/` -> clean; `gofmt -l .` -> empty
- ran: `go test ./internal/cli/ -count=1 -v` -> only the new TestDoctor* cases fail (list below); every pre-existing case passes
- ran: `go build ./... && go vet ./... && gofmt -l .` -> BUILD_OK, VET_OK, gofmt empty
- ran: `go test ./... -count=1` -> ok config, egress, read, search, state; FAIL internal/cli only (the new cases); no test files in build/testutil/main

## Measured facts (scratch /tmp/0102/probe, real pipeline)

### 1. started_at load→marshal round trip

Five-key file (`url, container_id, backend, version, started_at`) → `state.Load` → `json.Marshal(state.Instance)`.
Candidates and whether the fixture's `started_at` bytes reappear byte-identically:

| fixture started_at | identical | marshalled |
|---|---|---|
| `"2026-11-25T10:30:00Z"` | **true** | `"2026-11-25T10:30:00Z"` |
| `"2026-11-25T10:30:00.5Z"` | true | `"2026-11-25T10:30:00.5Z"` |
| `"2026-11-25T10:30:00.50Z"` | false | `"2026-11-25T10:30:00.5Z"` (trailing zero trimmed) |
| `"2026-11-25T10:30:00.10Z"` | false | `"2026-11-25T10:30:00.1Z"` (trailing zero trimmed) |
| `"2026-11-25T10:30:00.123456789Z"` | true | same |
| `"2026-11-25T10:30:00.000000001Z"` | true | same |
| `"2026-11-25T10:30:00+01:00"` | true | same (offset preserved) |
| `"2026-11-25T10:30:00.25+01:00"` | true | same |

Chosen: **`"2026-11-25T10:30:00Z"`** (whole seconds). Measured echo bytes for the fixture
(container_id `9f2c1ad4b7e6`, backend `docker`, version `1.0.0`):

    {"url":"http://127.0.0.1:41207","container_id":"9f2c1ad4b7e6","backend":"docker","version":"1.0.0","started_at":"2026-11-25T10:30:00Z"}

and `echoEqualsFixture=true` — the fixture bytes and the marshal are the same bytes.

### 2. pflag StringSlice

    args=["--engines" ""]          changed=true values=[]string{}                len=0 blankAfterTrim=0
    args=["--engines" " a ,, b"]   changed=true values=[]string{" a ", "", " b"} len=3 blankAfterTrim=1
    args=["--engines" "a"]         changed=true values=[]string{"a"}             len=1 blankAfterTrim=0

`--engines " a ,, b"` yields a literal `""` element, so the blank-after-trim rule is detectable.
`--engines ""` yields **zero** values (csv reads the empty string as no fields), so no blank value exists
to trim: case 15 (exit 2) additionally requires the writer to reject a changed-but-empty `--engines`
list (or parse the flag differently). The case is satisfiable; reported so the writer does not
implement only the per-value trim.

### 3. config.Resolve against the state fixtures (XDG_STATE_HOME = per-fixture dir, no env, no flag)

| fixture | state.Load | Resolve(no flag) | Resolve("http://flag.example") |
|---|---|---|---|
| `garbage` | parse error (`invalid character 'g'`) | ok=false source="" url="" | ok=true source="flag" |
| record without `url` | `records no url` error | ok=false source="" url="" | ok=true source="flag" |
| five-key, url `"not a url"` | **ok** | **ok=true source="state" url="not a url"** | ok=true source="flag" |
| five-key, url the fake | ok | ok=true source="state" url=<fake> | ok=true source="flag" |

`state.DefaultPath()` under `XDG_STATE_HOME=<dir>` prints `<dir>/blip/instance.json`
(`same=true` against the fixture path written by the test idiom).
So the "not a url" fixture resolves (source state) and doctor, not Resolve, must reject the URL;
no dial follows (`Healthz("not a url")=false`, no request recorded).

### 4. Healthz via the real client

    fake RespondHealthz(200)  -> ok=true  requests=1  request[0] path="/healthz" params=map[] ua="blip/dev"
    closed listener           -> ok=false (no recording target exists)
    fake RespondHealthz(404)  -> ok=false requests=1
    base "not a url"          -> ok=false and an untouched fake still records 0

The offline "exactly one request, to /healthz" and case 8's "zero requests recorded" are both
measurable against the fake with this wiring.

### 5. Contract-shaped payload bytes (encoding/json, frozen field order)

The offline implementation does not exist (doctor is still `runStubCommand`), so these are the
frozen struct order rendered by `encoding/json`, **not** a CLI measurement:

    healthy via --url:  {"ok":true,"url":"<fake>","source":"flag","reachable":true,"instance":null,"problems":[]}
    instance echo:      {"url":"<fake>","container_id":"9f2c1ad4b7e6","backend":"docker","version":"1.0.0","started_at":"2026-11-25T10:30:00Z"}
    healthy via state:  {"ok":true,"url":"<fake>","source":"state","reachable":true,"instance":{…the five keys…},"problems":[]}
    state problem, no config: {"ok":false,"url":null,"source":null,"reachable":false,"instance":null,"problems":[{"code":"state.invalid","message":"x"}]}

The case-1 byte-exact line is built from this order plus the measured fixture URL, and it includes the
payload idiom's single trailing newline (`internal/cli/search.go` emits `"%s\n"`, and
`internal/cli/search_test.go` already pins exactly one trailing newline for a JSON payload).

## Fixture lint (every fixture through the real pipeline)

TestFixtureLint ran the exact builder used by the new file (`doctorRecord`, `writeDoctorState`) through
`state.DefaultPath`, `state.Load`, `json.Marshal`, `config.Resolve`, `search.Healthz`:

- five-key: load ok, echo == fixture bytes (`true`), resolve ok source "state" url <fake>, flag overrides to source "flag", healthz true.
- `garbage`: load error (parse), resolve ok=false, healthz false.
- no-url record: load error (`records no url`), resolve ok=false.
- `not a url`: load ok, echo == fixture bytes (`true`), resolve ok=true source "state" url "not a url", healthz false, **0 requests to the fake**.
- fake recording after the loop: 1 request, path `/healthz`, params empty, ua `blip/dev` — only the five-key state fixture's healthz reached the fake.

The fixture ids/bytes asserted by the new cases are exactly the measured ones: `9f2c1ad4b7e6`,
`docker`, `1.0.0`, `"2026-11-25T10:30:00Z"`, one `/healthz` request, zero requests for the invalid
state url.

## Case → test map

1. TestDoctorOfflineHealthyViaFlag
2. TestDoctorSourceEnv
3. TestDoctorSourceState
4. TestDoctorFlagOverridesState
5. TestDoctorNoStateFileInstanceNullNoProblem
6. TestDoctorUnusableStateFile/malformed
7. TestDoctorUnusableStateFile/no_url
8. TestDoctorStateURLNotAURL
9. TestDoctorUnreachable/closed_server, TestDoctorUnreachable/healthz_404
10. TestDoctorNothingConfiguredNoStateFile
11. TestDoctorNothingConfiguredMalformedState
12-18. TestDoctorArgumentErrors/{positional_arg, engines_without_probe, all-engines_without_probe, engines_empty, engines_blank_after_trim, bad_url, unknown_flag}
19. TestDoctorHelp

Case 5 is its own test as well as riding case 1's fixture (`instance:null` in the byte-exact line),
per the job's "keep it as its own assertion or fold into case 1" allowance.

## Freeze honesty — behaviour against today's M1 stub

`go test ./internal/cli/ -count=1 -v`: only the new cases fail (grep of `^--- FAIL` shows no
pre-existing test among them).

Behavioural cases (all fail against the stub, each for its intended reason):

| case | observed vs stub | why it fails |
|---|---|---|
| 1 | exit 2 (not_implemented) | stub writes no payload; wants exit 0 + payload |
| 2 | exit 2 (not_implemented) | same |
| 3 | exit 2 (not_implemented) | stub never echoes the state record |
| 4 | exit 2 (not_implemented) | same |
| 5 | exit 2 (not_implemented) | stub writes no payload |
| 6 | exit 4 no_url hint | stub ignores an existing-but-unusable state file; wants exit 5 + state.invalid payload |
| 7 | exit 4 no_url hint | same |
| 8 | exit 2 (not_implemented) | Resolve yields the state url, stub runs; wants state.invalid + exit 5 + zero requests |
| 9 | exit 2 (not_implemented), both subtests | stub never dials /healthz; wants exit 4 + reachable:false payload |
| 11 | exit 4 no_url hint | wants exit 5 payload with url:null, source:null, state.invalid |
| 19 | exit 0 with the global usageText | text names none of --probe/--engines/--all-engines |

Passing against the stub (these freeze rules the rewrite must keep):

| case | why it passes now |
|---|---|
| 10 | the stub keeps the shared exit-4 `no_url` hint flow: exit 4, empty stdout, no_url object naming both fixes |
| 13 | the stub's globals-only flagset has no --engines → pflag unknown flag → exit 2 invalid_flag |
| 14 | same, --all-engines unknown |
| 15 | same, --engines unknown (flagged before the empty value matters) |
| 16 | same |
| 17 | checkURLFlag is already wired in the stub → --url=garbage is invalid_flag |
| 18 | --bogus is an unknown flag for the stub's flagset |

Case 12 fails against the stub, and *not* for a flag reason: with nothing configured the stub accepts
the positional `foo` and fails resolution first, so it exits 4 with the no_url hint; the case wants the
positional rejected with exit 2 invalid_flag. Observed: exit 4, want 2.

By inspection no behavioural case (1-11, 19) can pass against the stub: the stub emits only the JSON
error object (exit 2 not_implemented / exit 4 no_url), the global usage text, or the version lines —
never doctor's payload and never a doctor-specific usage text, which is all those cases assert.

## Ambiguities / notes for the runner (none blocked)

- `--engines ""` (case 15): pflag yields zero values, so the per-value blank-after-trim rule cannot see
  it; the case is satisfiable only by also rejecting a changed-but-empty list. Case 16's blank element
  is present and detectable. Reported, not relaxed.
- Problem entries: DESIGN renders `problems:[{code, message}]`; the case list names only the code
  (`problems` is exactly `[{code:"state.invalid"}]`). The assertions check exactly one entry and its
  code, and neither require nor forbid the `message` key.
- Case 1's byte-exact line pins the single trailing newline (repo payload idiom) and the frozen field
  order; the four probe-only keys are additionally asserted absent as substrings of the emitted bytes.
- Case 8 does not pin `url`/`source`, as instructed; it asserts exit 5, one `state.invalid` problem and
  zero recorded requests. Case 9 covers both variants as subtests.
- No case runs `--probe`; task 3's flow is untouched.
