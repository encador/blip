---
status: done
---
## State
Base: 53208b93f9b7a21a597caac33d7f3155d7761e7e
Done: Task 2 pins added: provisioning/precedence, invalid input/redaction/no mutation, reuse/mismatch/refresh/clear, managed search and doctor source reporting and independent drift refusals, plus the record field round trip. Formatted; baseline reds measured; a throwaway reference implementation in /tmp/0416/blip makes every new test green.
Blocked: -
## Work
- read: work/0417-managed-search-proxy-pins.writer/job.md - the frozen job file
- read: work/0413-managed-proxies-and-doctor.architect/job.md - Task 2 is the contract being pinned (the rest was read for context only)
- read: internal/cli/instance.go - existing up/down flag surface, help branch and routing, so the new pins exercise the real CLI
- read: internal/cli/instance_test.go - existing fake-runtime/healthz fixtures and helpers the new cases reuse
- read: internal/cli/cli_test.go - runCLI/runHelp and composed-help idioms
- read: internal/cli/search_test.go - isolate helper, managed-search fixture idiom and canned responses
- read: internal/cli/doctor_test.go - doctor payload/probe fixtures and existing drift cases
- read: internal/cli/doctor.go - managed validation and the existing instance-record payload path
- read: internal/cli/search.go - managed validation before HTTP
- read: internal/cli/cli.go - top-level flag parse order and help-vs-error routing
- read: internal/cli/help.go - the merged instance section the proxy help facts extend
- read: internal/instance/instance.go - cold start, settings generation, record write and structural validation being pinned
- read: internal/instance/instance_test.go - internal fake/runtime and settings fixtures; read to ensure the CLI cases use the same pipeline
- read: internal/state/state.go - the record shape and Save path the field round-trip pin uses
- read: internal/state/state_test.go - existing record round-trip/mode idioms
- read: internal/runtime/runtime.go - Spec bind/env shape asserted by the create spec
- read: internal/runtime/fake.go - fake call log, Publish and Env seams
- read: internal/testutil/testutil.go - loopback SearXNG fixture API
- read: internal/egress/site.go - confirmed ambient proxy env is not consulted, so the ambient-variable control is honest
- changed: internal/cli/instance_test.go - added Task 2 provisioning, precedence, invalid-input/redaction, reuse, mismatch, refresh/clear, status-escaping, down-surface and help pins, plus the shared proxy fixture/readback helpers
- changed: internal/cli/search_test.go - added managed search with an absent recorded pool and differing search environment
- changed: internal/cli/doctor_test.go - added offline/online recorded-source reporting and independent settings/digest/record drift refusals before HTTP
- changed: internal/state/state_test.go - added the proxy_file/proxy_url Save/Load round trip and no-proxy omission pin
- ran: gofmt -l internal/cli/instance_test.go internal/cli/search_test.go internal/cli/doctor_test.go internal/state/state_test.go -> no output
- ran: go vet ./internal/cli ./internal/state -> pass
- ran: go test ./internal/cli ./internal/state -run 'TestInstanceProxy|TestInstanceDownProxySurface|TestManagedSearchIgnoresProxySourceAfterInstall|TestDoctorReportsRecordedProxySource|TestManagedProxyDriftRefusedBeforeHTTP|TestSavePreservesProxySource|TestSaveNoProxyOmitsSourceFields' -count=1 on the base -> expected reds only: new success/state pins fail at unknown flag --proxy/--proxies or an ignored proxy environment, and TestSavePreservesProxySource fails because the base record drops the fields. Controls green: no-input/ambient provisioning, blank-environment precedence, TestInstanceDownProxySurface, and TestSaveNoProxyOmitsSourceFields.
- ran: go test ./... -count=1 on the base -> every existing package/test green; only the new Task 2 feature pins fail, so the reds are missing behaviour, not fixture or compile errors.
- ran: cd /tmp/0416/blip && go test ./internal/cli ./internal/state -run 'TestInstanceProxy|TestInstanceDownProxySurface|TestManagedSearchIgnoresProxySourceAfterInstall|TestDoctorReportsRecordedProxySource|TestManagedProxyDriftRefusedBeforeHTTP|TestSavePreservesProxySource|TestSaveNoProxyOmitsSourceFields' -count=1 -> ok. /tmp/0416/blip is a throwaway copy with a minimal reference implementation used only to verify the fixtures are satisfiable; the repository source was not edited.
- ran: task check on the base -> build, vet and formatter stages clean; the test stage fails only on the intended reds above (exit 201 from the task wrapper).
