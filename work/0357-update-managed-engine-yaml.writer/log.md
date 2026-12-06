---
status: done
---
## State
Base: ce8bf7d2c6e2305a94b4457fea761ef87b588f74
Done: Replaced the embedded settings' engine block with DESIGN §10's exact YAML: seven-name keep_only list (google cse, google cse images, github, stackoverflow, mdn, duckduckgo, brave) and only duckduckgo/brave `disabled: false`; all other lines preserved; acceptance gate passed.
Blocked: -
## Work
- read: work/0357-update-managed-engine-yaml.writer/job.md - task scope and acceptance.
- read: work/0357-update-managed-engine-yaml.writer/log.md - stamped base and log shape.
- read: DESIGN.md §10 - source-of-truth YAML for the managed settings.
- read: internal/instance/settings.yml - old 12-engine/pruned block with stale selection comment.
- read: internal/instance/instance_test.go (testEmbeddedSettings, TestEmbeddedSettingsKeepOnly, TestUpColdStart, TestUpSettingsLabelMismatchRecreates, TestUpSettingsCompare) - confirms the frozen bytes, depth rules, mode/idempotence expectations.
- changed: internal/instance/settings.yml - replaced the old commented keep_only/brave.images block with DESIGN §10's seven-engine keep_only and the two explicit disabled:false overrides; general/search/server/outgoing untouched.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, no gofmt output, all packages ok (internal/instance 18.483s).
