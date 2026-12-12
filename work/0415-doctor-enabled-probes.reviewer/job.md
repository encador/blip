---
agent: reviewer
files: []
---

## Why

Doctor removes both `--engines` and `--all-engines`: ordinary unknown flags (exit 2 `invalid_flag`, empty stdout, no HTTP) independently of `--probe`. Composed and per-command help agree; `--probe` is the only online option. Healthy online flow for both managed and user-managed URLs is direct `/healthz`, `/config`, the existing unrestricted JSON preflight, then exactly one probe per enabled `/config` entry in response order. No alternate allowlist or settings changes. Use the full advertised name for requests and exact unresponsive matching; only display is capped. Keep budgets, schema, diagnostics, exits, and ordinary offline `/healthz`-only behavior.

Measured: before source edits, only the four removed-flag cases and doctor help golden failed; both healthy fixtures (including a disposable managed record and injected runtime backend), offline and full-name pins passed. After source edits `task check`, the compiled CLI package doctor/help cases, and a local executable check passed. The executable check used loopback only and included an enabled engine carrying an unresponsive reason and a raw result (exit 5, count 1, no top-level problem). No managed live runtime was used. Existing search-layer tests still exercise the config/preflight/engine body bounds; those functions were not edited.

## Do

Review `1ec336807299c7b52a05a3aadce9bfd67441808d..f24788a287b78ccb6db3b8ad206b9a0e7f3dbabd` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0415-u8jq51do/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/doctor.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/doctor_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
