---
status: done
---
## State
Range: ce72e52a092bea046ed6fcaab17f0b9d457a89e0..49d5c971bf42d8aec932dce8fc2706c70d157e63
Blocked: -
## Work
- read: work/0479-review-authority-freeze-fix.reviewer/job.md
- read: /tmp/pi-reviewer-0479-arws2wse/diff.patch
- read: internal/egress/egress_test.go
- read: internal/egress/site.go
- read: /usr/lib/golang/src/net/http/client.go (uerr, Client.do, send; stdlib behaviour the *url.Error assertions depend on)
- read: /usr/lib/golang/src/net/http/transport.go (roundTrip, dial, getConn; the dial error reaches url.Error.Err unwrapped)
## Findings
- internal/egress/egress_test.go:147 - the fixture binds hardcoded 127.0.0.2, which is not a configured loopback alias on macOS/Windows, so the t.Fatalf at line 149 aborts the egress suite there instead of skipping or using a portable fixture.
## Uncovered
- material: in redirects to a second local server on the same host but a different port, predicate allows only in's host:port - Do must wrap ErrOutsideRule naming the hop and the target recorder must see 0 GETs; otherwise a per-hop check that ignores the port or reuses the first dial's authority escapes the host/port boundary pinned only for the initial dial.
- material: in redirects to a second server whose host:port the predicate also allows - Do must succeed and the second recorder must see 1 GET; otherwise a transport that refuses every hop or caches the original authority is undetected, since only hop refusals are pinned today.
- material: allowPrivate=false with a predicate that allows a real loopback redirect hop - Do must wrap ErrPrivate, leave 0 GETs at the hop, and RotateFailure(doErr) must be false; otherwise a guard attached only to the initial dial lets a redirect reach a private target.
- optional: two-hop chain in -> allowed mid -> out-of-rule final - Do must return *url.Error whose Err names the final host and whose URL is the final hop, with no target GET; exercises the new inner-reason assertion beyond a single hop.
