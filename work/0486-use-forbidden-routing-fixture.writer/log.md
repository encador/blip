---
status: done
---
## State
Base: 8f8b1eb93999b380fcba3f9263789a0d4ad0b4bc
Done: Corrected only the obsolete /blocked fixture Location in TestReadPoolEntryRoutingFields to a genuinely forbidden non-HTTP(S) target; focused test and task check pass.
Blocked: -
## Work
- read: work/0486-use-forbidden-routing-fixture.writer/job.md - task instructions
- read: internal/cli/read_test.go - TestReadPoolEntryRoutingFields and TestReadProxyForbiddenRedirect non-HTTP Location idiom
- changed: internal/cli/read_test.go - changed /blocked fixture Location from http://192.0.2.9:80/elsewhere to ftp://192.0.2.9/x so the hop is genuinely forbidden while assertions stay unchanged
- ran: go test ./internal/cli -run '^TestReadPoolEntryRoutingFields$' -count=1 -v -> PASS
- ran: task check -> PASS (go build, go test ./... -count=1; internal/cli 5.221s, egress 0.812s, read 1.483s, search 1.071s)
