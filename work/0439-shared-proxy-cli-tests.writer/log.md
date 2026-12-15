---
status: done
---
## State
Base: ee95200c15c9e9006589497bfe80ffae76224010
Done: Migrated the CLI proxy isolation and read routing/help pins to BLIP_PROXIES/BLIP_PROXY, extended the read SOCKS table, added bounded search proxy pins, and froze the composed-help shared-definition facts. Only the three named test files changed; the old app shows the intended red baseline and the unchanged tests stay green.
Blocked: -
## Work
- read: `work/0439-shared-proxy-cli-tests.writer/job.md` - the whole task.
- read: `internal/cli/{cli_test,read_test,search_test,read,search,help}.go` - named test and CLI surfaces.
- read: `internal/proxyconfig/config.go` - redacted diagnostics, pool validation and precedence semantics.
- read: `DESIGN.md` §§4-7 - beyond `## Read`: the shared env names, `--no-proxy` contract, precedence and help/definition wording constraints are only stated there.
- read: `work/0430-ddg-lite.architect/job.md` task 2 and `work/0438-ddg-lite-routing.runner/{job,log}.md` - beyond `## Read`: the source-side target for these tests (shared env removal, help update, no-proxy, search routing).
- read: `work/0437-lite-cli-explore.tester/log.md` and `PLAN.md` M23 - beyond `## Read`: measured baseline behavior of the pre-change CLI and milestone context.
- changed: `internal/cli/cli_test.go` - `runCLI` now isolates BLIP_PROXIES/BLIP_PROXY and all four retired names; composed help pins both sections' flags plus precedence and exactly one definition of each shared env name.
- changed: `internal/cli/read_test.go` - migrated the SOCKS table to shared env names, added pool env, no-proxy/false/malformed cases, retired-name isolation, per-call override, non-regular/oversized/empty pool and disclosure pins; read help now pins --no-proxy and the shared precedence.
- changed: `internal/cli/search_test.go` - added canceled-context search routing pins (valid selections exit 4, invalid winners exit 2), precedence conflicts, per-call override, no-proxy true/false/malformed, retired names, pool failures/line numbers/redaction and help-wins cases.
- ran: `gofmt -w internal/cli/{cli_test,read_test,search_test}.go` -> clean; `gofmt -l` on the three files -> no output.
- ran: `unshare -Urn sh -ec 'ip link set lo up; go test ./internal/cli -count=1'` -> FAIL only at the expected old-app pins: TestComposedHelp, TestReadHelpContent, TestReadProxySelection, TestReadProxyInvalidInputAndHelp, TestReadProxyRetiredNamesIgnored, TestReadProxyPerCallOverride, TestReadProxyNoProxyValidation, TestSearchHelpProxyRouting, TestSearchProxySelectionCanceled, TestSearchProxyInvalidWinners, TestSearchProxyPerCallOverride, TestSearchProxyMalformedNoProxy. Log: `/tmp/0439/0439-final-full-baseline.txt`.
- measured: old app rejects search `--proxy`/`--proxies` as unknown flags; read rejects `--no-proxy` as unknown; read still honors BLIP_READ_PROXIES/BLIP_READ_PROXY; both help sections lack the shared names and precedence. These are the stated intended reds, not fixture failures.
- ran: `unshare -Urn sh -ec 'ip link set lo up; go test ./internal/cli -run "^(TestSearchInvalidQueryBeforeHTTP|TestReadProxyPoolUsesOneEndpoint|TestReadProxyDestinationGuard|TestReadProxyForbiddenRedirect|TestReadProxyFailureNoFallback|TestReadProxyCancellationClosesHandshake|TestReadProxyTLS)$" -count=1'` -> ok, unchanged routing/SOCKS/TLS/search regressions green. Log: `/tmp/0439/0439-final-green-subset.txt`.
- measured: canceled search context with a valid query returns exit 4 unreachable before any origin/dial; read fixtures use loopback origins and local SOCKS counters only. No real pool, remote origin, network namespace beyond loopback, source edit, or git command was used.
