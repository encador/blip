---
status: working
---
## State
Base: b851ff5e5654565dd0fc1de661108eeb0a2e3d86
Done: all five pins transcribed in internal/runtime/nerdctl_test.go (cases 8-12); file compiles, `gofmt -l .` empty, full freeze gate run; pins 3-5 green, pin 1 red for its intended reason (all three subtests), pin 2 green where the job demands red - see Blocked.
Blocked: Pin 2 (case 9, "non-allocation-shaped create failure -> exactly one invocation") cannot be red with a measured name-clash stderr. Measured on real nerdctl 2.4.2 (name clash on the exact blip create argv): exit 1, stderr `level=fatal msg="name-store error\nname \"blip-searxng-1000\" is already used by ID \"628b70cfa082...\""` - no "bind:", "address already in use" or "port allocation" phrase, so `allocationShaped` is already false and the current backend makes exactly ONE invocation: the pin passes. The job's premise ("any stderr containing 'bind:' triggers the retry, so e.g. a name clash runs twice") does not hold for a name-clash stderr; I found no measured nerdctl 2.4.2 create failure that is name-clash-shaped and contains "bind:" (mkdir/stat/mount-source failures measured: `failed to mkdir "/proc/1/nonexistent/x.yml": mkdir /proc/1/nonexistent: no such file or directory`, `failed to stat "/tmp/blip-settings.yml/sub": ... not a directory`, `failed to stat "/root/.bashrc": ... permission denied` - none carries "bind:"). Inventing a "bind:"-bearing name-clash stderr would put an unmeasured fact in the fixture, so the case is transcribed exactly as its case line specifies and reported green, not red.
## Work
- read: work/0133-m6-nerdctl-review-pins.drafter/job.md
- read: work/0133-m6-nerdctl-review-pins.drafter/log.md (template)
- read: internal/runtime/nerdctl_test.go (harness + cases 1-7)
- read: internal/runtime/nerdctl.go (allocationShaped, Inspect NotFound, Create/Pull)
- read: internal/runtime/docker.go (NotFound parity: statusError 404, not in this backends' path here)
- read: internal/runtime/runtime.go lines 40-120 (Container, Spec, NotFound, Detect)
- read: work/0132-m6-nerdctl-review.reviewer/log.md (findings + uncovered list)
- changed: internal/runtime/nerdctl_test.go - header note for cases 8-12, plus five new tests appended after Case 7:
  - Case 8 `TestNerdctlStartStopRemoveNotFound`: table over start/stop/rm; fake exits 1 with `level=fatal msg="1 errors:\nno such container: cid"`; asserts `errors.Is(err, runtime.NotFound)` per op.
  - Case 9 `TestNerdctlCreateNonAllocationFailure`: fake create exits 1 with the measured name-clash stderr; asserts non-nil error carrying that stderr and exactly one recorded invocation.
  - Case 10 `TestNerdctlCreatePinnedPort`: spec.HostPort=9001; (a) argv carries `-p 127.0.0.1:9001:8080`, id from stdout, plus assertCreateArgv; (b) allocation-shaped first failure -> exactly 2 invocations, both pinned to 127.0.0.1:9001:8080, id = second step's "newid".
  - Case 11 `TestNerdctlInspectStopped`: measured stopped-container docker JSON (`State.Running:false`, `NetworkSettings.Ports:{}`) -> nil error, Running false, HostPort 0.
  - Case 12 `TestNerdctlPullNilProgress`: nil writer with manifest-unknown exit 1 -> error carrying stderr, argv [pull <ref>]; nil writer success -> nil error.
- ran (real nerdctl 2.4.2, /usr/local/bin/nerdctl, read-only measurement + temp containers removed):
  `nerdctl start|stop -t 5|rm nosuchid123` -> exit 1, stderr `time="..." level=fatal msg="1 errors:\nno such container: nosuchid123"` (pin 1 fixture fact confirmed)
  `nerdctl create --name blip-searxng-1000 -p 127.0.0.1:9401:8080 -v /tmp/blip-settings.yml:/etc/searxng/settings.yml:ro alpine:latest sleep 100` twice -> second exit 1 with `level=fatal msg="name-store error\nname \"blip-searxng-1000\" is already used by ID \"628b70cfa082...\""` (pin 2 fixture fact; note: measured wording is "is already used by ID", not the job's quoted docker wording "is already in use")
  stopped container `inspect --format '{{json .}}'` -> `"State":{"Status":"","Running":false,...}`, `"NetworkSettings":{"Ports":{},...}` (pin 4 fixture fact)
  `nerdctl pull searxng/searxng:no-such-tag-xyz` -> exit 1, `level=fatal msg="failed to resolve image: ...: not found"` (pin 5 keeps the file's case-1 manifest-unknown text, which is the case line's shape)
  port conflict measured at run, not create: `bind for 127.0.0.1:9402 failed: port is already allocated` (case 3's scripted "bind: address already in use" remains the frozen fixture)
- ran: `go test ./internal/runtime/ -count=1 -run 'TestNerdctl(StartStopRemoveNotFound|CreateNonAllocationFailure|CreatePinnedPort|InspectStopped|PullNilProgress)' -v` -> pin 1 FAIL (start/stop/rm each: `runtime: nerdctl start cid: exit status 1: ... no such container: cid`, NotFound not wrapped); pin 2 PASS; pin 3 PASS (both subtests); pin 4 PASS; pin 5 PASS (both subtests)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build ok, vet ok, gofmt clean, all packages ok except internal/runtime; the only failure in internal/runtime is TestNerdctlStartStopRemoveNotFound (start, stop, rm). Pin 2 is green against current code (see Blocked).
- not run: any git command (per the job).
