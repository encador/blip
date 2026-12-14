---
status: done
---
## State
Range: d9c0e251686f9ee56a6b2ebd315971419acf29ba..daa89874377e1279c35ca90ee6aad2d62cd59d91
Blocked: -
## Work
- read: work/0463-x-net-idna-manifest-review.reviewer/job.md, work/0463-x-net-idna-manifest-review.reviewer/log.md, /tmp/pi-reviewer-0463-ufsai4vx/diff.patch, go.mod, go.sum, internal/egress/egress_test.go
- read: /usr/lib/golang/VERSION, /usr/lib/golang/src/cmd/go/internal/modload/init.go, /usr/lib/golang/src/cmd/go/internal/modload/load.go, /usr/lib/golang/src/cmd/go/internal/gover/version.go, /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/go.mod, /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.64.0/go.mod, /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.64.0/idna/idna.go
## Findings
- none
## Uncovered
- material: Unicode request through the real pipeline - input "http://bücher.example/x" via egress.NewBrowserRequest with a rule whose host is "xn--bcher-kva.example"; action: capture the host passed to NewDirectTransport's allow callback, return false; expected: the host is xn--bcher-kva.example, Rule.Allows(host) is true, no connect occurs - existing checks only call Rule.Allows directly, so an IDNA conversion change in the pin could break unicode/punycode containment.
- material: multi-label public suffix - input egress.SiteRule("www.example.co.uk"); action: Allows("example.co.uk", "deep.example.co.uk", "co.uk", "example.com", "notexample.co.uk"); expected: first two true, rest false - the bumped module ships a new publicsuffix table and pinned SiteRule cases use only a single-label suffix and an unknown suffix, so a changed suffix cut could widen the site boundary.
- material: IDNA redirect hop - input an httptest server replying 302 with Location "http://xn--bcher-kva.example/" and a siteClient rule "bücher.example", plus the same hop with an out-of-rule unicode host; action: client.Do the request; expected: equivalence holds at the hop (in-rule hop allowed, out-of-rule hop fails with "outside the rule" and zero hits) - TestRedirectHopOutsideRuleRefused uses only plain ASCII hosts.
- optional: trailing dot plus IDNA composition - input egress.Rule{Hosts: []string{"bücher.example"}}; action: Allows("XN--BCHER-KVA.EXAMPLE."); expected true - trailing dot is pinned only for ASCII and IDNA equivalence only without a dot.
- optional: cold-cache manifest reproducibility - input empty GOMODCACHE with head go.mod/go.sum; action: go list -mod=readonly -m all, go mod graph, go build -mod=readonly ./...; expected: all succeed, go.sum untouched, x/crypto v0.60.0 selected as graph-only with no x/crypto package - verifies the upstream-mandated edge needs no new go.sum entry in a clean environment.
