---
status: done
---
## State
Base: 9ad51c94e4c11bf09ddc711c31f1c45cafd9644d
Task: 0465 task 2
Done: delivered M26 Task 2; reviewed source and tests, green gate, 31 runner lab rows and independent built-candidate pass
Blocked: -
## Work
- read: `0474` job/log, `0465` architect job including all of Task 2, jobs skill, `AGENTS.md`, `PLAN.md` M26, `DESIGN.md` §§2–4, 7 and 11, `Taskfile.yml`, M25 close and runner 0450 logs; `internal/read/{fetch,fetch_test}.go`, `internal/egress/{egress,site,egress_test}.go`, `internal/cli/{help,read,read_test}.go`, `internal/search/{search,search_test}.go` (scoped code/test sections).
- reconciliation: clean `task/0474-follow-read-redirects` at `6ff362bd02931609e9d84855c78c5b8fb0b78e0e`, opening commit only above stamped base; no prior sub-job or retained work. Local prerequisites: `unshare -Urn` works, loopback only, no IPv4/IPv6 external routes; resolver stub 127.0.0.53, Task v3, Go, Python and OpenSSL available.
- dispatch: `0475` writer tests from `6ff362bd02931609e9d84855c78c5b8fb0b78e0e`; only its two scaffold records and this log dirty before dispatch.
- read: `0475` writer job/log and three-file freeze diff; `/tmp/0474/freeze.log`; `0476` review job.
- `0475` return: done, branch and HEAD unchanged, only three regular allowlisted test paths plus its two records and this log dirty; no staging or whitespace changes. Independent `task check` exit 201 at tests after clean build/vet/format; old rule blocks at first site change, relative Basic inherited in fetch, CLI strips original auth, help lacks new facts. Skip precisely the red parent groups: all packages pass; exact pooled named/explicit credential retry controls pass. Search's relative/same-/foreign-origin redirect controls pass unchanged.
- commit: `083c9a6` freeze redirect and credential boundaries — writer `0475` (tests).
- review dispatched: `0476` `6ff362b..083c9a6`, fetch slice; branch unchanged, only review scaffold and this log dirty at dispatch.
- review: `0476` `6ff362b..083c9a6` -> done, no defects; two material combinations routed to equivalent artifact verification and optional rows triaged below. Read its log; branch/HEAD and permitted paths verified.
- review: `0477` `6ff362b..083c9a6` -> done; CLI help false positives and wrapped-error assertion confirmed; fix test assertions before source. Read reviewer job/log and changed CLI/egress rows. Branch/HEAD and paths verified.
- commit: `ce72e52` triage CLI and egress freeze review — records-only (`002a0ec` likewise for fetch slice).
- dispatch: `0478` writer tests from `ce72e52` -> done; branch/HEAD unchanged, only two approved regular test paths and its records, no whitespace/staging violations. Read job/log and complete diff. Independent `task check` exit 201, same 29 reported red parents/children as 0475; egress/search green. Retained egress only (`go test ./internal/egress -count=1` pass); reverted CLI portion before commit as detailed below.
- commit: `49d5c97` pin the actual authority refusal reason — writer `0478` (tests; egress portion only).
- review: `0479` `ce72e52..49d5c97` -> done, fixture portability finding confirmed (hardcoded second loopback address without skip/config is not portable). Read job/log; branch/HEAD and record paths verified.
- dispatch: `0480` writer tests from `f05b9a6` -> done, branch/HEAD unchanged, two regular allowed test files plus records only; read job/log and patch. Independent `task check` exit 201, identical red list, egress/search green. Retained separate return for review.
- commit: `8d7cf80` tighten help facts and use a portable hop fixture — writer `0480` (tests).
- review: `0481` `f05b9a6..8d7cf80` -> done, one confirmed overconstraint in new final_url assertion; other fixes cleared. Read job/log, branch/HEAD and paths verified.
- commit: `ef04b1c` triage final URL help assertion — records-only (`f05b9a6` also records-only for authority portability).
- dispatch: `0482` writer tests from `ef04b1c` -> done, branch/HEAD unchanged, only regular CLI test file and scaffold/job log; read complete one-line assertion diff and job/log. Exact final_url subtest stays red because old help has no final_url; either correct redaction phrase suffices. Diff clean.
- commit: `5db869e` require one final URL redaction fact — writer `0482` (tests).
- review: `0483` `ef04b1c..5db869e` -> done/no findings; read job/log, branch/HEAD/paths verified. Lab preflight brought both checked aliases and loopback-only DNS/TLS/SOCKS fixture to fresh readiness with no external route.
- commit: `788eb3d` clear final test-freeze review — records-only.
- dispatch: `0484` writer source from `788eb3d` -> done with one failing stale test; branch/HEAD unchanged, only five regular approved source files and job records; read full diff and job/log. Independent `task check` exit 201, only `TestReadPoolEntryRoutingFields`: public cross-site HTTP hop now followed to unmapped SOCKS port 80, `unreachable` instead of the old `redirect_blocked`. All frozen new facts/behaviors and read/egress/search pass. Interim candidate for source review; not deliverable.
- commit: `07f01d9` follow checked cross-site hops with request-scoped credentials — writer `0484` (source interim; one old test red).
- review: `0485` `788eb3d..07f01d9` -> done/no new source defects; read review job/log, verified coordinates and path bounds. Material combinations assigned to artifact evidence (credentialed cross-site then relative; guarded credentialed destination; return to previously credentialed origin; mixed URL reporting).
- commit: `8f8b1eb` record interim source review — records-only.
- dispatch: `0486` writer tests from `8f8b1eb` -> done, matching branch/HEAD and only allowed regular test path plus records; read job/log and one-line diff. `task check` exit 0; retained failure taxonomy and routing assertions are unchanged. Interim disposable standalone lab preflight (`cross direct`) observed two TLS hostname matches, one GET each, zero proxy, sanitized final URL; this was fixture validation, not delivery evidence.
- commit: `5a95f5d` preserve routing assertions on a forbidden hop — writer `0486` (tests).
- review: `0487` `8f8b1eb..5a95f5d` -> done/no findings; review job/log, branch/HEAD and paths verified. Post-refusal route stability checked with a mixed artifact run (private redirect followed by successful URL); flat retry and genuine policy refusals are separately exercised with endpoint events.
- commit: `784120e` clear routing fixture review — records-only.
- dispatch: `0488` writer source from `784120e` -> done; branch/HEAD unchanged, only regular approved help file and records, no whitespace/staging issues. Read job/log and complete diff; full runner `task check` exit 0, frozen help tests run on final wording.
- commit: `0dcd0b6` clarify redirect and credential help — writer `0488` (source/help).
- review: `0489` `784120e..0dcd0b6` -> done/no defects; review job/log, branch/HEAD and paths verified. Requested status, guard, retry and malformed combinations are part of the lab (locationless, guarded private hop, explicit credentialed retry, malformed credentialed Location); package tests already pin locationless, retry and malformed paths. Normal TLS: trusted HTTPS upgrade plus wrong-name certificate probes.
- commit: `211e806` clear redirect help review — records-only, clean artifact revision `211e806581bdb12f79e2c6354c4ddbeb3be8c546`.
- runner artifact: `CGO_ENABLED=0 go build -mod=readonly -o /tmp/0474/artifact/blip .`; Go 1.27.5, Linux arm64, embedded revision above, `vcs.modified=false`, SHA-256 `2df44fa71daced1f0b9aa9026ba857ef575368a0b3b3eb0b447c771bcd17b1b7`. `govulncheck ./...` exit 0, no vulnerabilities found; no dependency/toolchain changes.
- closed runner lab: all 31 CLI scenarios passed on that artifact under outer 600 s / per-call 35 s bounds; each in a fresh loopback-only namespace and fresh fixture directory. Exact recipe and observed evidence below. Dispatch `0490` tester at `211e806`, only tester records and this log dirty; service definition only, no runner assertions or results supplied.
- runtime: `0490` tester, `211e806581bdb12f79e2c6354c4ddbeb3be8c546` / `2df44fa71daced1f0b9aa9026ba857ef575368a0b3b3eb0b447c771bcd17b1b7` -> done/pass, none omitted. Nine fresh no-route namespaces; measured launch/run output span 148.4 s; per-CLI 35 s timeout; independent assertions on TLS/SOCKS, auth/retry/Referer, private guard and opt-in, flat cap, downgrade, locationless, malformed and both help forms. Verified branch/HEAD, paths, and checksum before reading tester job/log; inspected `/tmp/0474/0490/harness.py` bound/launch lines and run file timestamps. Runner aggregate separately enforced 600 s.
- final attribution: all eight changed non-record paths accounted for by the seven reviewed writer returns above; no runner source/test edits, no dependency, search, proxy config, view or toolchain changes. Only records follow the tested revision, so artifact evidence still applies. Independent help check also clears merged `final_url` accept-path concern: one redaction phrase and correct final URL under real composed help.
- final project gate: `task check` exit 0 after independent verification, including uncached CLI, egress, read and search. Full branch range `git diff --check` clean.
- cleanup: compared all three logged replay blocks byte-for-byte to the tested scratch scripts, verified no fixture process remained, and removed `/tmp/0474` and the job-scaffold review/tester scratch. Closing commit is records-only (this log and tester job/log).
- handoff: M26 close should rebuild the integrated revision and replay the lab below with that binary, and rerun Task 1's separate smoke. No confirmed out-of-task defect; no install or rollout/config change made by Task 2.
- runner lab exact results (expected = observed): 31/31, outer timeout exit 0, first readiness through last result 7.5 s. A/B/P/W abbreviate names in the fixture below; p1 = `socks5://127.0.0.1:18101`, p2 = `socks5h://127.0.0.1:18102`, d = direct. TLS is port 8843; plain HTTP is 8880. Counts are GET/TCP accepts/SOCKS CONNECT; accepted SOCKS handshakes also exactly match CONNECT counts, all numeric IPv4. In order, TCP accepts match GET authorities (same sequence, no direct contacts on SOCKS) except `/wrong`, where B accepted the handshake for W but saw no GET. W was sent as SNI but its name failed client certificate verification; every valid TLS SNI matched its authority. Auth below means sentinel match class only; no raw Authorization value logged. All single failures had empty stdout and one `{"error":{"code":…, "message":…}}` line on stderr; successful and mixed rows had empty stderr and one JSON array line on stdout. Common success JSON was `title:"", published:null, modified:null, lang:"", content_type:"text/plain", extraction:"http", truncated:false, needs_js:false, content:"M26 fixture content\n", chars:20`; `url` was the sanitized input (including original scheme), direct `proxy_url` absent, per-entry `proxy_rotations` 0 except the two indicated successful retries. Fields/status/relevant headers checked by the replay below.

<details><summary>Observed runner case matrix</summary>

| Invocation | Exit; output result (final_url, routing or error JSON fields) | GET/TCP/CONNECT | Ordered GET (authority/path @ route) | Ordered CONNECT (endpoint→checked address) |
|---|---|---|---|---|
| `cross:direct` | 0; stdout https://B/ok (d/0) | 2/2/0 | A/cross@d, B/ok@d | — |
| `cross:single` | 0; stdout https://B/ok (p2/0) | 2/2/2 | A/cross@p2, B/ok@p2 | p2→A, p2→B |
| `upgrade:direct` | 0; stdout https://B/ok (d/0) | 2/2/0 | A/upgrade@d, B/ok@d | — |
| `upgrade:single` | 0; stdout https://B/ok (p2/0) | 2/2/2 | A/upgrade@p2, B/ok@p2 | p2→A:8880, p2→B |
| `auth:direct` | 0; stdout https://B/finish?tag=1#tail (d/0) | 3/3/0 | A/start@d, A/middle@d, B/finish?tag=1@d | — |
| `auth:single` | 0; stdout https://B/finish?tag=1#tail (p2/0) | 3/3/3 | A/start@p2, A/middle@p2, B/finish?tag=1@p2 | p2→A, p2→A, p2→B |
| `auth:pool` | 0; stdout https://B/finish?tag=1#tail (p1/0) | 3/3/3 | A/start@p1, A/middle@p1, B/finish?tag=1@p1 | p1→A, p1→A, p1→B |
| `auth-stdin:direct` | 0; stdout https://B/finish?tag=1#tail (d/0) | 3/3/0 | A/start@d, A/middle@d, B/finish?tag=1@d | — |
| `auth-retry:pool` | 0; stdout https://B/finish?tag=1#tail (p2/1) | 4/4/4 | A/start@p1, A/middle@p1, B/finish?tag=1@p1, B/finish?tag=1@p2 | p1→A, p1→A, p1→B, p2→B |
| `auth-relative:pool` | 0; stdout https://B/after (p2/0) | 4/4/4 | A/start@p2, A/middle@p2, B/finish?tag=1@p2, B/after@p2 | p2→A, p2→A, p2→B, p2→B |
| `auth-fail:direct` | 4; stderr `unreachable`: fetching https://W/never: the request failed | 1/2/0 | A/wrong@d | — |
| `auth-fail:single` | 4; stderr `unreachable`: fetching https://W/never: the request failed | 1/2/2 | A/wrong@p2 | p2→A, p2→B |
| `auth-return:direct` | 0; stdout https://A/back (d/0) | 3/3/0 | A/return-first@d, B/return-mid@d, A/back@d | — |
| `auth-mixed:pool` | 0; stdout https://B/finish?tag=1#tail (p1/0); https://B/plain (p1/0) | 4/4/4 | A/start@p1, A/middle@p1, B/finish?tag=1@p1, B/plain@p1 | p1→A, p1→A, p1→B, p1→B |
| `private:direct` | 2; stderr `blocked_target`: target https://P/trap is a private address | 1/1/0 | A/private@d | — |
| `private:pool` | 2; stderr `blocked_target`: target https://P/trap is a private address | 1/1/1 | A/private@p2 | p2→A |
| `private-mixed:pool` | 0; stdout `blocked_target`: target https://P/trap is a private address (p2/0); https://B/plain (p2/0) | 2/2/2 | A/private@p2, B/plain@p2 | p2→A, p2→B |
| `opt-in:direct` | 0; stdout https://P/trap (d/0) | 2/2/0 | A/private@d, P/trap@d | — |
| `opt-in:pool` | 0; stdout https://P/trap (p2/0) | 2/2/2 | A/private@p2, P/trap@p2 | p2→A, p2→P |
| `five:direct` | 0; stdout https://B/h5 (d/0) | 6/6/0 | A/h0@d, B/h1@d, A/h2@d, B/h3@d, A/h4@d, B/h5@d | — |
| `five:single` | 0; stdout https://B/h5 (p2/0) | 6/6/6 | A/h0@p2, B/h1@p2, A/h2@p2, B/h3@p2, A/h4@p2, B/h5@p2 | p2→A, p2→B, p2→A, p2→B, p2→A, p2→B |
| `six:direct` | 5; stderr `redirect_blocked`: refused hop 6 to https://A/h6: at most 5 redirects are followed | 6/6/0 | A/h0@d, B/h1@d, A/h2@d, B/h3@d, A/h4@d, B/h5@d | — |
| `six:pool` | 5; stderr `redirect_blocked`: refused hop 6 to https://A/h6: at most 5 redirects are followed | 6/6/6 | A/h0@p1, B/h1@p1, A/h2@p1, B/h3@p1, A/h4@p1, B/h5@p1 | p1→A, p1→B, p1→A, p1→B, p1→A, p1→B |
| `five-retry:pool` | 0; stdout https://B/h5 (p2/1) | 7/7/7 | A/h0@p1, B/h1@p1, A/h2@p1, A/h2@p2, B/h3@p2, A/h4@p2, B/h5@p2 | p1→A, p1→B, p1→A, p2→A, p2→B, p2→A, p2→B |
| `six-retry:pool` | 5; stderr `redirect_blocked`: refused hop 6 to https://A/h6: at most 5 redirects are followed | 7/7/7 | A/h0@p2, B/h1@p2, A/h2@p2, A/h2@p1, B/h3@p1, A/h4@p1, B/h5@p1 | p2→A, p2→B, p2→A, p1→A, p1→B, p1→A, p1→B |
| `down:direct` | 5; stderr `redirect_blocked`: refusing https→http downgrade to http://B/http-trap | 1/1/0 | A/down@d | — |
| `down:pool` | 5; stderr `redirect_blocked`: refusing https→http downgrade to http://B/http-trap | 1/1/1 | A/down@p1 | p1→A |
| `ftp:pool` | 5; stderr `redirect_blocked`: redirect to non-http(s) target ftp://B/trap | 1/1/1 | A/ftp@p2 | p2→A |
| `bad:pool` | 5; stderr `redirect_blocked`: refusing redirect from https://A/bad: the redirect target is not usable | 1/1/1 | A/bad@p1 | p1→A |
| `locationless:direct` | 5; stderr `http_error`: https://A/locationless: status 302 | 1/1/0 | A/locationless@d | — |
| `locationless:pool` | 5; stderr `http_error`: https://A/locationless: status 302 | 2/2/2 | A/locationless@p1, A/locationless@p2 | p1→A, p2→A |

- GET headers: A `/start` matched named auth, A `/middle` absent, B `/finish?tag=1` matched Location auth (both attempts on retry); only `/middle` received `Referer: https://alpha.m26-example.org:8843/start`. B `/after` absent auth, Referer `https://beta.m26-example.net:8843/finish?tag=1#tail`. `/return-first` matched named auth, B `/return-mid` and A `/back` absent. A `/wrong` matched named auth, no W GET; private opt-in P `/trap` matched Location auth, no Referer. All other GETs had neither Basic auth nor `Referer`. All Host values matched authority and scheme port, diagnostics never echoed the credentials. Failures did not contact forbidden targets; no earlier GET replay on pooled failures.

</details>

- Reproduction for milestone close: exact disposable runner service, assertions, and launcher used for the matrix follow. Extract the three fenced blocks in order to `fixture.py`, `accept.py`, `run-lab.sh` in a new closing scratch directory. From the integrated checkout, `CGO_ENABLED=0 go build -mod=readonly -o "$scratch/blip" .`, record `go version -m` and `sha256sum`, then `timeout --foreground 600s bash "$scratch/run-lab.sh" "$scratch/blip" "$scratch/results"` (the results directory must not exist). The only local prerequisite beyond project tooling is rootless `unshare -Urn`, Linux `ip`, Python 3, OpenSSL, and a loopback resolver stub (`127.0.0.53` on this VM). No host-file edits, external route, system trust changes, or user proxy inputs. Each launch starts new fixture state and verifies one interface and no external routes; each CLI is itself timed. Re-run help composition with the built candidate via bounded `--help` and `read --help` (second output exact byte suffix of first, both no stderr/network). Preserve discrepancies in the close log before removing generated private fixture roots and scratch.

<details><summary>Reproducible closed fixture and runner assertions</summary>

`fixture.py`

```python
# Disposable service only. Start in a fresh loopback-only Linux netns.
import base64, http.server, json, os, select, socket, socketserver, ssl, struct, subprocess, sys, threading
from pathlib import Path

A, B, P, W = ('alpha.m26-example.org', 'beta.m26-example.net', 'trap.m26-example.com', 'wrong.m26-example.net')
IPS = {A:'192.0.2.10', B:'192.0.2.20', P:'127.0.0.7', W:'192.0.2.20'}
TLS, HTTP = 8843, 8880
PROXIES = {18101:'127.0.0.11', 18102:'127.0.0.12'}
CREDS = ('m26-named-user:m26-named-pass', 'm26-hop-user:m26-hop-pass')
TOKENS = ['Basic '+base64.b64encode(x.encode()).decode() for x in CREDS]

def url(host, path, cred=None, tls=True):
    return f"{'https' if tls else 'http'}://{'' if cred is None else CREDS[cred]+'@'}{host}:{TLS if tls else HTTP}{path}"

case, scratch = sys.argv[1], Path(sys.argv[2]).resolve()
scratch.mkdir(parents=True, exist_ok=True)
assert not (scratch/'ready').exists()
lock = threading.Lock()

def event(*fields):
    with lock, (scratch/'events.jsonl').open('a') as f:
        f.write(json.dumps(fields)+'\n')

def openssl(*args):
    subprocess.run(['openssl',*args], cwd=scratch, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

openssl('req','-x509','-newkey','rsa:2048','-nodes','-subj','/CN=M26 Fixture CA','-days','2','-keyout','ca.key','-out','ca.pem','-addext','basicConstraints=critical,CA:TRUE')

def server_cert(host):
    openssl('req','-new','-newkey','rsa:2048','-nodes','-subj','/CN='+host,'-keyout',host+'.key','-out',host+'.csr')
    (scratch/'san').write_text('subjectAltName=DNS:'+host+'\nextendedKeyUsage=serverAuth\n')
    openssl('x509','-req','-in',host+'.csr','-CA','ca.pem','-CAkey','ca.key','-CAcreateserial','-days','2','-extfile','san','-out',host+'.pem')
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(scratch/(host+'.pem'), scratch/(host+'.key'))
    ctx.set_servername_callback(lambda _, name, __: event('sni',host,name))
    return ctx

class DNS(socketserver.BaseRequestHandler):
    def handle(self):
        q, sock = self.request
        i, labels = 12, []
        while q[i]:
            n=q[i]; labels.append(q[i+1:i+1+n].decode().lower()); i+=n+1
        i+=1
        name='.'.join(labels); qt,qc=struct.unpack('!HH',q[i:i+4]); ip=IPS.get(name)
        rr=b'\xc0\x0c'+struct.pack('!HHIH',1,1,0,4)+socket.inet_aton(ip) if ip and (qt,qc)==(1,1) else b''
        event('dns',name,qt)
        sock.sendto(q[:2]+struct.pack('!HHHHH',0x8180 if ip else 0x8183,1,bool(rr),0,0)+q[12:i+4]+rr,self.client_address)

get_count={}

class Origin(http.server.BaseHTTPRequestHandler):
    def log_message(self,*_): pass
    def do_GET(self):
        host=self.server.fixture_host; path=self.path; refer=self.headers.get('Referer'); auth=self.headers.get('Authorization')
        label='absent' if auth is None else ('named','location')[TOKENS.index(auth)] if auth in TOKENS else 'unexpected'
        refer='unexpected-secret' if refer and any(t in refer for c in CREDS for t in c.split(':')) else refer
        event('get', host, path, self.client_address[0], label, refer, self.headers.get('Host'))
        get_count[path]=get_count.get(path,0)+1
        status, loc=200, None
        if path in ('/start','/middle','/cross','/private','/down','/ftp','/bad','/upgrade','/wrong','/locationless'):
            status=302
            loc={'/start':'/middle','/middle':url(B,'/finish?tag=1#tail',1),'/cross':url(B,'/ok'),
                 '/private':url(P,'/trap',1),'/down':url(B,'/http-trap',1,False),'/ftp':'ftp://'+CREDS[1]+'@'+B+'/trap',
                 '/bad':'https://'+CREDS[1]+'@'+B+'/%zz','/upgrade':url(B,'/ok'),'/wrong':url(W,'/never',1),'/locationless':None}[path]
        elif path=='/return-first': status,loc=302,url(B,'/return-mid')
        elif path=='/return-mid': status,loc=302,url(A,'/back')
        elif path.startswith('/finish'):
            if case=='auth-retry' and get_count[path]==1: status=503
            if case=='auth-relative': status,loc=302,'/after'
        elif len(path)==3 and path[:2]=='/h' and path[2].isdigit():
            i=int(path[2]); limit=6 if case in ('six','six-retry') else 5
            if case in ('five-retry','six-retry') and i==2 and get_count[path]==1: status=503
            elif i<limit: status,loc=302,url((A,B)[(i+1)%2],f'/h{i+1}')
        data=b'M26 fixture content\n' if status==200 else b''
        self.send_response(status)
        if loc is not None: self.send_header('Location',loc)
        self.send_header('Content-Type','text/plain'); self.send_header('Content-Length',str(len(data))); self.end_headers()
        self.wfile.write(data)

class HTTPServer(http.server.ThreadingHTTPServer):
    def get_request(self):
        conn, src=super().get_request(); conn.settimeout(5)
        event('accept',self.fixture_host,self.server_port,src[0]); return conn,src
    def finish_request(self, conn, addr):
        try:
            if self.ctx: conn=self.ctx.wrap_socket(conn,server_side=True)
            super().finish_request(conn,addr)
        except (OSError,ssl.SSLError): pass
        finally: conn.close()

class SOCKS(socketserver.StreamRequestHandler):
    rbufsize=0
    def handle(self):
        p=self.server.server_address[1]; event('proxy_accept',p); self.connection.settimeout(5)
        def read(n):
            data=b''
            while len(data)<n:
                chunk=self.connection.recv(n-len(data))
                if not chunk: raise EOFError()
                data+=chunk
            return data
        try:
            head=read(2)
            if head[0]!=5 or 0 not in read(head[1]): return
            self.wfile.write(b'\x05\x00'); h=read(4)
            if h!=b'\x05\x01\x00\x01': event('unexpected_connect',p,list(h)); return
            ip=socket.inet_ntoa(read(4)); port=struct.unpack('!H',read(2))[0]
        except (EOFError,OSError): return
        event('connect',p,ip,port)
        if (ip,port) not in {(IPS[A],TLS),(IPS[B],TLS),(IPS[P],TLS),(IPS[A],HTTP),(IPS[B],HTTP)}: return
        with socket.create_connection((ip,port),timeout=5,source_address=(PROXIES[p],0)) as upstream:
            self.wfile.write(b'\x05\x00\x00\x01'+b'\0'*6)
            peers={self.connection:upstream, upstream:self.connection}
            try:
                while ready:=select.select(list(peers),[],[],5)[0]:
                    for s in ready:
                        data=s.recv(65536)
                        if not data: return
                        peers[s].sendall(data)
            except OSError: pass

dns_addr=next(line.split()[1] for line in Path('/etc/resolv.conf').read_text().splitlines() if line.startswith('nameserver '))
assert dns_addr.startswith('127.'), 'fixture requires a loopback resolver stub'
servers=[socketserver.UDPServer((dns_addr,53),DNS)]
for host in (A,B,P):
    for port in ([TLS,HTTP] if host in (A,B) else [TLS]):
        s=HTTPServer((IPS[host],port),Origin); s.fixture_host=host; s.ctx=server_cert(host) if port==TLS else None; servers.append(s)
for port in PROXIES: servers.append(socketserver.ThreadingTCPServer(('127.0.0.1',port),SOCKS))
for s in servers: threading.Thread(target=s.serve_forever,daemon=True).start()
(scratch/'pool').write_text('socks5://127.0.0.1:18101\nsocks5h://127.0.0.1:18102\n')
(scratch/'ready').touch()
threading.Event().wait()
```

`accept.py`

```python
# Runner-owned black-box acceptance. Called inside a fresh netns per case.
import collections, json, os, subprocess, sys, time
from pathlib import Path
A,B,P,W='alpha.m26-example.org','beta.m26-example.net','trap.m26-example.com','wrong.m26-example.net'
ips={A:'192.0.2.10',B:'192.0.2.20',P:'127.0.0.7'}
sources={'127.0.0.11':18101,'127.0.0.12':18102}
case, route, binary, root=sys.argv[1:]
root=Path(root).resolve()

def url(host,path,cred=None,tls=True):
    return f"{'https' if tls else 'http'}://{('m26-'+cred+'-user:m26-'+cred+'-pass@') if cred else ''}{host}:{8843 if tls else 8880}{path}"

def proxy_url(port): return ('socks5h' if port==18102 else 'socks5')+f'://127.0.0.1:{port}'

auth=case.startswith('auth')
start={'auth':'/start','auth-stdin':'/start','auth-retry':'/start','auth-relative':'/start','auth-fail':'/wrong',
       'auth-mixed':'/start','auth-return':'/return-first','private-mixed':'/private',
       'cross':'/cross','upgrade':'/upgrade','private':'/private','opt-in':'/private','five':'/h0','six':'/h0',
       'five-retry':'/h0','six-retry':'/h0','down':'/down','ftp':'/ftp','bad':'/bad','locationless':'/locationless'}[case]
endpoint=(['--no-proxy'] if route=='direct' else ['--proxy',proxy_url(18102)] if route=='single' else ['--proxies',str(root/'pool')])
source = url(A,start,'named' if auth else None,case!='upgrade')
mixed=case.endswith('-mixed')
cmd=['timeout','--foreground','35s',binary,'read',*endpoint,*(['--allow-private'] if case in ('opt-in','down') else []),'-' if case=='auth-stdin' else source]
if mixed: cmd.append(url(B,'/plain'))
fixture=subprocess.Popen([sys.executable,sys.argv[0].replace('accept.py','fixture.py'),case,str(root)])
try:
    for _ in range(1000):
        if (root/'ready').exists(): break
        assert fixture.poll() is None, fixture.returncode
        time.sleep(.01)
    else: raise AssertionError('fixture readiness deadline')
    env={'PATH':os.environ['PATH'],'HOME':str(root),'SSL_CERT_FILE':str(root/'ca.pem'),'SSL_CERT_DIR':str(root/'no-other-roots'),'GODEBUG':'netdns=go'}
    run=subprocess.run(cmd,input=source+'\n' if case=='auth-stdin' else '',encoding='utf-8',capture_output=True,env=env)
    redacted=lambda text: all('m26-'+kind+'-'+component not in text for kind in ('named','hop') for component in ('user','pass'))
    assert redacted(run.stdout+run.stderr), 'sentinel leaked in CLI streams'
    (root/'stdout').write_text(run.stdout); (root/'stderr').write_text(run.stderr)
    status={'private':(2,'blocked_target',url(P,'/trap')),'down':(5,'redirect_blocked',url(B,'/http-trap',tls=False)),
            'six':(5,'redirect_blocked',url(A,'/h6')),'six-retry':(5,'redirect_blocked',url(A,'/h6')),
            'auth-fail':(4,'unreachable',url(W,'/never')),'ftp':(5,'redirect_blocked',B),'bad':(5,'redirect_blocked',url(A,'/bad')),
            'locationless':(5,'http_error','status 302')}.get(case)
    assert run.returncode == (status[0] if status else 0), (run.returncode,run.stderr,run.stdout)
    assert redacted((root/'events.jsonl').read_text())
    events=[json.loads(line) for line in (root/'events.jsonl').read_text().splitlines()]
    rows=lambda kind:[e[1:] for e in events if e[0]==kind]
    get=rows('get'); accepts=rows('accept'); conn=rows('connect'); socks=rows('proxy_accept'); sni=rows('sni')
    want=[(A,start,'named' if auth else 'absent',None)]
    if case=='auth-return': want.extend([(B,'/return-mid','absent',None),(A,'/back','absent',None)])
    elif auth and case!='auth-fail':
        want.extend([(A,'/middle','absent',url(A,'/start')),(B,'/finish?tag=1','location',None)])
        if case=='auth-retry': want.append(want[-1])
        if case=='auth-relative': want.append((B,'/after','absent',url(B,'/finish?tag=1#tail')))
    elif case in ('cross','upgrade'): want.append((B,'/ok','absent',None))
    elif case=='opt-in': want.append((P,'/trap','location',None))
    elif case.startswith(('five','six')):
        want=[((A,B)[i%2],f'/h{i}','absent',None) for i in range(6)]
        if case.endswith('retry'): want.insert(2,want[2])
    elif case=='locationless' and route=='pool': want.append(want[0])
    if mixed: want.append((B,'/plain','absent',None))
    assert [(h,p,a,r) for h,p,_,a,r,_ in get]==want,get
    want_accept=[(h,8880 if case=='upgrade' and p=='/upgrade' else 8843) for h,p,_,_ in want]
    if case=='auth-fail': want_accept.append((B,8843))
    assert [tuple(a[:2]) for a in accepts]==want_accept,accepts
    assert [tuple(s) for s in sni]==[(h,W if case=='auth-fail' and h==B else h) for h,p in want_accept if p==8843],sni
    assert not rows('unexpected_connect')
    assert all(g[-1]==g[0]+(':'+str(8880 if case=='upgrade' and g[1]=='/upgrade' else 8843)) for g in get)
    if route=='direct': assert not socks and not conn and all(a[2]=='192.0.2.10' or a[2]=='192.0.2.20' or a[2]=='127.0.0.1' for a in accepts), (accepts,conn,socks)
    else:
        assert conn==[[sources[a[2]],ips[a[0]],a[1]] for a in accepts],(conn,accepts)
        assert socks==[[c[0]] for c in conn],(socks,conn)
        used=[c[0] for c in conn]
        if route=='single': assert set(used)=={18102},used
        elif case.endswith('retry') or case=='locationless':
            pivot={'five-retry':3,'six-retry':3,'auth-retry':3,'locationless':1}[case]
            assert len(set(used))==2 and used==[used[0]]*pivot+[used[-1]]*(len(used)-pivot),used
        else: assert len(set(used))==1,used
    if status:
        assert not run.stdout and run.stderr.count('\n')==1
        error=json.loads(run.stderr)['error']; assert error['code']==status[1] and status[2] in error['message'],error
        payload=error
    else:
        assert not run.stderr and run.stdout.count('\n')==1
        entries=json.loads(run.stdout); assert len(entries)==(2 if mixed else 1),entries
        payload=entries if mixed else entries[0]
        first=entries[0]; named=url(A,start,tls=case!='upgrade')
        h,p,_,_=want[-2 if mixed else -1]; tail='#tail' if p.startswith('/finish') else ''
        endpoint_expected=None if route=='direct' else proxy_url(conn[-1][0])
        assert first['url']==named and first['proxy_rotations']==int(case.endswith('retry')),first
        assert first.get('proxy_url')==endpoint_expected,first
        if case=='private-mixed':
            assert set(first)=={'url','error','proxy_url','proxy_rotations'},first
            assert first['error']['code']=='blocked_target' and url(P,'/trap') in first['error']['message'],first
        else: assert first['content']=='M26 fixture content\n' and first['final_url']==url(h,p+tail),first
        if mixed:
            after=entries[1]
            assert after['url']==after['final_url']==url(B,'/plain') and after['content']=='M26 fixture content\n',after
            assert after['proxy_url']==endpoint_expected and after['proxy_rotations']==0,after
    print(json.dumps({'case':case,'route':route,'exit':run.returncode,'stream':'stderr' if status else 'stdout','json':payload,'accepts':accepts,'connect':conn,'proxy_accepts':socks,'get':get,'sni':sni}))
finally:
    fixture.terminate(); fixture.wait(timeout=5)
```

`run-lab.sh`

```bash
#!/bin/bash
set -euo pipefail
base=$(dirname "$(realpath "$0")")
binary=$(realpath "$1")
evidence=$(realpath -m "$2")
mkdir "$evidence"
for spec in cross:direct cross:single upgrade:direct upgrade:single auth:direct auth:single auth:pool auth-stdin:direct auth-retry:pool auth-relative:pool auth-fail:direct auth-fail:single auth-return:direct auth-mixed:pool private:direct private:pool private-mixed:pool opt-in:direct opt-in:pool five:direct five:single six:direct six:pool five-retry:pool six-retry:pool down:direct down:pool ftp:pool bad:pool locationless:direct locationless:pool; do
    case=${spec%:*}; route=${spec#*:}
    unshare -Urn sh -eu -c '
        ip link set lo up
        ip addr add 192.0.2.10/32 dev lo
        ip addr add 192.0.2.20/32 dev lo
        test "$(ip -o link show | wc -l)" = 1
        test -z "$(ip route show; ip -6 route show)"
        exec python3 "$@"
    ' sh "$base/accept.py" "$case" "$route" "$binary" "$evidence/$case-$route" | tee "$evidence/$case-$route.json"
done
```

</details>

## Decisions
- Test freeze uses existing package-boundary fixtures; the independent acceptance supplies the real cross-site DNS/TLS/private-route combination without privileged package-test setup. Preserve search's fixed host+port predicate and transport refusal (including terminal rotation semantics).
- `0477`: correct help assertions whose loose global matches did not require per-URL cap or nonforwarding; remove the stale `silent` obligation (not contract). Correct the egress reason assertion to ignore the URL wrapper and prove the actual guarded boundary with a local refusal. Its private/downgrade/credential/flat-retry coverage requests are assigned to artifact verification; caps, upgrade/downgrade and terminal local guard already have fetch boundary controls. Usage search via `git grep` will confirm remaining site-rule production consumers before removal.
- `0479`: fix the new hardcoded egress loopback listener by using ordinary local httptest servers on distinct ports, also pinning per-hop port refusal (without changing the separate host-refusal test). Shared guard on later hops and successful later authorities are exercised at the read boundary and lab; shared guard/authority code itself must not change.
- `0483` accept-path question: exercise the frozen row on actual correct help with only one redaction phrase, then verify composed help on the built artifact; no synthetic test of the test required.
- Source-return triage: preserve `TestReadPoolEntryRoutingFields`' terminal `redirect_blocked` and routing assertions, but correct its obsolete public-HTTP fixture to a genuinely forbidden Location in a separate tests return. Help's carried-over 'no silent destination change ever happens' is false when following cross-site; and `redirect_blocked`/target naming must distinguish malformed unrenderable and private blocked_target. Review source before either fix.
- Source design: drop site-only helpers (usage search found only read plus definitions). Use an explicit permissive read authority predicate, not a new shared default; search keeps its fixed predicate and the guard is unchanged. Keep manual hop loop and both existing Basic-auth paths. Fetch from the original argument, extract/render with the sanitized one, and resolve Location against a copy of the previous URL with userinfo unset.
- `0481`: the conjunction currently demands two phrasings of the same final_url redaction fact. Require one concise positive fact, not two, in a reviewed tests-only return before source. This is a new overconstraint of 0480, not a surviving runtime defect or a relaxation of the approved outcome.
- `0478` CLI portion not retained: near-kilobyte regex alternatives duplicate vocabulary and allow the negative verb to omit a destination entirely; complexity without reliably pinning the intended requirement. Ask for short positive phrase fragments tied to common concepts, and measure negative snippets. Egress fix retained and separately reviewed before redispatch.
- **Fixed in scope:** 0477 help false positives (0480/0482) and transport reason/port refusal fixture (0478/0480); 0479 hardcoded alias replaced by local distinct-port listeners; 0481 duplicate redaction wording collapsed; 0484 stale routing Location corrected (0486); interim ambiguous/overbroad help taxonomy corrected (0488). Each retained return reviewed before advancement.
- **Closed with evidence:** 0476/0477/0485/0487/0489 material coverage gaps are exercised in the case matrix above: cross-site TLS direct/proxy, guarded credentialed target including pool and no subsequent rotation in a mixed invocation, retry of a credentialed cross-site request with no Referer/replay and one rotation, relative after explicit Location, return to a previously credentialed origin with no inherited auth, mixed URL rendering and route metadata, locationless status retry, unusable credentialed Location and HTTPS downgrade. Shared transport predicate, private guard, and search redirect modes also passed the unchanged boundary controls; no further combination is needed to prove the shared invariants.
- **Closed with evidence:** tester 0490's routing-metadata question is not ambiguous under approved DESIGN §7: single failures are stderr error-only and gain no fields, while proxied stdout failure entries in multi-URL calls retain both. The six-retry single failure and private-mixed batch demonstrate both shapes. No handoff defect.
