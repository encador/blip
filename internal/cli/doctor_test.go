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
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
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

// writeDoctorState writes body at <dir>/instance.json, where dir is the
// isolated account-home fixture's fixed managed directory.
func writeDoctorState(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create state dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "instance.json"), []byte(body), 0o600); err != nil {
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

// Case 3 — source state: echo the five-key record of a verified managed
// instance, with started_at byte-identical to the fixture's.
func TestDoctorSourceState(t *testing.T) {
	isolateConfigEnv(t)
	s, port := testCLIStartHealthz(t)
	testCLIWithBackend(t, testCLIHealthyBackend(t, doctorContainerID, port))
	record, err := os.ReadFile(testCLIStatePath(t))
	if err != nil {
		t.Fatal(err)
	}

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
	if got, want := string(raw["instance"]), string(record); got != want {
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
	isolateConfigEnv(t)
	s, port := testCLIStartHealthz(t)
	testCLIWithBackend(t, testCLIHealthyBackend(t, doctorContainerID, port))
	if err := state.Save(testCLIStatePath(t), state.Instance{URL: "not a url", Backend: "fake", ContainerID: doctorContainerID, Version: cliDefaultImage}); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 5 {
		t.Fatalf(`doctor with state url "not a url": exit code %d, want 5`, code)
	}
	payload := decodeDoctorPayload(t, out.String())
	wantOneProblem(t, payload, "state.invalid")
	wantNullKey(t, decodeDoctorRaw(t, out.String()), "instance")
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

func TestDoctorRemovedFlags(t *testing.T) {
	for _, tc := range []struct {
		flag  string
		probe bool
	}{
		{"--engines", false},
		{"--all-engines", false},
		{"--engines", true},
		{"--all-engines", true},
	} {
		t.Run(tc.flag+"/probe="+strconv.FormatBool(tc.probe), func(t *testing.T) {
			isolateConfigEnv(t)
			s := startDoctorProbeFake(t)
			args := []string{"doctor", "--url", s.URL}
			if tc.probe {
				args = append(args, "--probe")
			}
			args = append(args, tc.flag)
			if tc.flag == "--engines" {
				args = append(args, doctorProbeEngineA)
			}
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 2 || out.Len() != 0 || len(s.Requests()) != 0 {
				t.Errorf("exit %d, stdout %q, requests %v; want exit 2, empty stdout, no HTTP", code, out.String(), s.Requests())
			}
			if code == 2 {
				errCode, msg := decodeErr(t, strings.TrimSpace(errb.String()))
				if errCode != "invalid_flag" || !strings.Contains(msg, "unknown flag: "+tc.flag) {
					t.Errorf("stderr = %q; want invalid_flag for unknown flag %s", errb.String(), tc.flag)
				}
			}
		})
	}
}

// Case 19 — --help: exit 0, text on stdout (never JSON), stderr empty.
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
	if !strings.Contains(text, "--probe") {
		t.Fatal("doctor --help does not mention --probe")
	}
	if errb.Len() != 0 {
		t.Fatalf("doctor --help wrote to stderr: %q", errb.String())
	}
}

// Case 2 of job 0289 (routing) — `doctor --help` prints doctor's own section,
// exit 0, stderr empty: the probe flag, and none of the header's Commands:
// block, which the composed document owns. Measured at this base: doctor's
// text still carries its own Commands: block and never appears inside
// `blip --help`, so the Commands: assertion is the one that reddens.
func TestDoctorHelpIsItsOwnSection(t *testing.T) {
	isolateConfigEnv(t)

	text := runHelp(t, "doctor", "--help")
	wantSectionUsage(t, "doctor --help", text, "doctor")
	if !strings.Contains(text, "--probe") {
		t.Fatalf("doctor --help does not mention --probe: %q", text)
	}
	if strings.Contains(text, "Commands:") {
		t.Fatalf("doctor --help carries a Commands: block, which the composed header owns: %q", text)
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
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)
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
	if calls := fake.Calls(); len(calls) != 0 {
		t.Fatalf("user-managed doctor called the runtime: %+v", calls)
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

// Job 0109 — the `--probe` cases from architect job 0091 task 3 (DESIGN §8).
// Every fixture fact here was measured through the real pipeline first
// (search.Config, search.Probe, search.Do and search.Healthz against the
// testutil fake, in the job's scratch module): the /config fixture decodes to
// version "2026.11.5", limiter.enabled true, public_instance false and the
// three engines in the order below; the canned /search body answers the
// preflight with q=blip-doctor, format=json and no engines param, and each
// probe with engines=<name>; an unresponsive entry names its engine and
// passes its reason through verbatim; the full-override handler serves
// /healthz, /config and /search by path and still records every request.

// The measured three-engine /config fixture the probe cases share: two
// enabled engines then a disabled one, in that /config order. The canned
// /search body carries two results and no unresponsive entry, so every
// enabled probe is ok:true results:2; the unresponsive fixture names the
// second engine with the reason below.
const (
	doctorProbeVersion   = "2026.11.5"
	doctorProbeLimiter   = true
	doctorProbePublic    = false
	doctorProbeEngineA   = "google"
	doctorProbeEngineB   = "duckduckgo"
	doctorProbeEngineOff = "wikipedia"
	doctorProbeResults   = 2
	doctorProbeReason    = "too many requests"
)

// doctorProbePayload is the --probe payload's fields the frozen cases read.
// The four /config-derived keys are pointers so a case can tell an absent key
// from a zero value; the offline doctorPayload struct is never edited to
// carry them.
type doctorProbePayload struct {
	OK             bool                `json:"ok"`
	URL            *string             `json:"url"`
	Source         *string             `json:"source"`
	Reachable      bool                `json:"reachable"`
	Instance       json.RawMessage     `json:"instance"`
	Version        *string             `json:"version"`
	Limiter        *bool               `json:"limiter"`
	PublicInstance *bool               `json:"public_instance"`
	Engines        []doctorProbeEngine `json:"engines"`
	Problems       []doctorProblem     `json:"problems"`
}

// doctorProbeEngine is one engines[] entry: {name, enabled, ok, results,
// error, latency_ms}, with error null when ok.
type doctorProbeEngine struct {
	Name      string  `json:"name"`
	Enabled   bool    `json:"enabled"`
	OK        bool    `json:"ok"`
	Results   int     `json:"results"`
	Error     *string `json:"error"`
	LatencyMS int     `json:"latency_ms"`
}

// doctorProbeConfigEngines is the measured /config engine list: two enabled
// engines then the disabled one.
func doctorProbeConfigEngines() []testutil.Engine {
	return []testutil.Engine{
		{Name: doctorProbeEngineA, Enabled: true},
		{Name: doctorProbeEngineB, Enabled: true},
		{Name: doctorProbeEngineOff, Enabled: false},
	}
}

// doctorProbeConfigBody renders the measured three-engine /config body.
func doctorProbeConfigBody() string {
	return testutil.ConfigBody(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
}

// doctorProbeSearchBody renders the measured canned /search body: two results
// and no unresponsive entry.
func doctorProbeSearchBody() string {
	return testutil.SearchBody("blip-doctor", testutil.Fill(doctorProbeResults), nil)
}

// startDoctorProbeFake is the healthy --probe fixture: /healthz 200, the
// three-engine /config, and one canned /search answer serving the preflight
// and every probe.
func startDoctorProbeFake(t *testing.T) *testutil.SearXNG {
	t.Helper()
	s := testutil.Start(t)
	s.RespondHealthz(200)
	s.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
	s.RespondSearch("blip-doctor", testutil.Fill(doctorProbeResults), nil)
	return s
}

// respondDoctorSearch is the measured canned /search answer with a chosen
// status and body: it serves the preflight and any probe.
func respondDoctorSearch(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		w.Write([]byte(body))
	}
}

// respondDoctorPaths is the measured full-override handler idiom: one
// handler answering /healthz, /config and /search by path, with the
// recording still capturing every request. The failure cases reuse it
// verbatim.
func respondDoctorPaths(s *testutil.SearXNG, healthzStatus, configStatus int, configBody string, searchAnswer http.HandlerFunc) {
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/healthz"):
			w.WriteHeader(healthzStatus)
		case strings.HasSuffix(r.URL.Path, "/config"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(configStatus)
			w.Write([]byte(configBody))
		default:
			searchAnswer(w, r)
		}
	})
}

// decodeDoctorProbePayload parses the probe payload after the single-line
// check and hands back the top-level raw keys too, so a case can tell absent
// from null from an empty array.
func decodeDoctorProbePayload(t *testing.T, stdout string) (doctorProbePayload, map[string]json.RawMessage) {
	t.Helper()
	raw := decodeDoctorRaw(t, stdout)
	var payload doctorProbePayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &payload); err != nil {
		t.Fatalf("doctor payload is not JSON: %q: %v", stdout, err)
	}
	return payload, raw
}

// wantDoctorProbeScalarKeys asserts version, limiter and public_instance are
// present in the emitted bytes (a case where /config was read).
func wantDoctorProbeScalarKeys(t *testing.T, raw map[string]json.RawMessage) {
	t.Helper()
	for _, key := range []string{"version", "limiter", "public_instance"} {
		if _, present := raw[key]; !present {
			t.Fatalf("payload omits %q although /config was read: %v", key, raw)
		}
	}
}

// wantNoDoctorProbeConfigKeys asserts the four /config-derived keys are
// absent from the emitted bytes (no /config was read).
func wantNoDoctorProbeConfigKeys(t *testing.T, raw map[string]json.RawMessage) {
	t.Helper()
	for _, key := range []string{"version", "limiter", "public_instance", "engines"} {
		if value, present := raw[key]; present {
			t.Fatalf("payload carries %q = %s without a /config read", key, value)
		}
	}
}

// wantDoctorProbeEnginesEmpty asserts engines is present as an empty array,
// never null and never omitted.
func wantDoctorProbeEnginesEmpty(t *testing.T, raw map[string]json.RawMessage) {
	t.Helper()
	value, present := raw["engines"]
	if !present {
		t.Fatalf("payload omits \"engines\"; it must be present as []: %v", raw)
	}
	if got := string(bytes.TrimSpace(value)); got != "[]" {
		t.Fatalf("engines = %s, want []", got)
	}
}

// wantDoctorProbeEngineNames asserts the engines entries name exactly want,
// in that order.
func wantDoctorProbeEngineNames(t *testing.T, engines []doctorProbeEngine, want ...string) {
	t.Helper()
	if len(engines) != len(want) {
		t.Fatalf("engines = %+v, want %d entries (%v)", engines, len(want), want)
	}
	for i, name := range want {
		if engines[i].Name != name {
			t.Fatalf("engines[%d].name = %q, want %q (engines = %+v)", i, engines[i].Name, name, engines)
		}
	}
}

// wantOneDoctorProbeProblem asserts the payload carries exactly one problem
// entry with the wanted code.
func wantOneDoctorProbeProblem(t *testing.T, payload doctorProbePayload, wantCode string) {
	t.Helper()
	if len(payload.Problems) != 1 {
		t.Fatalf("problems = %+v, want exactly one entry", payload.Problems)
	}
	if payload.Problems[0].Code != wantCode {
		t.Fatalf("problem code %q, want %q", payload.Problems[0].Code, wantCode)
	}
}

// doctorProbeRecorded returns the recorded per-engine probe requests (the
// /search requests carrying an engines param, never the preflight) and their
// engines values in order.
func doctorProbeRecorded(t *testing.T, s *testutil.SearXNG) (probes []testutil.Request, engineNames []string) {
	t.Helper()
	for _, r := range s.Requests() {
		if !strings.HasSuffix(r.Path, "/search") {
			continue
		}
		if _, present := r.Params["engines"]; !present {
			continue
		}
		probes = append(probes, r)
		engineNames = append(engineNames, r.Params.Get("engines"))
	}
	return probes, engineNames
}

// Case 1 — probe healthy: healthz 200, the three-engine /config and a canned
// /search answering results → exit 0, single-line JSON on stdout, stderr
// empty, version/limiter/public_instance echoing /config, and engines with
// exactly the two enabled entries in /config order, each {name,
// enabled:true, ok:true, results:2, error:null, latency_ms>=0} in that key
// order in the bytes.
func TestDoctorProbeHealthy(t *testing.T) {
	for _, tc := range []struct {
		source                string
		first, disabled, last string
	}{
		{"flag", doctorProbeEngineA, doctorProbeEngineOff, doctorProbeEngineB},
		{"state", "github", "duckduckgo", "google cse"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			isolateConfigEnv(t)
			s, port := testCLIStartHealthz(t)
			s.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, []testutil.Engine{
				{Name: tc.first, Enabled: true},
				{Name: tc.disabled, Enabled: false},
				{Name: tc.last, Enabled: true},
			})
			s.RespondSearch("blip-doctor", testutil.Fill(doctorProbeResults), nil)
			args := []string{"doctor", "--probe"}
			if tc.source == "state" {
				testCLIWithBackend(t, testCLIHealthyBackend(t, doctorContainerID, port))
			} else {
				args = append(args, "--url", s.URL)
			}
			var out, errb bytes.Buffer
			if code := runCLI(t, &out, &errb, args...); code != 0 || errb.Len() != 0 {
				t.Fatalf("doctor --probe: exit %d, stdout %q, stderr %q; want exit 0 and empty stderr", code, out.String(), errb.String())
			}
			payload, raw := decodeDoctorProbePayload(t, out.String())
			if payload.Source == nil || *payload.Source != tc.source || !payload.OK || !payload.Reachable || string(raw["problems"]) != "[]" {
				t.Fatalf("want a healthy diagnosis with source %q: %s", tc.source, out.String())
			}
			wantNames := []string{tc.first, tc.last}
			wantHealthyDoctorProbe(t, payload, raw, wantNames)
			wantDoctorProbeTrace(t, s.Requests(), wantNames...)
		})
	}
}

func wantHealthyDoctorProbe(t *testing.T, payload doctorProbePayload, raw map[string]json.RawMessage, wantNames []string) {
	t.Helper()
	if payload.Version == nil || *payload.Version != doctorProbeVersion {
		t.Fatalf("version = %v, want the /config value %q", payload.Version, doctorProbeVersion)
	}
	if payload.Limiter == nil || *payload.Limiter != doctorProbeLimiter {
		t.Fatalf("limiter = %v, want the /config limiter.enabled value %v", payload.Limiter, doctorProbeLimiter)
	}
	if payload.PublicInstance == nil || *payload.PublicInstance != doctorProbePublic {
		t.Fatalf("public_instance = %v, want the /config value %v", payload.PublicInstance, doctorProbePublic)
	}
	wantDoctorProbeEngineNames(t, payload.Engines, wantNames...)

	// The per-entry key order in the emitted bytes, and the measured entry
	// values: enabled and ok true, the canned result count, error null.
	var entries []json.RawMessage
	if err := json.Unmarshal(raw["engines"], &entries); err != nil {
		t.Fatalf("engines is not a JSON array: %v", err)
	}
	if len(entries) != len(payload.Engines) {
		t.Fatalf("engines raw entries = %d, want %d", len(entries), len(payload.Engines))
	}
	for i, name := range wantNames {
		entry := payload.Engines[i]
		if !entry.Enabled || !entry.OK {
			t.Fatalf("engines[%d] = %+v, want enabled:true ok:true", i, entry)
		}
		if entry.Results != doctorProbeResults {
			t.Fatalf("engines[%d].results = %d, want the canned result count %d", i, entry.Results, doctorProbeResults)
		}
		if entry.Error != nil {
			t.Fatalf("engines[%d].error = %q, want null on an ok probe", i, *entry.Error)
		}
		if entry.LatencyMS < 0 {
			t.Fatalf("engines[%d].latency_ms = %d, want >= 0", i, entry.LatencyMS)
		}
		want := `{"name":"` + name + `","enabled":true,"ok":true,"results":` +
			strconv.Itoa(doctorProbeResults) + `,"error":null,"latency_ms":`
		if !strings.HasPrefix(string(entries[i]), want) {
			t.Fatalf("engines[%d] key order:\n got: %s\nwant prefix: %s", i, entries[i], want)
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(entries[i], &keys); err != nil {
			t.Fatalf("engines[%d] is not JSON: %v", i, err)
		}
		if len(keys) != 6 {
			t.Fatalf("engines[%d] carries %d keys, want exactly the six frozen ones: %v", i, len(keys), keys)
		}
	}
}

// wantDoctorProbeTrace expects /healthz, /config, an unrestricted JSON
// preflight, then one /search for each enabled engine, in advertised order.
func wantDoctorProbeTrace(t *testing.T, requests []testutil.Request, names ...string) {
	t.Helper()
	paths := []string{"/healthz", "/config", "/search"}
	queries := []url.Values{nil, nil, {"q": {"blip-doctor"}, "format": {"json"}}}
	for _, name := range names {
		paths = append(paths, "/search")
		queries = append(queries, url.Values{"q": {"blip-doctor"}, "format": {"json"}, "engines": {name}})
	}
	wantDoctorTrace(t, requests, paths, queries)
}

// Case 3 — an engine in unresponsive_engines: that entry is ok:false with the
// reason verbatim, exit 5, and the other engine's entry is unaffected.
func TestDoctorProbeEngineUnresponsive(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	s.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
	s.RespondSearch("blip-doctor", testutil.Fill(doctorProbeResults), [][]string{{doctorProbeEngineB, doctorProbeReason}})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with an unresponsive engine: exit code %d, want 5", code)
	}
	payload, _ := decodeDoctorProbePayload(t, out.String())
	wantDoctorProbeEngineNames(t, payload.Engines, doctorProbeEngineA, doctorProbeEngineB)

	failed := payload.Engines[1]
	if failed.OK {
		t.Fatalf("engines[1] = %+v, want ok:false (the engine is in unresponsive_engines)", failed)
	}
	if failed.Error == nil {
		t.Fatalf("engines[1].error is null, want the unresponsive reason verbatim %q", doctorProbeReason)
	}
	if *failed.Error != doctorProbeReason {
		t.Fatalf("engines[1].error = %q, want the reason verbatim %q", *failed.Error, doctorProbeReason)
	}

	healthy := payload.Engines[0]
	if !healthy.OK || healthy.Results != doctorProbeResults || healthy.Error != nil {
		t.Fatalf("engines[0] = %+v, want the other engine unaffected (ok:true, results:%d, error null)", healthy, doctorProbeResults)
	}
}

// Case 4 — an engine with 0 results and no unresponsive entry: that entry is
// ok:true results:0, exit 0 (data, not a failure).
func TestDoctorProbeEngineZeroResults(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(200)
	s.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
	s.RespondSearch("blip-doctor", nil, nil)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 0 {
		t.Fatalf("doctor --probe with zero results: exit code %d, want 0 (0 results is data, not a failure)", code)
	}
	payload, _ := decodeDoctorProbePayload(t, out.String())
	wantDoctorProbeEngineNames(t, payload.Engines, doctorProbeEngineA, doctorProbeEngineB)
	for i, entry := range payload.Engines {
		if !entry.OK || entry.Results != 0 || entry.Error != nil {
			t.Fatalf("engines[%d] = %+v, want ok:true results:0 error null (0 results with no unresponsive entry is data)", i, entry)
		}
	}
}

// Case 5 — a disabled engine is not probed by default: engines carries only
// the two enabled entries, and no recorded request names the disabled engine.
func TestDoctorProbeDisabledEngineNotProbed(t *testing.T) {
	isolateConfigEnv(t)
	s := startDoctorProbeFake(t)

	var out, errb bytes.Buffer
	runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	payload, _ := decodeDoctorProbePayload(t, out.String())
	wantDoctorProbeEngineNames(t, payload.Engines, doctorProbeEngineA, doctorProbeEngineB)

	_, engineNames := doctorProbeRecorded(t, s)
	for _, name := range engineNames {
		if name == doctorProbeEngineOff {
			t.Fatalf("a request names the disabled engine %q: %v", doctorProbeEngineOff, engineNames)
		}
	}
}

// Case 11 — preflight 403: exit 5, problems exactly settings.formats,
// engines [] present, version/limiter/public_instance present (the /config
// read succeeded), no probe request recorded.
func TestDoctorProbePreflightForbidden(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, doctorProbeConfigBody(), respondDoctorSearch(403, ""))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with a 403 preflight: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "settings.formats")
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)
	if probes, _ := doctorProbeRecorded(t, s); len(probes) != 0 {
		t.Fatalf("a preflight failure recorded %d probe requests, want none: %+v", len(probes), probes)
	}
}

// Case 12 — preflight 500: likewise, but problems exactly search.unavailable.
func TestDoctorProbePreflightServerError(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, doctorProbeConfigBody(), respondDoctorSearch(500, ""))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with a 500 preflight: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "search.unavailable")
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)
	if probes, _ := doctorProbeRecorded(t, s); len(probes) != 0 {
		t.Fatalf("a preflight failure recorded %d probe requests, want none: %+v", len(probes), probes)
	}
}

// Case 13 — preflight 200 whose body is unusable as a search response (no
// results key): likewise search.unavailable, engines [], no probe requests.
func TestDoctorProbePreflightUnusableBody(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, doctorProbeConfigBody(), respondDoctorSearch(200, `{"query":"blip-doctor"}`))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with an unusable preflight body: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "search.unavailable")
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)
	if probes, _ := doctorProbeRecorded(t, s); len(probes) != 0 {
		t.Fatalf("an unusable preflight body recorded %d probe requests, want none: %+v", len(probes), probes)
	}
}

// Case 14 — /config 404: exit 5, problems exactly config.unreadable,
// reachable:true, the four keys version/limiter/public_instance/engines
// absent from the emitted bytes, stderr empty.
func TestDoctorProbeConfigNotFound(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 404, "", respondDoctorSearch(200, doctorProbeSearchBody()))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with /config answering 404: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "config.unreadable")
	if !payload.Reachable {
		t.Fatalf("reachable = false, want true (healthz answered; only /config failed)")
	}
	wantNoDoctorProbeConfigKeys(t, raw)
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
}

// Case 15 — /config malformed JSON: likewise.
func TestDoctorProbeConfigMalformed(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, "garbage", respondDoctorSearch(200, doctorProbeSearchBody()))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with a malformed /config: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "config.unreadable")
	if !payload.Reachable {
		t.Fatalf("reachable = false, want true (healthz answered; only /config failed)")
	}
	wantNoDoctorProbeConfigKeys(t, raw)
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
}

// Case 16 — /config 200 {"engines": []}: usable with zero candidates → exit
// 0, engines [] present in the bytes, version/limiter/public_instance
// present, and the recording is /healthz, /config, the one preflight /search
// and nothing else (the preflight runs unconditionally).
func TestDoctorProbeConfigEmptyEngineList(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, `{"engines": []}`, respondDoctorSearch(200, doctorProbeSearchBody()))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 0 {
		t.Fatalf("doctor --probe with an empty /config engine list: exit code %d, want 0", code)
	}
	_, raw := decodeDoctorProbePayload(t, out.String())
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)

	requests := s.Requests()
	if len(requests) != 3 {
		t.Fatalf("the fake recorded %d requests, want exactly /healthz, /config and the preflight /search: %+v", len(requests), requests)
	}
	for i, want := range []string{"/healthz", "/config", "/search"} {
		if requests[i].Path != want {
			t.Fatalf("request[%d] path = %q, want %q (sequence: %+v)", i, requests[i].Path, want, requests)
		}
	}
	if enginesParam, present := requests[2].Params["engines"]; present {
		t.Fatalf("the one /search request carries engines = %v; with zero candidates it must be the preflight", enginesParam)
	}
}

// Case 17 — unreachable plus --probe: healthz 404 → exit 4, payload
// reachable:false ok:false, the four probe-only keys absent (no /config was
// read), no /config request recorded, stderr empty.
func TestDoctorProbeUnreachable(t *testing.T) {
	isolateConfigEnv(t)
	s := startDoctorProbeFake(t)
	s.RespondHealthz(404)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 4 {
		t.Fatalf("doctor --probe with healthz 404: exit code %d, want 4", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	if payload.Reachable {
		t.Fatalf("reachable = true, want false")
	}
	if payload.OK {
		t.Fatalf("ok = true, want false")
	}
	wantNoDoctorProbeConfigKeys(t, raw)
	for _, r := range s.Requests() {
		if strings.HasSuffix(r.Path, "/config") {
			t.Fatalf("a /config request was recorded against an unreachable instance: %+v", s.Requests())
		}
	}
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
}

// Case 18 — malformed state plus a healthy probe: exit 5, the offline
// state.invalid problem rides the probe payload (problems exactly
// [{code:"state.invalid"}]), the four probe-only keys present and populated
// (a healthy probe ran), ok:false.
func TestDoctorProbeMalformedStateWithHealthyProbe(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := startDoctorProbeFake(t)
	writeDoctorState(t, dir, "garbage")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with a malformed state file: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "state.invalid")
	if payload.OK {
		t.Fatalf("ok = true, want false (a state problem rides the payload)")
	}
	wantDoctorProbeScalarKeys(t, raw)
	if payload.Version == nil || *payload.Version != doctorProbeVersion {
		t.Fatalf("version = %v, want the /config value %q", payload.Version, doctorProbeVersion)
	}
	if payload.Limiter == nil || *payload.Limiter != doctorProbeLimiter {
		t.Fatalf("limiter = %v, want the /config limiter.enabled value %v", payload.Limiter, doctorProbeLimiter)
	}
	if payload.PublicInstance == nil || *payload.PublicInstance != doctorProbePublic {
		t.Fatalf("public_instance = %v, want the /config value %v", payload.PublicInstance, doctorProbePublic)
	}
	wantDoctorProbeEngineNames(t, payload.Engines, doctorProbeEngineA, doctorProbeEngineB)
}

// Job 0112 — two pins adjudicated by the runner from review 0111 of the
// `--probe` diff (d2d0db3..34cb7b8): the review's accepted finding as one
// representative, and its uncovered case 3. Three further uncovered cases
// were discarded as pure compositions.

// Pin 1 (review finding, runner-adjudicated representative) — the --probe
// analog of TestDoctorNothingConfiguredMalformedState: a malformed state file,
// nothing else configured (no env, no flag) and a healthy fake started so any
// stray dial would be recorded. `doctor --probe` → exit 5, payload on stdout
// carrying exactly one state.invalid problem, reachable:false, ok:false, url
// and source null (present, not omitted), the four probe-only keys absent from
// the bytes (no /config was read — nothing was dialled), stderr empty, and the
// fake recorded zero requests. With no dial, a state finding is exit 5 whether
// or not --probe was passed; 4 is for an unreachable instance. Expected to
// fail against the current code, whose `case *probe:` branch takes !probing to
// exit 4 (the observed exit).
func TestDoctorProbeNothingConfiguredMalformedState(t *testing.T) {
	dir := isolateConfigEnv(t)
	s := startDoctorProbeFake(t)
	writeDoctorState(t, dir, "garbage")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe")
	if code != 5 {
		t.Fatalf("doctor --probe with nothing configured and a malformed state file: exit code %d, want 5 (a no-dial state finding is 5, not 4)", code)
	}
	raw := decodeDoctorRaw(t, out.String())
	payload, rawProbe := decodeDoctorProbePayload(t, out.String())
	if payload.OK {
		t.Fatalf("ok = true, want false")
	}
	if payload.Reachable {
		t.Fatalf("reachable = true, want false (nothing was dialled)")
	}
	wantNullKey(t, raw, "url")
	wantNullKey(t, raw, "source")
	wantOneDoctorProbeProblem(t, payload, "state.invalid")
	wantNoDoctorProbeConfigKeys(t, rawProbe)
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
	if requests := s.Requests(); len(requests) != 0 {
		t.Fatalf("the fake recorded %d requests, want zero (a no-dial run must not dial): %+v", len(requests), requests)
	}
}

// Job 0115 — one pin, the follow-on of architect job 0091 task 3. DESIGN §8's
// contract line: the preflight owns body usability under M2's results-key
// rules, which are two steps — the resultsValue probe (present, non-null,
// exact lowercase spelling) and the unmarshal of the raw value into the
// results list (search.Do's step). search.Preflight today does only the
// probe, so a 2xx body whose results value is present and non-null but
// wrongly shaped passes it. Measured in the job's scratch module
// (/tmp/0115): against a fake serving 200 {"results":5} today's preflight
// returns nil, the doctor run that follows records one per-engine probe per
// enabled engine, and each of those entries carries its own unmarshal
// failure (`search: unusable /search response: json: cannot unmarshal number
// into Go struct field .results of type []jsontext.Value`) with problems [].
// With the unmarshal step appended to the scratch copy of Preflight the same
// run exits 5 with problems exactly [{code:"search.unavailable"}], engines
// [], the three /config scalars present and no probe request recorded, so
// every assertion below is satisfiable.

// Case 1 — preflight 200 with a wrongly-shaped results value: the results key
// present, non-null, but not a list → exit 5, problems exactly
// [{code:"search.unavailable"}], engines [] present, version/limiter/
// public_instance present (the /config read succeeded), stderr empty, and the
// fake recorded zero per-engine probe requests (a preflight failure aborts
// before probes). Expected to fail against the current code, whose preflight
// stops at the results-key probe and lets the body through.
func TestDoctorProbePreflightWrongShapeResults(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, doctorProbeConfigBody(), respondDoctorSearch(200, `{"results":5}`))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with a wrongly-shaped preflight results value: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "search.unavailable")
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
	if probes, engineNames := doctorProbeRecorded(t, s); len(probes) != 0 {
		t.Fatalf("a wrongly-shaped preflight body recorded %d probe requests (engines %v), want none: %+v", len(probes), engineNames, probes)
	}
}

// Job 0118 — one pin, the accepted finding of review 0117 on the follow-on of
// architect job 0091 task 3. DESIGN §8's contract line puts body usability
// under M2's results-key rules and names search.Do's step for the unmarshal,
// which in search.Do is the decode of the raw results value into the results
// list ([]rawResult); an entry-level type error there is KindUnreachable. The
// shipped guard decodes into []json.RawMessage instead, so a 2xx body whose
// results key is present, non-null and a list, but whose entries no search
// result can be, passes the preflight while search.Do rejects the same body.
// Measured in the job's scratch module (/tmp/0118): against a fake serving 200
// {"results":[1,"x"]} today's search.Preflight returns nil and search.Do
// returns unreachable; the doctor run that follows exits 0 with both enabled
// engines ok:true results:2 and two per-engine probe requests recorded. With
// the guard's target changed to []rawResult in the scratch copy of Preflight
// the same run exits 5 with problems exactly [{code:"search.unavailable"}],
// engines [], the three /config scalars present and no probe request recorded,
// so every assertion below is satisfiable.

// Case 1 — preflight 200 with wrongly-shaped results entries: the results key
// present, non-null, a list, but entries a search.Do results decode rejects →
// exit 5, problems exactly [{code:"search.unavailable"}], engines [] present,
// version/limiter/public_instance present (the /config read succeeded), stderr
// empty, and the fake recorded zero per-engine probe requests (a preflight
// failure aborts before probes). Expected to fail against the current code,
// whose guard accepts any JSON entries.
func TestDoctorProbePreflightWrongShapeEntries(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	respondDoctorPaths(s, 200, 200, doctorProbeConfigBody(), respondDoctorSearch(200, `{"results":[1,"x"]}`))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL)
	if code != 5 {
		t.Fatalf("doctor --probe with wrongly-shaped preflight results entries: exit code %d, want 5", code)
	}
	payload, raw := decodeDoctorProbePayload(t, out.String())
	wantOneDoctorProbeProblem(t, payload, "search.unavailable")
	wantDoctorProbeEnginesEmpty(t, raw)
	wantDoctorProbeScalarKeys(t, raw)
	if errb.Len() != 0 {
		t.Fatalf("doctor wrote to stderr: %q (the findings are the payload)", errb.String())
	}
	if probes, engineNames := doctorProbeRecorded(t, s); len(probes) != 0 {
		t.Fatalf("an entry-wrong preflight body recorded %d probe requests (engines %v), want none: %+v", len(probes), engineNames, probes)
	}
}

// The doctor section's facts, frozen by job 0295 (task 2 of
// work/0287-agent-help.architect/job.md): the existing diagnosis content is
// folded into the section, the findings-are-the-payload line (stdout JSON on
// failing diagnoses too), and its exit codes. One row per fact; see
// helpFactCase.
// Measured at this base: the diagnosis and exit-code rows are already carried
// by the section task 1 folded in (green, regression pins); the
// findings-are-the-payload row reddens — the section never names stdout, JSON
// or the findings.
func TestDoctorHelpContent(t *testing.T) {
	isolate(t)
	args := []string{"doctor", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name: "diagnosis content folded in",
			args: args,
			want: []string{"diagnose", "/healthz", "--probe"},
		},
		{
			name: "findings are the payload",
			args: args,
			want: []string{"stdout", "JSON", "findings"},
			wantAny: [][]string{
				{"failing", "failure", "problems found", "even when"},
			},
		},
		{
			name:  "exit codes",
			args:  args,
			codes: []string{"0", "4", "5"},
		},
	})
}

// Keep the M14 identity pins for enabled engines: only the display name
// is capped. The request and unresponsive match use the full /config name.

// doctorIdentityPrefixRunes is the 500-rune prefix A and B share: not an
// advertised name, and the display value both candidates cap to.
const doctorIdentityPrefixRunes = 500

// doctorIdentityReasonRunes is the measured unresponsive reason every
// per-engine reply carries: 501 copies of 界, one rune over the echo cap.
const doctorIdentityReasonRunes = 501

// startDoctorIdentityFake is the M14 identity fixture: /healthz 204, a
// two-enabled-engine /config whose names share the 500-rune prefix, and
// /search answers split by request: the preflight
// (no engines key) gets results [] and no failures; every per-engine reply gets
// results [] with one unresponsive entry naming the full A and the 501-rune
// reason, B's request included.
func startDoctorIdentityFake(t *testing.T, nameA, nameB, reason string) *testutil.SearXNG {
	t.Helper()
	s := testutil.Start(t)
	configBody := testutil.ConfigBody("", false, false, []testutil.Engine{
		{Name: nameA, Enabled: true},
		{Name: nameB, Enabled: true},
	})
	respondDoctorPaths(s, 204, 200, configBody, func(w http.ResponseWriter, r *http.Request) {
		var unresponsive [][]string
		if r.URL.Query().Has("engines") {
			unresponsive = [][]string{{nameA, reason}}
		}
		respondDoctorSearch(200, testutil.SearchBody("blip-doctor", nil, unresponsive))(w, r)
	})
	return s
}

// doctorIdentityRow is one expected engines[] row; err is "" for an explicit
// JSON null, any other value is the exact error text the row must carry.
type doctorIdentityRow struct {
	ok  bool
	err string
}

// equalQuery reports whether two decoded queries match, treating a nil map and
// an empty one as the same.
func equalQuery(a, b url.Values) bool {
	if len(a) != len(b) {
		return false
	}
	for key, want := range b {
		got, present := a[key]
		if !present || len(got) != len(want) {
			return false
		}
		for i := range want {
			if got[i] != want[i] {
				return false
			}
		}
	}
	return true
}

// wantDoctorTrace compares the recorded requests with the wanted paths and
// decoded queries. Diagnostics report engines values by rune count, so a
// 500-rune name is never dumped.
func wantDoctorTrace(t *testing.T, requests []testutil.Request, wantPaths []string, wantQueries []url.Values) {
	t.Helper()
	if len(requests) != len(wantPaths) {
		t.Fatalf("%d requests, want %d (%v)", len(requests), len(wantPaths), wantPaths)
	}
	for i, wantPath := range wantPaths {
		if requests[i].Path != wantPath {
			t.Fatalf("request[%d] path = %q, want %q", i, requests[i].Path, wantPath)
		}
		if !equalQuery(requests[i].Params, wantQueries[i]) {
			t.Fatalf("request[%d] (%s) q=%q format=%q engines=%d runes, want q=%q format=%q engines=%d runes",
				i, wantPath,
				requests[i].Params.Get("q"), requests[i].Params.Get("format"),
				len([]rune(requests[i].Params.Get("engines"))),
				wantQueries[i].Get("q"), wantQueries[i].Get("format"),
				len([]rune(wantQueries[i].Get("engines"))))
		}
	}
}

// wantDoctorIdentityRows compares every emitted engines[] row with want: each
// row must carry exactly the six frozen keys, with the exact JSON bytes for
// name, enabled, ok, results and error (false, 0 and null included), and a
// non-negative latency_ms.
func wantDoctorIdentityRows(t *testing.T, raw json.RawMessage, wantName string, want []doctorIdentityRow) {
	t.Helper()
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("engines is not a JSON array: %v", err)
	}
	if len(rows) != len(want) {
		t.Fatalf("%d engines rows, want %d", len(rows), len(want))
	}
	nameJSON, err := json.Marshal(wantName)
	if err != nil {
		t.Fatalf("marshal the expected display name: %v", err)
	}
	for i, w := range want {
		if len(rows[i]) != 6 {
			t.Fatalf("engines[%d] carries %d keys, want the six frozen ones", i, len(rows[i]))
		}
		wantError := "null"
		if w.err != "" {
			encoded, err := json.Marshal(w.err)
			if err != nil {
				t.Fatalf("engines[%d]: marshal the expected reason: %v", i, err)
			}
			wantError = string(encoded)
		}
		for _, field := range []struct{ key, want string }{
			{"name", string(nameJSON)},
			{"enabled", "true"},
			{"ok", strconv.FormatBool(w.ok)},
			{"results", "0"},
			{"error", wantError},
		} {
			got, present := rows[i][field.key]
			if !present {
				t.Fatalf("engines[%d] omits %s", i, field.key)
			}
			if string(got) != field.want {
				t.Fatalf("engines[%d].%s = %d bytes, want %d bytes", i, field.key, len(got), len(field.want))
			}
		}
		latency, present := rows[i]["latency_ms"]
		if !present {
			t.Fatalf("engines[%d] omits latency_ms", i)
		}
		var ms int
		if err := json.Unmarshal(latency, &ms); err != nil || ms < 0 {
			t.Fatalf("engines[%d].latency_ms = %s, want a non-negative integer", i, latency)
		}
	}
}

// Both engines are enabled and have the same display name, but only the
// one whose full name matches unresponsive_engines should fail.
func TestDoctorProbeEngineIdentity(t *testing.T) {
	isolateConfigEnv(t)
	prefix := strings.Repeat("é", doctorIdentityPrefixRunes)
	nameA, nameB := prefix+"A", prefix+"B"
	reason := strings.Repeat("界", doctorIdentityReasonRunes)
	wantReason := string([]rune(reason)[:doctorIdentityPrefixRunes])
	s := startDoctorIdentityFake(t, nameA, nameB, reason)

	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL); code != 5 || errb.Len() != 0 {
		t.Fatalf("exit %d, stderr %q; want exit 5 and empty stderr", code, errb.String())
	}
	wantDoctorProbeTrace(t, s.Requests(), nameA, nameB)
	payload, raw := decodeDoctorProbePayload(t, out.String())
	if payload.OK || !payload.Reachable || string(raw["problems"]) != "[]" {
		t.Fatal("want reachable diagnosis with only an engine failure")
	}
	wantDoctorIdentityRows(t, raw["engines"], prefix, []doctorIdentityRow{{ok: false, err: wantReason}, {ok: true}})
}

// An advertised name with leading whitespace travels verbatim through both
// request construction and the emitted row.
func TestDoctorProbeVerbatimWhitespaceEngineName(t *testing.T) {
	isolateConfigEnv(t)
	s := testutil.Start(t)
	const name = " A"
	s.RespondHealthz(204)
	s.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, []testutil.Engine{{Name: name, Enabled: true}})
	s.RespondSearch("blip-doctor", nil, nil)

	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, "doctor", "--probe", "--url", s.URL); code != 0 || errb.Len() != 0 {
		t.Fatalf("exit %d, stderr %q; want exit 0 and empty stderr", code, errb.String())
	}
	wantDoctorProbeTrace(t, s.Requests(), name)
	payload, raw := decodeDoctorProbePayload(t, out.String())
	if !payload.OK || !payload.Reachable || string(raw["problems"]) != "[]" {
		t.Fatalf("want a healthy diagnosis: %s", out.String())
	}
	wantDoctorIdentityRows(t, raw["engines"], name, []doctorIdentityRow{{ok: true}})
}

// Task 2 case 4: doctor reports the installed proxy source from the existing
// instance record, offline and online, without reading the original pool file
// or consulting the search environment.
func TestDoctorReportsRecordedProxySource(t *testing.T) {
	for _, kind := range []string{"file", "url"} {
		t.Run(kind, func(t *testing.T) {
			fx := testCLIProxyStart(t)
			var wantSource string
			if kind == "file" {
				pool := testCLIProxyWritePool(t, filepath.Join(t.TempDir(), "pool.txt"), testCLIProxyURL, testCLIProxyURL2)
				var upOut, upErr bytes.Buffer
				if code := runCLI(t, &upOut, &upErr, "instance", "up", "--proxies", pool); code != 0 {
					t.Fatalf("proxied up: exit %d, want 0; stderr %q", code, upErr.String())
				}
				wantSource = testCLIProxyAbsClean(t, pool)
				if err := os.Remove(pool); err != nil {
					t.Fatalf("remove the original pool: %v", err)
				}
				t.Setenv("BLIP_SEARCH_PROXIES", filepath.Join(t.TempDir(), "missing.txt"))
			} else {
				var upOut, upErr bytes.Buffer
				if code := runCLI(t, &upOut, &upErr, "instance", "up", "--proxy", testCLIProxyURL); code != 0 {
					t.Fatalf("proxied up: exit %d, want 0; stderr %q", code, upErr.String())
				}
				wantSource = testCLIProxyURL
				t.Setenv("BLIP_SEARCH_PROXY", "http://different.example:1080")
			}
			stateBefore, err := os.ReadFile(testCLIStatePath(t))
			if err != nil {
				t.Fatalf("read state: %v", err)
			}
			settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
			if err != nil {
				t.Fatalf("read settings: %v", err)
			}
			fx.server.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
			fx.server.RespondSearch("blip-doctor", testutil.Fill(doctorProbeResults), nil)

			for _, args := range [][]string{
				{"doctor"},
				{"doctor", "--probe"},
			} {
				callsBefore := len(fx.fake.Calls())
				var out, errb bytes.Buffer
				if code := runCLI(t, &out, &errb, args...); code != 0 || errb.Len() != 0 {
					t.Fatalf("%v: exit %d, stdout %q, stderr %q; want exit 0 and empty stderr", args, code, out.String(), errb.String())
				}
				raw := decodeDoctorRaw(t, out.String())
				for _, top := range []string{"proxy_file", "proxy_url"} {
					if _, present := raw[top]; present {
						t.Fatalf("%v carries a top-level %s: %s", args, top, out.String())
					}
				}
				instanceRaw, present := raw["instance"]
				if !present || string(bytes.TrimSpace(instanceRaw)) == "null" {
					t.Fatalf("%v payload has no instance record: %s", args, out.String())
				}
				var instance map[string]json.RawMessage
				if err := json.Unmarshal(instanceRaw, &instance); err != nil {
					t.Fatalf("%v instance is not an object: %v", args, err)
				}
				got, present := testCLIProxyStateString(t, instance, "proxy_"+kind)
				if !present || got != wantSource {
					t.Fatalf("%v instance proxy_%s = %q (present %t), want %q; payload %s", args, kind, got, present, wantSource, out.String())
				}
				other := "proxy_url"
				if kind == "url" {
					other = "proxy_file"
				}
				if _, present := instance[other]; present {
					t.Fatalf("%v instance carries %s as well: %s", args, other, out.String())
				}
				testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
				testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
			}
		})
	}
}

// Task 2 case 4: search and doctor validate the installed state independently
// and refuse every drift before HTTP. The settings bytes and the digest label
// are tampered separately, and the recorded file path and single URL are
// edited in the record alone.
func TestManagedProxyDriftRefusedBeforeHTTP(t *testing.T) {
	fileStart := func(t *testing.T, fx *testCLIProxyInstance, dir string) string {
		pool := testCLIProxyWritePool(t, filepath.Join(dir, "pool.txt"), testCLIProxyURL, testCLIProxyURL2)
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", pool); code != 0 {
			t.Fatalf("proxied file up: exit %d, want 0; stderr %q", code, errb.String())
		}
		return pool
	}
	urlStart := func(t *testing.T, fx *testCLIProxyInstance, dir string) string {
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxy", testCLIProxyURL); code != 0 {
			t.Fatalf("proxied URL up: exit %d, want 0; stderr %q", code, errb.String())
		}
		return ""
	}

	cases := []struct {
		name   string
		start  func(t *testing.T, fx *testCLIProxyInstance, dir string) string
		tamper func(t *testing.T, fx *testCLIProxyInstance, dir string)
	}{
		{
			name:  "applied settings bytes",
			start: fileStart,
			tamper: func(t *testing.T, fx *testCLIProxyInstance, dir string) {
				data, err := os.ReadFile(testCLISettingsPath(t))
				if err != nil {
					t.Fatalf("read settings: %v", err)
				}
				data = append(data, []byte("\n# tampered\n")...)
				if err := os.WriteFile(testCLISettingsPath(t), data, 0o644); err != nil {
					t.Fatalf("tamper settings: %v", err)
				}
				testCLIProxyReseedSettingsDigest(t, fx.fake, data)
			},
		},
		{
			name:  "settings digest label",
			start: fileStart,
			tamper: func(t *testing.T, fx *testCLIProxyInstance, dir string) {
				testCLIProxyReseedLabel(t, fx.fake, cliLabelSettings, "not-the-installed-digest")
			},
		},
		{
			name:  "recorded proxy_file",
			start: fileStart,
			tamper: func(t *testing.T, fx *testCLIProxyInstance, dir string) {
				testCLIProxyEditState(t, func(raw map[string]json.RawMessage) {
					other, err := json.Marshal(filepath.Join(dir, "other.txt"))
					if err != nil {
						t.Fatalf("encode other proxy_file: %v", err)
					}
					raw["proxy_file"] = other
				})
			},
		},
		{
			name:  "recorded proxy_url",
			start: urlStart,
			tamper: func(t *testing.T, fx *testCLIProxyInstance, dir string) {
				testCLIProxyEditState(t, func(raw map[string]json.RawMessage) {
					other, err := json.Marshal(testCLIProxyURL4)
					if err != nil {
						t.Fatalf("encode other proxy_url: %v", err)
					}
					raw["proxy_url"] = other
				})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := testCLIProxyStart(t)
			dir := t.TempDir()
			tc.start(t, fx, dir)
			tc.tamper(t, fx, dir)
			fx.server.RespondConfig(doctorProbeVersion, doctorProbeLimiter, doctorProbePublic, doctorProbeConfigEngines())
			fx.server.RespondSearch("blip-doctor", testutil.Fill(doctorProbeResults), nil)

			stateAfter, err := os.ReadFile(testCLIStatePath(t))
			if err != nil {
				t.Fatalf("read tampered state: %v", err)
			}
			settingsAfter, err := os.ReadFile(testCLISettingsPath(t))
			if err != nil {
				t.Fatalf("read tampered settings: %v", err)
			}
			callsBefore := len(fx.fake.Calls())
			requestsBefore := len(fx.server.Requests())
			pullsBefore := len(fx.fake.Pulled())

			commands := []struct {
				name   string
				args   []string
				search bool
			}{
				{name: "search", args: []string{"search", "nerdctl"}, search: true},
				{name: "doctor", args: []string{"doctor"}},
				{name: "doctor --probe", args: []string{"doctor", "--probe"}},
			}
			for _, command := range commands {
				var out, errb bytes.Buffer
				code := runCLI(t, &out, &errb, command.args...)
				if command.search {
					message := testCLIWantError(t, code, out.String(), errb.String(), 5, "state_mismatch")
					testCLIProxyWantRefreshHint(t, message)
				} else {
					if code != 5 {
						t.Fatalf("%v: exit %d, want 5; stdout %q; stderr %q", command.args, code, out.String(), errb.String())
					}
					payload := decodeDoctorPayload(t, out.String())
					wantOneProblem(t, payload, "state.invalid")
				}
				if got := len(fx.server.Requests()); got != requestsBefore {
					t.Fatalf("%v sent %d requests after drift, want none", command.args, got-requestsBefore)
				}
				testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
				if got := len(fx.fake.Pulled()); got != pullsBefore {
					t.Fatalf("%v pulled %d images after drift, want none", command.args, got-pullsBefore)
				}
				testCLIProxyWantUnchanged(t, stateAfter, settingsAfter)
			}
		})
	}
}
