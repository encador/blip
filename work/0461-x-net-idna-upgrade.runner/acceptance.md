# M25 Task 2 — Local redirect acceptance replay

This is the runner's disposable artifact verifier, recorded here so the
architect can rebuild and rerun it on integration. It is not project test
setup. The lab sends only ordinary `read` requests to local fixtures. It
requires Linux, `unshare -Urn`, `ip`, Python 3, OpenSSL and GNU `timeout`.
It uses the existing `127.0.0.53` resolver entry (as on this host); it
never changes host files. It fails closed on different resolver setup or
if another interface or a default route is present. Do not substitute a
live destination. This replay is for Task 2, not Task 1's separate cases.

From the repository root at the integrated revision (build and scan
outside the network lab):

```bash
set -eu
root=$(mktemp -d /tmp/m25-task2.XXXXXX)
record=work/0461-x-net-idna-upgrade.runner/acceptance.md
task check
govulncheck -show verbose ./...
CGO_ENABLED=0 go build -mod=readonly -o "$root/blip" .
sha256sum "$root/blip"
go version -m "$root/blip"
awk '/^```python$/{copy=1;next} copy&&/^```$/{exit} copy{print}' "$record" > "$root/lab.py"
timeout --kill-after=5s 10m bash -ec '
  for case in allowed blocked; do
    unshare -Urn python3 -I "$1/lab.py" "$1/blip" "$case" "$1/$case"
  done
' _ "$root"
# Keep both result.json files (exit, payload/diagnostic, and socket/GET events)
# until evidence has been recorded, including when a check fails.
printf 'Lab evidence: %s/{allowed,blocked}/result.json\n' "$root"
```

Each invocation creates its own namespace, trust file, pool and event
state. The fixture listens before launching the CLI. All test services are
threads in that Python process and exit with it; there is no daemon to
retain. Remove the scratch directory after recording the results. A
namespace-local trusted TLS listener and DNS mapping for Lite are present
but never contacted. The two ordinary read cases use the default target
guard, a local TEST-NET mapping, `socks5h` endpoints and normal TLS
hostname verification. The verifier compares complete contact sequences,
not the random endpoint choice. It writes JSON evidence before assertions.

For an output comparison, build a second static artifact from the same
source with `git show d9c0e25:go.mod` and `git show d9c0e25:go.sum`
written as `$root/baseline.mod` and `$root/baseline.sum`, then
`CGO_ENABLED=0 go build -mod=readonly -modfile="$root/baseline.mod" -o "$root/blip-before" .`.
Run the same two ordinary cases in separate fresh directories and compare
exit/stdout/stderr, removing `proxy_url` from the successful JSON object
only (the winner is independently randomized).

## Verified fixture

```python
import hashlib
import json
import os
from pathlib import Path
import select
import socket
import socketserver
import ssl
import struct
import subprocess
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from threading import Thread

HOSTS = ("xn--bcher-kva.co.uk", "docs.xn--bcher-kva.co.uk",
         "xn--caf-dma.co.uk", "lite.duckduckgo.com")
IPS = ("192.0.2.10", "192.0.2.11", "192.0.2.20", "192.0.2.50")
DNS = dict(zip(HOSTS, IPS))
PORTS = (1080, 1081)
SOURCE = {1080: "192.0.2.100", 1081: "192.0.2.101"}
BODY = b"The same-site redirect reached the fixture content."
EVENTS = []


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def start(server):
    Thread(target=server.serve_forever, daemon=True).start()


class Resolver(socketserver.BaseRequestHandler):
    def handle(self):
        packet, sock = self.request
        end = 12
        labels = []
        while packet[end]:
            size = packet[end]
            labels.append(packet[end+1:end+1+size].decode("ascii"))
            end += size + 1
        name = ".".join(labels).lower()
        kind, klass = struct.unpack_from("!HH", packet, end + 1)
        EVENTS.append(("dns", name, kind))
        ip = DNS.get(name)
        answer = (struct.pack("!HHHIH4s", 0xc00c, 1, 1, 0, 4, socket.inet_aton(ip))
                  if ip and kind == klass == 1 else b"")
        header = struct.pack("!5H", 0x8180 if ip else 0x8183, 1, bool(answer), 0, 0)
        sock.sendto(packet[:2] + header + packet[12:end+5] + answer, self.client_address)


class Socks(socketserver.StreamRequestHandler):
    def handle(self):
        endpoint = self.server.server_address[1]
        EVENTS.append(("proxy", endpoint))
        self.request.settimeout(6)
        assert self.rfile.read(3) == b"\x05\x01\x00"
        self.wfile.write(b"\x05\x00")
        ver, operation, reserved, atyp = self.rfile.read(4)
        if (ver, operation, reserved, atyp) != (5, 1, 0, 1):
            EVENTS.append(("nonfixture-connect", endpoint, atyp))
            return
        ip = socket.inet_ntoa(self.rfile.read(4))
        port, = struct.unpack("!H", self.rfile.read(2))
        EVENTS.append(("connect", endpoint, atyp, ip, port))
        if ip not in IPS[:3] or port != 8443:
            return
        with socket.create_connection((ip, port), timeout=5,
                                      source_address=(SOURCE[endpoint], 0)) as origin:
            self.wfile.write(b"\x05\x00\x00\x01" + bytes(6))
            other = {origin: self.request, self.request: origin}
            while True:
                ready, _, _ = select.select(list(other), [], [], 10)
                if not ready:
                    return
                for src in ready:
                    data = src.recv(65536)
                    if not data:
                        return
                    other[src].sendall(data)


class Proxy(socketserver.ThreadingTCPServer):
    daemon_threads = True


class Origin(ThreadingHTTPServer):
    def get_request(self):
        conn, addr = super().get_request()
        EVENTS.append(("tcp", self.server_address[0], addr[0]))
        conn.settimeout(6)
        try:
            return TLS.wrap_socket(conn, server_side=True), addr
        except OSError as err:
            EVENTS.append(("tls-error", self.server_address[0], str(err)))
            conn.close()
            raise


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        ip = self.server.server_address[0]
        EVENTS.append(("get", ip, self.path, self.headers["Host"], self.headers["Referer"]))
        if ip == IPS[0] and self.path == "/start":
            self.send_response(302)
            self.send_header("Location", target)
            self.send_header("Content-Length", "0")
            self.end_headers()
        else:
            self.send_response(200)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Content-Length", str(len(BODY)))
            self.end_headers()
            self.wfile.write(BODY)


binary, case, scratch = sys.argv[1:]
assert Path(binary).is_absolute() and case in ("allowed", "blocked")
run = Path(scratch).resolve()
run.mkdir()  # Never reuse readiness, trust or event state.
assert [line.split()[1] for line in Path("/etc/resolv.conf").read_text().splitlines()
        if line.startswith("nameserver ")] == ["127.0.0.53"]
assert [link["ifname"] for link in json.loads(command("ip", "-j", "link", "show"))] == ["lo"]
command("ip", "link", "set", "lo", "up")
assert not command("ip", "route", "show", "default")
assert not command("ip", "-6", "route", "show", "default")
for ip in (*IPS, *SOURCE.values()):
    command("ip", "addr", "add", ip + "/32", "dev", "lo")
for name in ("empty", "home", "tmp"):
    (run / name).mkdir()
cert, key = run / "cert.pem", run / "key.pem"
with (run / "openssl.log").open("w") as log:
    subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
                    "-subj", "/CN=Blip disposable redirect fixture",
                    "-addext", "subjectAltName=" + ",".join("DNS:" + h for h in HOSTS),
                    "-keyout", key, "-out", cert], check=True, stdout=log, stderr=log)
TLS = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
TLS.load_cert_chain(cert, key)
TLS.set_servername_callback(lambda conn, name, _: EVENTS.append(("sni", name)))
allowed = case == "allowed"
initial = "https://bücher.co.uk:8443/start"
target = f"https://{HOSTS[1] if allowed else HOSTS[2]}:8443/{'content' if allowed else 'trap'}"
start(socketserver.UDPServer(("127.0.0.53", 53), Resolver))
for port in PORTS:
    start(Proxy(("127.0.0.1", port), Socks))
for i, ip in enumerate(IPS):
    start(Origin((ip, 443 if i == 3 else 8443), Handler))
pool = {p: f"socks5h://127.0.0.1:{p}" for p in PORTS}
(run / "pool").write_text("\n".join(pool.values()) + "\n")
args = ["timeout", "--foreground", "35s", binary, "read", "--proxies", str(run / "pool"), initial]
result = subprocess.run(args, capture_output=True, text=True, encoding="utf-8", env={
    "PATH": "/usr/bin:/bin", "HOME": str(run / "home"), "TMPDIR": str(run / "tmp"),
    "GODEBUG": "netdns=go", "SSL_CERT_FILE": str(cert), "SSL_CERT_DIR": str(run / "empty"),
})
record = dict(case=case, sha256=hashlib.sha256(Path(binary).read_bytes()).hexdigest(),
              argv=args, exit=result.returncode, stdout=result.stdout, stderr=result.stderr,
              events=EVENTS.copy())
(run / "result.json").write_text(json.dumps(record, ensure_ascii=False, indent=2) + "\n")


def events(kind):
    return [e[1:] for e in record["events"] if e[0] == kind]


contacts = events("proxy")
assert contacts, record
winner = contacts[0][0]
count = 2 if allowed else 1
assert contacts == [(winner,)] * count, record
assert events("connect") == [(winner, 1, ip, 8443) for ip in IPS[:count]], record
assert events("tcp") == [(ip, SOURCE[winner]) for ip in IPS[:count]], record
assert events("sni") == [(h,) for h in HOSTS[:count]], record
assert events("get") == [(ip, path, host + ":8443", None) for ip, path, host in
                         zip(IPS[:count], ("/start", "/content"), HOSTS[:count])], record
assert {name for name, _ in events("dns")} == set(HOSTS[:count]), record
assert not events("tls-error") and not events("nonfixture-connect"), record
if allowed:
    assert result.returncode == 0 and not result.stderr, record
    item, = json.loads(result.stdout)
    assert (item["url"], item["final_url"], item["content"], item["proxy_url"], item["proxy_rotations"]) == (
        initial, target, BODY.decode() + "\n", pool[winner], 0), record
else:
    assert result.returncode == 5 and not result.stdout, record
    assert json.loads(result.stderr) == {"error": {
        "code": "redirect_blocked", "message": f"hop to {target} is outside the named sites"}}, record
print(f"PASS {case}: exit={result.returncode}, selected={pool[winner]}, connects={events('connect')}, GETs={events('get')}")
```
