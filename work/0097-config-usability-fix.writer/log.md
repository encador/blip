---
status: done
---
## State
Base: cda94f5e309b46902046e1eeb64711d440a8198f
Done: Config now rejects a 2xx body whose `engines` key is absent or null; all four TestConfigUsability* cases and the full gate green; both comments and ConfigBody's doc fixed.
Blocked: -
## Work
- read: work/0097-config-usability-fix.writer/job.md - the contract.
- read: work/0097-config-usability-fix.writer/log.md - the stamped log.
- read: work/0091-m5-doctor.architect/job.md - task 1b section plus the M5 contract pins (as the job's `## Read` names it).
- read: internal/search/instance.go - Config, rawInstanceConfig, transportMessage, and the surrounding instance surface.
- read: internal/search/search.go - resultsValue/usableResults, the raw-object probe precedent (grep of the resultsValue region only; search.go stays untouched).
- read: internal/testutil/testutil.go - ConfigBody and its renderer, RespondConfig.
- read: internal/search/search_test.go - the four frozen TestConfigUsability* cases, TestConfigDecode/Errors/Asleep, TestInstanceSurfacePathPrefix/BadBase (read-only; nothing edited).
- changed: internal/search/instance.go - Config unmarshals the body into `map[string]json.RawMessage` first (keeping the "not usable JSON" error for undecodable bodies), looks up the literal lowercase `engines` key and rejects a missing/null value with `search: /config carries no engines key as a non-null array`, then decodes rawInstanceConfig as before; the map probe is what enforces the spelling, since encoding/json matches struct fields case-insensitively and `{"Engines": []}` would otherwise pass. Added `usableEngines` (the usableResults shape: present and not JSON null; a wrongly shaped value still fails in the caller's unmarshal) and the `bytes` import. Config's doc comment now states the engines-required rule; transportMessage's comment no longer claims an exception for non-ctx transport errors — the egress client's own total budget expiry meets errors.Is(context.DeadlineExceeded) and renders as `context deadline exceeded`, which is correct because the budget is a deadline. No check was added to Probe and its logic is untouched.
- changed: internal/testutil/testutil.go - ConfigBody's doc comment replaced: it described the renderer as a stub, now it names what it emits (version, the upstream limiter object with `enabled`, public_instance, the engine list) and the top-level/per-engine extras the client must drop. Comment only, no behaviour change.
- ran: go test ./internal/search -run 'TestConfigUsability' -count=1 (before the change) -> FAIL, both TestConfigUsabilityErrors cases: "no error, want error (/config without engines as a non-null array is not usable)" — the pinned failure, as the job states.
- ran: go test ./internal/search -run 'TestConfigUsability' -count=1 -v (after the change) -> all four cases PASS (config 200 body {}, config 200 {"engines": null}, engines present with scalars absent, {"engines": []}).
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean: build and vet silent, gofmt -l printed nothing, every package ok (internal/cli, config, egress, read, search, state), so the 21 task-1 pins and the M2 pins are green untouched.
- note: the `{"Engines": []}` rule is enforced by construction — encoding/json unmarshals object keys into a map literally, so `fields["engines"]` is absent for `{"Engines": …}` and Config errors; it is not a frozen case, so no test measures it. No git run, no file outside `files:` touched.
