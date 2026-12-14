---
status: done
---
## State
Range: 6da89be8ccfa00ccc41cf343573d7e1c1941399a..60f623a056f1b8bc16a0d5bbc05d50408922af27
Blocked: -
## Work
- read: work/0459-read-idn-authority-fix.reviewer/job.md
- read: /tmp/pi-reviewer-0459-9sp38a10/diff.patch
- read: internal/read/fetch.go
- read: internal/egress/site.go
- read: internal/read/fetch_test.go (whole first half; offset 2440, limit 600 for the pool/IDN pins)
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.59.0/idna/idna.go (offset 1, limit 160; grep for Lookup profile)
- read: /usr/lib/golang/src/net/http/clientconn.go (offset 93, limit 130; offset 223, limit 80)
- read: /usr/lib/golang/src/net/http/transport.go (offset 3185, limit 45)
- grep: /usr/lib/golang/src/net/http (canonicalAddr, idnaASCII, NewClientConn, Punycode, Host header)
- grep: /usr/lib/golang/src/net/http/request.go
- grep: /usr/lib/golang/src/vendor/golang.org/x/net/idna/idna.go
- grep: /usr/lib/golang/src/net/url/url.go, /usr/lib/golang/src/net/url/gen_encoding_table.go
- read: /usr/lib/golang/src/net/url/encoding_table.go (offset 100, limit 16)
- check: net/http NewClientConn uses the passed address verbatim as connectMethod.targetAddr (so canonicalAddr is not reapplied); canonicalAddr = net.JoinHostPort(idnaASCIIFromURL(url), schemePort), idnaASCIIFromURL = url.Hostname() replaced by idna.Lookup.ToASCII only on success; idna.Lookup in stdlib vendor and x/net v0.59.0 share transitionalLookup=false, so dialHost/effectivePort reproduce canonicalAddr for http(s), and the request URL is untouched.
## Findings
- none
## Uncovered
- material: non-ASCII host that makes idna.Lookup.ToASCII fail (invalid label/joiner), pooled two-endpoint route; Fetch; expect the original Unicode spelling in the dial address as net/http's fallback does, so terminal unreachable with no numeric CONNECT and 0 rotations - a regression returning ToASCII's sanitized partial string on error would dial a host the URL never named and diverge from the client.Do path.
- material: Unicode named host whose first response 302s to a different Unicode host inside the registrable domain, pooled route, synthetic DNS answering both A-labels; Fetch; expect the second hop's A-label Host/SNI and numeric loopback CONNECT, one exchange per hop, Unicode final_url, 0 rotations - pins the per-hop contract; computing the dial host once or only for the first hop escapes the single-hop pin.
- material: Unicode named host with the origin cert naming a different A-label, pooled route; Fetch; expect TLS verification failure before any GET (no origin request, never 200), surfacing as unreachable after at most one alternate attempt - pins that the A-label dial address still feeds TLS ServerName and that verification was not bypassed.
- material: credentialed Unicode named URL (user:pw@café.example:port/a) with a same-origin 302 through a pool; Fetch; expect Referer and final_url to keep the Unicode host with userinfo stripped while Host/SNI/CONNECT use the A-label - pins "without mutating the URL, manual Referer/authority", which the Unicode pins never combine with a redirect.
- optional: plain-http (non-TLS) Unicode host through the pooled single-exchange path with explicit gzip framing; Fetch; expect an h1 single exchange with A-label Host, numeric loopback CONNECT at port 80/default target port, 0 rotations - the Unicode pins only cover h2 over TLS.
