---
status: done
---
## State
Base: 40c2bebffe13387e44f30f999533866049c4b024
Done: Ran both required cases (one CLI invocation each) against artifact `/tmp/0461/candidate/blip` (sha256 verified `8c12c0708c5fe43df1d1c4b47ab98c1cb87a4fb4ee79942688cce1f2a214e846`) in fresh `unshare -Urn` namespaces with synthetic DNS on 127.0.0.53, two SOCKS5 endpoints, disposable CA/signed HTTPS cert, TEST-NET origins and trap, fresh env, and `timeout --foreground 35s`. All processes cleaned up.
Blocked: -
## Work
Setup per case in fresh scratch `/tmp/pi-tester-0464-ohk9xw8b/run{1-same-site,2-cross-site}`: loopback + TEST-NET aliases 192.0.2.10/.11/.20/.50/.202 on `lo`; synthetic UDP DNS mapping `xn--mnchen-3ya.co.uk`->192.0.2.10, `docs.xn--mnchen-3ya.co.uk`->192.0.2.11, `trap.example.com`->192.0.2.20, `lite.duckduckgo.com`->192.0.2.50; SOCKS5 listeners 127.0.0.1:1080 and :1081 (outbound bound to 192.0.2.202 to distinguish proxied contacts), pool file listing both; self-signed CA + server cert with SANs `xn--mnchen-3ya.co.uk`, `docs.xn--mnchen-3ya.co.uk`, `trap.example.com`, `lite.duckduckgo.com`, `www.xn--mnchen-3ya.co.uk`; `env -i` with `GODEBUG=netdns=go`, `SSL_CERT_FILE`=case CA, `SSL_CERT_DIR`=empty dir, no proxy env.

Case 1 (same-site), command in `run1-same-site/command.txt`: `env -i ... timeout --foreground 35s /tmp/0461/candidate/blip read --allow-private --max-chars 4000 --proxies run1-same-site/proxies.txt 'https://münchen.co.uk:8443/start'`. Exit 0; stdout 565 bytes; stderr 0 bytes. JSON entry keys of note: `url`=`https://münchen.co.uk:8443/start`, `final_url`=`https://docs.xn--mnchen-3ya.co.uk:8443/final`, `title`="Same Site Final", nonempty `content` (170 chars), `proxy_url`=`socks5://127.0.0.1:1081`, `proxy_rotations`:0. DNS queried only `xn--mnchen-3ya.co.uk` and `docs.xn--mnchen-3ya.co.uk` (A/AAAA). Endpoint 1081: 2 accepts, CONNECTs atyp=1 `192.0.2.10:8443` and `192.0.2.11:8443`; endpoint 1080: 0 accepts, 0 CONNECTs. Origin 192.0.2.10: 1 TCP accept from 192.0.2.202 (proxy), SNI `xn--mnchen-3ya.co.uk`, 1 GET `/start` Host `xn--mnchen-3ya.co.uk:8443`; origin 192.0.2.11: 1 TCP accept from 192.0.2.202, SNI `docs.xn--mnchen-3ya.co.uk`, 1 GET `/final`; trap 192.0.2.20: 0 TCP/0 GET; no TLS errors; no direct-source contacts.

Case 2 (cross-site), command in `run2-cross-site/command.txt`: `env -i ... timeout --foreground 35s /tmp/0461/candidate/blip read --allow-private --max-chars 4000 --proxies run2-cross-site/proxies.txt 'https://xn--mnchen-3ya.co.uk:8443/start'`. Exit 5; stdout 0 bytes; stderr 122 bytes: `{"error":{"code":"redirect_blocked","message":"hop to https://trap.example.com:8443/landing is outside the named sites"}}`. DNS queried only `xn--mnchen-3ya.co.uk`. Endpoint 1081: 1 accept, CONNECT atyp=1 `192.0.2.10:8443`; endpoint 1080: 0 accepts, 0 CONNECTs. Origin 192.0.2.10: 1 TCP accept from 192.0.2.202, SNI `xn--mnchen-3ya.co.uk`, 1 GET `/start`; origin 192.0.2.11: 0 TCP/0 GET; trap 192.0.2.20: 0 TCP/0 GET; 0 Lite queries; no direct-source contacts.

Teardown: fixture processes terminated by each case trap and waited; no `fixture.py`, candidate `blip`, or `unshare` processes remain; no fixture ports listening in host namespace. Scratch files remain only under `/tmp/pi-tester-0464-ohk9xw8b`.
## Findings
- none
## Not tested
- none
