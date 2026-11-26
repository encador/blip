package cli_test

// `blip doctor` offline (DESIGN §8), frozen by job 0102 from architect job
// 0091 task 2. Every fixture fact here was measured through the real
// pipeline first (state.Load + encoding/json for the record, config.Resolve
// for the sources, search.Healthz against the testutil fake for the
// recording): the record ids below and the started_at bytes are the measured
// values, and started_at is the one the load→marshal round trip reproduces
// byte-identically (a trailing-zero fraction such as .50Z would be trimmed).

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/encador/blip/internal/testutil"
)

// The measured five-key state fixture. doctorStartedAt survives
// state.Load → json.Marshal byte-identically.
const (
	doctorContainerID = "9f2c1ad4b7e6"
	doctorBackend     = "docker"
	doctorVersion     = "1.0.0"
	doctorStartedAt   = `"2026-11-25T10:30:00Z"`
)

// doctorPayload is the offline payload's fields the frozen cases read.
type doctorPayload struct {
	OK        bool            `json:"ok"`
	URL       *string         `json:"url"`
	Source    *string         `json:"source"`
	Reachable bool            `json:"reachable"`
	Instance  json.RawMessage `json:"instance"`
	Problems  []doctorProblem `json:"problems"`
}

type doctorProblem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// doctorRecord renders the measured five-key state record for url, with the
// raw started_at bytes kept verbatim (encoding/json would render the parsed
// time, which is the point of the round-trip fixture).
func doctorRecord(t *testing.T, url string) string {
	t.Helper()
	quoted, err := json.Marshal(url)
	if err != nil {
		t.Fatalf("render the state url: %v", err)
	}
	return `{"url":` + string(quoted) +
		`,"container_id":"` + doctorContainerID +
		`","backend":"` + doctorBackend +
		`","version":"` + doctorVersion +
		`","started_at":` + doctorStartedAt + `}`
}

// writeDoctorState writes body at <dir>/blip/instance.json, the path the
// isolated XDG_STATE_HOME makes state.DefaultPath return.
func writeDoctorState(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "blip"), 0o755); err != nil {
		t.Fatalf("create state dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blip", "instance.json"), []byte(body), 0o600); err != nil {
		t.Fatalf("write state file: %v", err)
	}
}

// decodeDoctorRaw parses the single-line JSON doctor writes to stdout and
// returns its top-level keys as raw bytes, so a case can tell a null value
// from an omitted key.
func decodeDoctorRaw(t *testing.T, stdout string) map[string]json.RawMessage {
	t.Helper()
	line := strings.TrimSpace(stdout)
	if line == "" {
		t.Fatal("doctor wrote no payload to stdout")
	}
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("doctor payload must be a single JSON line: %q", stdout)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &payload); err != nil {
		t.Fatalf("doctor payload is not JSON: %q: %v", line, err)
	}
	return payload
}

// decodeDoctorPayload parses the payload into the fields the offline cases
// read, after the single-line JSON check.
func decodeDoctorPayload(t *testing.T, stdout string) doctorPayload {
	t.Helper()
	decodeDoctorRaw(t, stdout)
	var payload doctorPayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &payload); err != nil {
		t.Fatalf("doctor payload is not JSON: %q: %v", stdout, err)
	}
	return payload
}

// wantNullKey asserts the payload key is present and JSON null, not omitted.
func wantNullKey(t *testing.T, raw map[string]json.RawMessage, key string) {
	t.Helper()
	value, present := raw[key]
	if !present {
		t.Fatalf("payload omits %q; it must be present as null: %v", key, raw)
	}
	if string(bytes.TrimSpace(value)) != "null" {
		t.Fatalf("payload %q = %s, want null", key, value)
	}
}

// wantOneProblem asserts the payload carries exactly one problem entry with
// the wanted code.
func wantOneProblem(t *testing.T, payload doctorPayload, wantCode string) {
	t.Helper()
	if len(payload.Problems) != 1 {
		t.Fatalf("problems = %+v, want exactly one entry", payload.Problems)
	}
	if payload.Problems[0].Code != wantCode {
		t.Fatalf("problem code %q, want %q", payload.Problems[0].Code, wantCode)
	}
}

// Case 1 — offline healthy via --url: exit 0, the single-line payload in the
// frozen field order, no probe-only key in the bytes, empty stderr, and the
// fake recording exactly one request, to /healthz (no engine traffic
// offline). Case 5's pins (instance null, no problem, exit 0, no state file)
// ride the same fixture.
func TestDoctorOfflineHealthyViaFlag(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	// A canned /search: any stray engine traffic would be answered and, more
	// to the point, recorded below.
	s.RespondSearch("blip-doctor", nil, nil)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
	if code != 0 {
		t.Fatalf("doctor --url <fake>: exit code %d, want 0", code)
	}

	// The byte-exact offline line: the task freezes the struct order
	// ok, url, source, reachable, instance, version, limiter,
	// public_instance, problems, engines, so the offline keys appear as
	// ok,url,source,reachable,instance,problems.
	want := `{"ok":true,"url":"` + s.URL + `","source":"flag","reachable":true,"instance":null,"problems":[]}` + "\n"
	if out.String() != want {
		t.Fatalf("doctor payload:\n got: %q\nwant: %q", out.String(), want)
	}

	// The probe-only keys are absent from the emitted bytes, not merely
	// unset in a key set.
	for _, key := range []string{"version", "limiter", "public_instance", "engines"} {
		if strings.Contains(out.String(), `"`+key+`"`) {
			t.Fatalf("offline payload carries %q: %q", key, out.String())
		}
	}
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q", errb.String())
	}

	requests := s.Requests()
	if len(requests) != 1 {
		t.Fatalf("the fake recorded %d requests, want exactly one (/healthz, no engine traffic offline)", len(requests))
	}
	if requests[0].Path != "/healthz" {
		t.Fatalf("the one request was to %q, want /healthz", requests[0].Path)
	}
}

// Case 2 — source env: BLIP_SEARXNG_URL names the fake, no flags; exit 0,
// source "env", url the env value.
func TestDoctorSourceEnv(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	t.Setenv("BLIP_SEARXNG_URL", s.URL)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 0 {
		t.Fatalf("doctor with BLIP_SEARXNG_URL: exit code %d, want 0", code)
	}
	payload := decodeDoctorPayload(t, out.String())
	if payload.Source == nil || *payload.Source != "env" {
		t.Fatalf("source = %v, want \"env\"", payload.Source)
	}
	if payload.URL == nil || *payload.URL != s.URL {
		t.Fatalf("url = %v, want the env value %q", payload.URL, s.URL)
	}
}

// Case 3 — source state: a five-key file in the isolated XDG dir whose url
// points at the fake; exit 0, source "state", instance echoing the record
// with started_at byte-identical to the fixture's.
func TestDoctorSourceState(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	writeDoctorState(t, dir, doctorRecord(t, s.URL))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 0 {
		t.Fatalf("doctor with a usable state file: exit code %d, want 0", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	if payload.Source == nil || *payload.Source != "state" {
		t.Fatalf("source = %v, want \"state\"", payload.Source)
	}
	if payload.URL == nil || *payload.URL != s.URL {
		t.Fatalf("url = %v, want the state url %q", payload.URL, s.URL)
	}
	// The record verbatim: all five keys, started_at byte-identical (the
	// measured load→marshal round trip).
	if got, want := string(raw["instance"]), doctorRecord(t, s.URL); got != want {
		t.Fatalf("instance echo:\n got: %s\nwant: %s", got, want)
	}
}

// Case 4 — --url overrides state: the same five-key file plus --url <fake>
// → exit 0, source "flag", url the flag value, instance still echoing the
// record.
func TestDoctorFlagOverridesState(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	writeDoctorState(t, dir, doctorRecord(t, s.URL))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
	if code != 0 {
		t.Fatalf("doctor --url <fake> with a state file: exit code %d, want 0", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	if payload.Source == nil || *payload.Source != "flag" {
		t.Fatalf("source = %v, want \"flag\" (the flag outranks the state record)", payload.Source)
	}
	if payload.URL == nil || *payload.URL != s.URL {
		t.Fatalf("url = %v, want the flag value %q", payload.URL, s.URL)
	}
	if got, want := string(raw["instance"]), doctorRecord(t, s.URL); got != want {
		t.Fatalf("instance echo:\n got: %s\nwant: %s", got, want)
	}
}

// Case 5 — no state file: instance null, no problem, exit 0.
func TestDoctorNoStateFileInstanceNullNoProblem(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
	if code != 0 {
		t.Fatalf("doctor without a state file: exit code %d, want 0", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	wantNullKey(t, raw, "instance")
	payload := decodeDoctorPayload(t, out.String())
	if len(payload.Problems) != 0 {
		t.Fatalf("problems = %+v, want none (no state file is not a problem)", payload.Problems)
	}
}

// Cases 6 and 7 — an unusable state file: garbage bytes, and a record with
// no url key. Exit 5, problems exactly [{code:"state.invalid"}], instance
// null, the findings on stdout, stderr empty.
func TestDoctorUnusableStateFile(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"malformed", "garbage"},
		{"no url", `{"container_id":"` + doctorContainerID + `","backend":"` + doctorBackend + `","version":"` + doctorVersion + `","started_at":` + doctorStartedAt + `}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := isolateConfigEnv(t)
			writeDoctorState(t, dir, tc.body)

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "doctor")
			if code != 5 {
				t.Fatalf("doctor with an unusable state file: exit code %d, want 5", code)
			}
			raw := decodeDoctorRaw(t, out.String())
			payload := decodeDoctorPayload(t, out.String())
			wantOneProblem(t, payload, "state.invalid")
			wantNullKey(t, raw, "instance")
			if errb.Len() != 0 {
				t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
			}
		})
	}
}

// Case 8 — a five-key-shaped record whose url is "not a url": the state
// problem, exit 5, and zero requests recorded (no dial). url and source are
// not pinned.
func TestDoctorStateURLNotAURL(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	writeDoctorState(t, dir, doctorRecord(t, "not a url"))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 5 {
		t.Fatalf(`doctor with state url "not a url": exit code %d, want 5`, code)
	}
	payload := decodeDoctorPayload(t, out.String())
	wantOneProblem(t, payload, "state.invalid")
	if requests := s.Requests(); len(requests) != 0 {
		t.Fatalf("the fake recorded %d requests, want zero (an unusable state url must not dial): %+v", len(requests), requests)
	}
}

// Case 9 — unreachable: exit 4, payload reachable:false, ok:false on stdout,
// stderr empty (no error object; the findings are the payload).
func TestDoctorUnreachable(t *testing.T) {
	t.Run("closed server", func(t *testing.T) {
		isolateConfigEnv(t)
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		addr := l.Addr().String()
		l.Close()

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url", "http://"+addr)
		if code != 4 {
			t.Fatalf("doctor against a closed port: exit code %d, want 4", code)
		}
		payload := decodeDoctorPayload(t, out.String())
		if payload.OK {
			t.Fatalf("ok = true, want false on an unreachable instance")
		}
		if payload.Reachable {
			t.Fatalf("reachable = true, want false")
		}
		if errb.Len() != 0 {
			t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
		}
	})

	t.Run("healthz 404", func(t *testing.T) {
		isolateConfigEnv(t)
		s := testutil.Start(t)
		s.RespondHealthz(404)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
		if code != 4 {
			t.Fatalf("doctor with healthz 404: exit code %d, want 4", code)
		}
		payload := decodeDoctorPayload(t, out.String())
		if payload.OK {
			t.Fatalf("ok = true, want false when /healthz answers 404")
		}
		if payload.Reachable {
			t.Fatalf("reachable = true, want false")
		}
		if errb.Len() != 0 {
			t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
		}
	})
}

// Case 10 — nothing configured and no state file: exit 4, the no_url JSON
// error object on stderr, stdout empty.
func TestDoctorNothingConfiguredNoStateFile(t *testing.T) {
	isolateConfigEnv(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 4 {
		t.Fatalf("doctor unconfigured: exit code %d, want 4", code)
	}
	if out.Len() != 0 {
		t.Fatalf("doctor wrote a payload with nothing configured: %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, message := decodeErr(t, line)
	if errCode != "no_url" {
		t.Fatalf("error code %q, want %q", errCode, "no_url")
	}
	if !strings.Contains(message, "BLIP_SEARXNG_URL") || !strings.Contains(message, "blip instance up") {
		t.Fatalf("hint does not name both fixes: %q", message)
	}
}

// Case 11 — nothing configured plus a malformed state file: exit 5, the
// state problem is the diagnosis, and url/source are null, not omitted.
func TestDoctorNothingConfiguredMalformedState(t *testing.T) {
	dir := isolateConfigEnv(t)
	writeDoctorState(t, dir, "garbage")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 5 {
		t.Fatalf("doctor with nothing configured and a malformed state file: exit code %d, want 5", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	if payload.OK {
		t.Fatalf("ok = true, want false")
	}
	if payload.Reachable {
		t.Fatalf("reachable = true, want false (nothing was dialled)")
	}
	wantNullKey(t, raw, "url")
	wantNullKey(t, raw, "source")
	wantNullKey(t, raw, "instance")
	wantOneProblem(t, payload, "state.invalid")
}

// Cases 12–18 — argument errors: exit 2, invalid_flag.
func TestDoctorArgumentErrors(t *testing.T) {
	isolateConfigEnv(t)

	cases := []struct {
		name string
		args []string
	}{
		{"positional arg", []string{"doctor", "foo"}},
		{"engines without probe", []string{"doctor", "--engines", "a"}},
		{"all-engines without probe", []string{"doctor", "--all-engines"}},
		{"engines empty", []string{"doctor", "--engines", ""}},
		{"engines blank after trim", []string{"doctor", "--engines", " a ,, b"}},
		{"bad url", []string{"doctor", "--url=garbage"}},
		{"unknown flag", []string{"doctor", "--bogus"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.args...)
			if code != 2 {
				t.Fatalf("%v: exit code %d, want 2", tc.args, code)
			}
			line := strings.TrimSpace(errb.String())
			if strings.Count(line, "\n") != 0 {
				t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
			}
			errCode, _ := decodeErr(t, line)
			if errCode != "invalid_flag" {
				t.Fatalf("%v: error code %q, want %q", tc.args, errCode, "invalid_flag")
			}
		})
	}
}

// Case 19 — --help: exit 0, text on stdout (never JSON), naming --probe,
// --engines and --all-engines; stderr empty.
func TestDoctorHelp(t *testing.T) {
	isolateConfigEnv(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--help")
	if code != 0 {
		t.Fatalf("doctor --help: exit code %d, want 0", code)
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("doctor --help must be text, never JSON: %q", text)
	}
	for _, want := range []string{"--probe", "--engines", "--all-engines"} {
		if !strings.Contains(text, want) {
			t.Fatalf("doctor --help does not mention %q: %q", want, text)
		}
	}
	if errb.Len() != 0 {
		t.Fatalf("doctor --help wrote to stderr: %q", errb.String())
	}
}

// Job 0105 — pins adjudicated by the runner from review 0104. In the review's
// numbering these are cases 1–4; review case 5 (a state url of "http://") was
// discarded as a pure composition of case 8's usable-http(s) rule.

// Pin 1 (review case 1, expected values corrected) — a malformed state file
// plus a healthy --url: a non-url state problem does not suppress the
// diagnoses. Exit 5, exactly one state.invalid problem, url the flag value,
// source "flag", reachable true (the flag base is dialled), instance null,
// stderr empty, and the fake recorded exactly one request, to /healthz.
func TestDoctorMalformedStateWithHealthyFlagURL(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	writeDoctorState(t, dir, "garbage")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --url <fake> with a malformed state file: exit code %d, want 5", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	wantOneProblem(t, payload, "state.invalid")
	if payload.URL == nil || *payload.URL != s.URL {
		t.Fatalf("url = %v, want the flag value %q", payload.URL, s.URL)
	}
	if payload.Source == nil || *payload.Source != "flag" {
		t.Fatalf("source = %v, want \"flag\"", payload.Source)
	}
	if !payload.Reachable {
		t.Fatalf("reachable = false, want true (the usable flag base is dialled; the state problem rides the payload)")
	}
	wantNullKey(t, raw, "instance")
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
	requests := s.Requests()
	if len(requests) != 1 {
		t.Fatalf("the fake recorded %d requests, want exactly one (/healthz)", len(requests))
	}
	if requests[0].Path != "/healthz" {
		t.Fatalf("the one request was to %q, want /healthz", requests[0].Path)
	}
}

// Pin 2 (review finding 2) — a state url of "not a url" plus a healthy --url:
// the usable flag base is dialled and the state problem rides the payload.
// Exit 5, exactly one state.invalid problem, instance null, reachable true,
// and the fake recorded exactly one request, to /healthz. Expected to fail
// against the current code, which reports reachable:false and never dials.
func TestDoctorStateNotAURLWithHealthyFlagURL(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	writeDoctorState(t, dir, doctorRecord(t, "not a url"))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", s.URL)
	if code != 5 {
		t.Fatalf(`doctor --url <fake> with state url "not a url": exit code %d, want 5`, code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	wantOneProblem(t, payload, "state.invalid")
	wantNullKey(t, raw, "instance")
	if !payload.Reachable {
		t.Fatalf("reachable = false, want true (the usable flag base is dialled; the state problem rides the payload)")
	}
	requests := s.Requests()
	if len(requests) != 1 {
		t.Fatalf("the fake recorded %d requests, want exactly one (/healthz)", len(requests))
	}
	if requests[0].Path != "/healthz" {
		t.Fatalf("the one request was to %q, want /healthz", requests[0].Path)
	}
}

// Pin 3 (review case 2) — a passed empty --url is a bad value and must not
// fall through to the env: BLIP_SEARXNG_URL names a healthy fake, no state
// file, `doctor --url ""` → exit 2, invalid_flag, stdout empty, and the fake
// recorded zero requests.
func TestDoctorEmptyFlagURLDoesNotFallThroughToEnv(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	t.Setenv("BLIP_SEARXNG_URL", s.URL)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", "")
	if code != 2 {
		t.Fatalf("doctor --url \"\" with BLIP_SEARXNG_URL set: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("doctor wrote a payload for a bad --url: %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
	if requests := s.Requests(); len(requests) != 0 {
		t.Fatalf("the fake recorded %d requests, want zero (a bad --url must not resolve to the env): %+v", len(requests), requests)
	}
}

// Pin 4 (review case 3's pinnable half) — `doctor --probe --engines ""` with
// nothing else configured: exit 2, invalid_flag, stdout empty, zero requests
// (argument validation runs before the probe stub). Bare --probe's stub body
// is transitional and deliberately not pinned here.
func TestDoctorProbeEnginesEmpty(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--engines", "")
	if code != 2 {
		t.Fatalf("doctor --probe --engines \"\": exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("doctor wrote a payload for a bad --engines: %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
	if requests := s.Requests(); len(requests) != 0 {
		t.Fatalf("the fake recorded %d requests, want zero (argument validation runs before the probe stub): %+v", len(requests), requests)
	}
}

// Pin 5 (review case 4) — BLIP_SEARXNG_URL=garbage with no state file: a
// resolved but unusable base is unreachable-class. `doctor` → exit 4, a
// single-line payload on stdout with ok:false, url "garbage", source "env",
// reachable:false, problems [], instance null, stderr empty.
func TestDoctorUnusableEnvURL(t *testing.T) {
	isolateConfigEnv(t)
	t.Setenv("BLIP_SEARXNG_URL", "garbage")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 4 {
		t.Fatalf("doctor with BLIP_SEARXNG_URL=garbage: exit code %d, want 4", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	if payload.OK {
		t.Fatalf("ok = true, want false on an unusable base")
	}
	if payload.URL == nil || *payload.URL != "garbage" {
		t.Fatalf("url = %v, want %q", payload.URL, "garbage")
	}
	if payload.Source == nil || *payload.Source != "env" {
		t.Fatalf("source = %v, want \"env\"", payload.Source)
	}
	if payload.Reachable {
		t.Fatalf("reachable = true, want false (an unusable base is never dialled)")
	}
	if got := string(bytes.TrimSpace(raw["problems"])); got != "[]" {
		t.Fatalf("problems = %s, want []", got)
	}
	wantNullKey(t, raw, "instance")
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
}

// Pin 6 (review 0107's uncovered case, DESIGN §8's exit order) — a state url
// of "not a url" plus --url <closed port>: unreachable wins over problems.
// Exit 4 (not 5), one state.invalid problem riding an ok:false,
// reachable:false payload, url the flag value, source "flag", instance null,
// stderr empty (the findings are the payload).
func TestDoctorUnreachableWinsOverStateProblem(t *testing.T) {
	dir := isolateConfigEnv(t)
	writeDoctorState(t, dir, doctorRecord(t, "not a url"))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	l.Close()
	flagURL := "http://" + addr

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--url", flagURL)
	if code != 4 {
		t.Fatalf(`doctor --url <closed port> with state url "not a url": exit code %d, want 4 (unreachable wins over problems)`, code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload := decodeDoctorPayload(t, out.String())
	if payload.OK {
		t.Fatalf("ok = true, want false")
	}
	if payload.Reachable {
		t.Fatalf("reachable = true, want false (the closed port is never reachable)")
	}
	if payload.URL == nil || *payload.URL != flagURL {
		t.Fatalf("url = %v, want the flag value %q", payload.URL, flagURL)
	}
	if payload.Source == nil || *payload.Source != "flag" {
		t.Fatalf("source = %v, want \"flag\"", payload.Source)
	}
	wantOneProblem(t, payload, "state.invalid")
	wantNullKey(t, raw, "instance")
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
}
