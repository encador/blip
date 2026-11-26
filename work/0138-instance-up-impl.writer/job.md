---
agent: writer
files:
  - internal/instance/instance.go
  - internal/instance/settings.yml
  - internal/runtime/fake.go
  - internal/state/state.go
  - go.mod
  - go.sum
---

## Why

Task 3 of architect job 0123: `internal/instance` `up` — blocking
flock, embedded settings, the §9 decision table, the cold-start
sequence, `state.Save`. The frozen test suite (0137, already committed)
is the contract; it is red on this absent surface.

## Do

Make the frozen suite green. Files: `internal/instance/instance.go`
(new), `internal/instance/settings.yml` (new, `go:embed`ed),
`internal/state/state.go` (add `Save`), `internal/runtime/fake.go`
(add one hook), `go.mod`/`go.sum` (add `github.com/gofrs/flock`, the
DESIGN §12 pre-approved dependency; v0.13.2 is in the module cache).

Surface (the tests pin it):

- `Up(ctx, UpOptions, stdout, stderr) int`;
  `UpOptions{Runtime, Image string, Backend runtime.Backend}` (nil
  Backend → `runtime.Detect`).
- `DownOptions`/`Down` are task 4 — declare `DownOptions` only if the
  package needs it for symmetry; do not implement `Down`.

Behaviour (DESIGN §9–10 with the 2026-11-26 pins; the tests are the
fine print):

- **Lock**: blocking `gofrs/flock` on
  `$XDG_RUNTIME_DIR/blip/instance.lock`, falling back to
  `$TMPDIR/blip-$UID/` then `/tmp/blip-$UID/` (dir per candidate, file
  `instance.lock` inside). No timeout; held for the whole flow.
- **State**: read `$XDG_STATE_HOME/blip/instance.json` via
  `state.Load`/`state.DefaultPath`. Unreadable/malformed → 5
  `state_mismatch`. Incomplete: `url` set (Load already checks) but
  empty `container_id` or `backend` → 5 `state_mismatch`.
- **Decision table** (labels `com.blip.searxng=<uid>`, name
  `blip-searxng-<uid>`, from `os.Getuid()`):
  - no state file, no labelled container → cold start;
  - no state file, labelled container exists → 5 `adopt_refused`,
    message names `blip instance down`;
  - state ok: inspect the recorded id. Unlabelled (or otherwise not
    ours) → 5 `state_mismatch`; NotFound → labelled leftovers?
    labelled container that is not the recorded id → 5
    `state_mismatch`; no labelled → cold start (stale state);
  - port: the URL in state must equal the inspected published port →
    else 5 `state_mismatch`;
  - label compare **before** the healthy short-circuit:
    `com.blip.settings-sha256` ≠ sha256 of the embedded bytes →
    recreate; `com.blip.image` ≠ the image in effect (option or
    default `docker.io/searxng/searxng:2026.11.23-a7163d091`) →
    recreate;
  - running + healthz 2xx → 0, print the URL line (state's URL) to
    stdout, nothing else;
  - not running, or running but the poll hits its ceiling → stop,
    remove, cold start. A stopped container is **never** started.
- **Recreate** = stop (5 s), remove, then the cold-start sequence; a
  plain-text notice line per mutation on stderr.
- **Cold start**: compare the settings file
  (`$XDG_STATE_HOME/blip/settings.yml`, dirs 0700, file 0644) with the
  embedded bytes; write only on difference — never under a running
  container; pull (progress to stderr verbatim; failure → 4
  `pull_failed`, nothing created); create — `Spec` with the name, the
  image, HostPort 0 (the backend picks; Fake tests wire the port
  through `Fake.Publish`), `Env SEARXNG_SECRET` (crypto/rand, fresh
  every create, never written to any file), labels
  `com.blip.searxng`, `com.blip.image`, `com.blip.settings-sha256`
  (hex sha256 of the embedded bytes), `BindSource` the settings path
  and `BindTarget` `/etc/searxng/settings.yml`; start; inspect for
  the published port; poll
  `http://127.0.0.1:<port>/healthz` through
  `egress.NewWithTimeout(1s dial, …, "127.0.0.1")` +
  `egress.NewRequest` (the blip UA pin is automatic), 200 ms interval,
  30 s ceiling, the caller's ctx always honoured (ctx deadline < the
  ceiling wins), 2xx = ready; then `state.Save` (exit-5
  `settings_write`-class refusal if the state file cannot be
  written; message names instance.json) and print
  `http://127.0.0.1:<port>` to stdout — only that line. On readiness
  failure: stop, remove the container, 4 `start_failed` — a failed
  `up` leaves no container.
- **Error mapping** (single-line JSON object
  `{"error":{"code","message"}}` on stderr, the cli/failAs shape —
  reimplement the helper in this package): `no_runtime` 4 (nil
  Backend + Detect failure; message suggests `--url`, and names the
  runtime when `Runtime` was explicit), `pull_failed` 4,
  `start_failed` 4 (create, start, readiness ceiling),
  `runtime_error` 4 (list/inspect/stop/remove failing mid-flow),
  `adopt_refused` 5, `state_mismatch` 5, `settings_write` 5. Also:
  `Runtime` values other than empty/`auto`/`docker`/`podman`/
  `nerdctl` → 2 `invalid_flag` (the CLI passes the flag through; Up
  owns the value check).
- `state.Save(path, Instance)`: temp file in the same dir + rename,
  0600, the five keys.

`internal/runtime/fake.go`: add exactly
`func (f *Fake) Publish(port int)` — the next `Create` with a zero
`Spec.HostPort` publishes that port instead of the internal sequence
(one-shot; later zero-HostPort creates resume the sequence). This is
the hook the instance tests use to wire testutil's healthz server to
the port the flow will poll; nothing else in the Fake changes.

`internal/instance/settings.yml`: the DESIGN §10 YAML block verbatim
(comments included):

    use_default_settings: true

    general:
      instance_name: "blip"
      # wikipedia, wikidata, openstreetmap refuse to register without this
      contact_url: "https://example.invalid/contact"

    search:
      formats: [html, json]   # stock is [html] → 403 on format=json
      autocomplete: ""

    server:
      limiter: false
      public_instance: false
      image_proxy: false
      base_url: false

    outgoing:
      request_timeout: 3.0
      max_request_timeout: 10.0

The tests are frozen: if an assertion contradicts this spec, follow
the test (it transcribes the contract) and say so in your log.

## Read

- `internal/instance/instance_test.go`, `internal/state/state_test.go`
  — the frozen contract
- `work/0123-m6-instance.architect/job.md` — task 3
- `DESIGN.md` §9–§10, §12; DECISIONS 2026-11-26 entries
- `internal/runtime/runtime.go` (Backend, Detect, NotFound),
  `internal/runtime/fake.go`
- `internal/egress/egress.go` (`NewWithTimeout`, `NewRequest`)
- `internal/state/state.go`; `internal/cli/cli.go` (the `failAs` error
  object shape)

## Done when

- `go build ./... && go vet ./... && gofmt -l .` clean and
  `go test ./... -count=1` fully green (the whole tree — M1–M5 pins
  untouched)
- your log records what was implemented and any spec/test conflict
- no commits (the runner commits)

## Stop if

- a frozen case cannot be satisfied without contradicting DESIGN §9
  or the 2026-11-26 pins — report the exact case and the contradiction
