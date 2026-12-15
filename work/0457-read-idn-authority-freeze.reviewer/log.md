---
status: done
---
## State
Range: 084b22d69acfcbb7f2142ee87df5845e4c2a1929..59e6456a596f33828e40fb22d264ca39ab8115a4
Blocked: -
## Work
- read: work/0457-read-idn-authority-freeze.reviewer/job.md
- read: /tmp/pi-reviewer-0457-glkmp0dv/diff.patch
- read: internal/read/fetch_test.go
- read: internal/read/fetch.go
- read: internal/egress/site.go
- read: /usr/lib/golang/src/net/http/clientconn.go, /usr/lib/golang/src/net/http/transport.go, /usr/lib/golang/src/net/dnsclient_unix.go, /usr/lib/golang/src/net/lookup.go, /usr/lib/golang/src/net/conf.go (stdlib behaviour behind NewClientConn, the custom Dial resolver and the DNS fixture)
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.62.0/dns/dnsmessage/message.go
## Findings
- none
## Uncovered
- material: https://café.example:48233/idna through the pool with the origin returning 302 to /idna/final on the same Unicode authority; expect two h2 GETs on the first proxy, A-label Host/SNI on both hops, Referer on hop 2 and 0 rotations; a fix normalizing only the first hop's address breaks redirect hops built by u.Parse(Location).
- material: same child runs, assert got.FinalURL == the Unicode target URL in both subcases; a fix rewriting u.Host to the A-label in place passes every current check but changes final_url (the payload url) and the same-origin Referer rendering.
- material: pooled IDN with the origin cert naming a different DNS name (or SSL_CERT_FILE without the root); expect unreachable, no 200 body and no rotation; a fix using InsecureSkipVerify to sidestep the Unicode SNI passes all current success checks while dropping verified TLS.
- material: pooled IDN on the existing trappedHTTP2Replay fixture (A-label cert) where the first endpoint RSTs stream 1 and answers a same-route replay; expect the trapped body rejected, 1 rotation and the healthy alternate; a fix falling back to client.Do for Unicode authorities loses no-same-route-replay yet satisfies this test.
- optional: https://café.example/idna (default port) with SOCKS mapping 443=originPort through the pool; expect A-label Host/SNI, a numeric loopback CONNECT to :443, the 200 body, first route and 0 rotations; composes effectivePort's default branch with the runner's exact CLI repro shape.
