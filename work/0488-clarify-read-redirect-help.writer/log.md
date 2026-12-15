---
status: done
---
## State
Base: 784120e56bb24d81257f8b778855b7edcfd590b4
Done: Rewrote the read redirect/credential help paragraph in internal/cli/help.go; task check passes.
Blocked: -
## Work
- read: work/0488-clarify-read-redirect-help.writer/job.md - task instructions.
- read: work/0488-clarify-read-redirect-help.writer/log.md - existing log.
- read: internal/cli/help.go - target help sections.
- read: internal/read/fetch.go - redirect, error-code, Referer, userinfo and credential behavior context.
- read: internal/cli/read_test.go - frozen help and behavior assertions context.
- read: internal/cli/cli_test.go - helpFactCase whitespace normalization and matching, beyond the job's Read list to verify the frozen help assertions.
- changed: internal/cli/help.go - replaced the read redirect/credential paragraph to drop the no-silent-destination-change claim and accurately state redirect_blocked vs blocked_target vs http_error classifications, conditional target naming, same-origin userinfo-free Referer, URL/diagnostic userinfo omission, and credential scope/plain-HTTP wording while preserving cross-site, hop budget, address-guard, TLS and final_url facts.
- ran: task check -> build, vet, formatter check and uncached tests passed for all packages.
