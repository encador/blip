package runtime_test

// The Docker Engine API client over a unix socket, frozen by job 0125 from
// architect job 0123 task 1. The harness is an `http.Server` on a unix socket
// that records every request; the backend under test comes from `Detect` with
// DOCKER_HOST pointing at that socket, because the Engine API client has no
// exported constructor.
//
// Measured in scratch before freezing (job 0125): one request/response round
// trips over the socket in 259 µs (Transport.DialContext dialing "unix"), the
// pull progress body arrives byte-identical through a chunked response, and
// the fixtures below decode to the case facts — inspect Name keeps its
// leading `/` on the wire and HostPort is a string there, the list Id key is
// `Id`, and the create body's ExposedPorts is `{"8080/tcp":{}}`.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/encador/blip/internal/runtime"
)

// imageRef is the image every create and pull case names.
const imageRef = "docker.io/searxng/searxng:2026.11.23-a7163d091"

// engineRequest is one request the fake Engine API recorded.
type engineRequest struct {
	Method string
	Path   string // r.URL.Path, so a version prefix would show up
	Query  string // r.URL.RawQuery, percent-encoded as sent
	Body   []byte
}

// engineFake is a Docker Engine API on a unix socket. It records every
// request in order and answers with the handler respond installs; before one
// is installed it answers 404.
type engineFake struct {
	socket string

	mu     sync.Mutex
	seen   []engineRequest
	handle http.HandlerFunc
}

// startEngine starts the fake on a unix socket in a temp dir, points
// DOCKER_HOST at it, and registers the shutdown.
func startEngine(t *testing.T) *engineFake {
	t.Helper()
	e := &engineFake{socket: filepath.Join(t.TempDir(), "engine.sock")}
	ln, err := net.Listen("unix", e.socket)
	if err != nil {
		t.Fatalf("listen unix %s: %v", e.socket, err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		e.mu.Lock()
		e.seen = append(e.seen, engineRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.RawQuery,
			Body:   body,
		})
		handle := e.handle
		e.mu.Unlock()
		if handle == nil {
			http.NotFound(w, r)
			return
		}
		handle(w, r)
	})}
	go srv.Serve(ln)
	t.Cleanup(func() {
		srv.Close()
		os.Remove(e.socket)
	})
	t.Setenv("DOCKER_HOST", "unix://"+e.socket)
	return e
}

// respond installs the answer for every subsequent request, replacing any
// earlier one.
func (e *engineFake) respond(h http.HandlerFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.handle = h
}

// requests returns the requests recorded so far, in order.
func (e *engineFake) requests() []engineRequest {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]engineRequest(nil), e.seen...)
}

// single returns the one request recorded so far.
func (e *engineFake) single(t *testing.T) engineRequest {
	t.Helper()
	reqs := e.requests()
	if len(reqs) != 1 {
		t.Fatalf("engine saw %d requests, want 1: %+v", len(reqs), reqs)
	}
	return reqs[0]
}

// backend runs Detect against the fake's socket — the only sanctioned route
// to the Engine API client — and returns the docker backend under test.
func (e *engineFake) backend(t *testing.T) runtime.Backend {
	t.Helper()
	backend, err := runtime.Detect(context.Background(), "")
	if err != nil {
		t.Fatalf("Detect against the fake engine socket: %v", err)
	}
	if got := backend.Name(); got != "docker" {
		t.Fatalf("backend %q, want docker", got)
	}
	return backend
}

// respondJSON answers with status and body as application/json.
func respondJSON(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}
}

// Case 11 — list: GET /containers/json?filters=<label k=v filter>, the ids
// parsed from the array in order. The filters JSON encoding is not pinned
// byte-wise (measured: `{"label":["com.blip.searxng=1000"]}`, URL-encoded as
// filters=%7B%22label%22%3A%5B%22com.blip.searxng%3D1000%22%5D%7D); the case
// asserts the query carries the label key and value, and all=1 so the list
// includes stopped containers (/containers/json defaults to running only).
// A 500 is an error.
func TestDockerListByLabel(t *testing.T) {
	t.Run("ids in order and the label filter", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusOK, `[{"Id":"id1","Names":["/a"]},{"Id":"id2","Names":["/b"]}]`))
		backend := engine.backend(t)

		ids, err := backend.ListByLabel(context.Background(), "com.blip.searxng", "1000")
		if err != nil {
			t.Fatalf("ListByLabel: %v", err)
		}
		if want := []string{"id1", "id2"}; !reflect.DeepEqual(ids, want) {
			t.Fatalf("ids %q, want %q (order preserved)", ids, want)
		}

		req := engine.single(t)
		if req.Method != http.MethodGet {
			t.Fatalf("method %q, want GET", req.Method)
		}
		if req.Path != "/containers/json" {
			t.Fatalf("path %q, want /containers/json", req.Path)
		}
		query, err := url.ParseQuery(req.Query)
		if err != nil {
			t.Fatalf("parse recorded query %q: %v", req.Query, err)
		}
		filters := query.Get("filters")
		if filters == "" {
			t.Fatalf("query %q carries no filters parameter", req.Query)
		}
		if !strings.Contains(filters, "com.blip.searxng") || !strings.Contains(filters, "1000") {
			t.Fatalf("filters %q does not carry the label key com.blip.searxng and value 1000", filters)
		}
		if got := query.Get("all"); got != "1" {
			t.Fatalf("query %q carries all=%q, want all=1 so stopped containers are listed", req.Query, got)
		}
	})

	t.Run("http 500", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusInternalServerError, `{"message":"boom"}`))
		backend := engine.backend(t)

		if _, err := backend.ListByLabel(context.Background(), "com.blip.searxng", "1000"); err == nil {
			t.Fatal("a 500 from the container list must be an error")
		}
	})
}

// Case 12 — inspect 200 in the docker shape: State.Running, the labels
// (Image is read from the com.blip.image label the create carried), Name
// without its leading `/`, and HostPort as the int from the string binding.
func TestDockerInspectRunning(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusOK, `{"Id":"abc123","Name":"/blip-x","State":{"Running":true},"Config":{"Labels":{"com.blip.image":"ref"}},"NetworkSettings":{"Ports":{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":"9377"}]}}}`))
	backend := engine.backend(t)

	got, err := backend.Inspect(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	want := runtime.Container{
		ID:       "abc123",
		Name:     "blip-x",
		Image:    "ref",
		Labels:   map[string]string{"com.blip.image": "ref"},
		Running:  true,
		HostPort: 9377,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Container %+v, want %+v", got, want)
	}

	req := engine.single(t)
	if req.Method != http.MethodGet {
		t.Fatalf("method %q, want GET", req.Method)
	}
	if req.Path != "/containers/abc123/json" {
		t.Fatalf("path %q, want /containers/abc123/json", req.Path)
	}
}

// Runner-directed 0127 pin — inspect 200 for a created-but-never-started
// container: NetworkSettings.Ports is `{}`, so Running is false and HostPort
// is 0; Image still comes from the com.blip.image label and Name loses its
// leading `/`.
func TestDockerInspectNotStarted(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusOK, `{"Id":"abc123","Name":"/blip-created","State":{"Running":false},"Config":{"Labels":{"com.blip.image":"ref"}},"NetworkSettings":{"Ports":{}}}`))
	backend := engine.backend(t)

	got, err := backend.Inspect(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	want := runtime.Container{
		ID:       "abc123",
		Name:     "blip-created",
		Image:    "ref",
		Labels:   map[string]string{"com.blip.image": "ref"},
		Running:  false,
		HostPort: 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Container %+v, want %+v", got, want)
	}

	req := engine.single(t)
	if req.Method != http.MethodGet {
		t.Fatalf("method %q, want GET", req.Method)
	}
	if req.Path != "/containers/abc123/json" {
		t.Fatalf("path %q, want /containers/abc123/json", req.Path)
	}
}

// Case 13 — inspect 404 is the NotFound sentinel, whatever docker's message
// body says.
func TestDockerInspectNotFound(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusNotFound, `{"message":"No such container: abc123"}`))
	backend := engine.backend(t)

	if _, err := backend.Inspect(context.Background(), "abc123"); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("Inspect 404 error %v, want errors.Is(err, runtime.NotFound)", err)
	}
}

// Case 14 — inspect 500 is an error naming the status.
func TestDockerInspectServerError(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusInternalServerError, `{"message":"server error"}`))
	backend := engine.backend(t)

	_, err := backend.Inspect(context.Background(), "abc123")
	if err == nil {
		t.Fatal("Inspect 500 must be an error")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("error %q does not name the status 500", err)
	}
}

// enginePortBinding is one port binding as the create body carries it: the
// daemon-picked mode has an empty HostPort string.
type enginePortBinding struct {
	HostIp   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

// createBody is the create request decoded by field, so the assertions read
// the JSON rather than pinning byte order.
type createBody struct {
	Image        string
	Labels       map[string]string
	Env          []string
	ExposedPorts map[string]json.RawMessage
	HostConfig   struct {
		PortBindings map[string][]enginePortBinding
		Binds        []string
	}
}

// createSpec is the spec every create case sends.
func createSpec(hostPort int) runtime.Spec {
	return runtime.Spec{
		Name:       "blip-searxng-1000",
		Image:      imageRef,
		HostPort:   hostPort,
		Env:        map[string]string{"SEARXNG_SECRET": "s3cr3t"},
		Labels:     map[string]string{"com.blip.image": imageRef, "com.blip.searxng": "1000"},
		BindSource: "/tmp/blip/settings.yml",
		BindTarget: "/etc/searxng/settings.yml",
	}
}

// Cases 15-17 — create: POST /containers/create?name=<n>, unversioned path,
// body carrying Image, Labels, Env as KEY=value strings, ExposedPorts
// {"8080/tcp":{}}, HostConfig.PortBindings (HostPort "" lets the daemon pick,
// nonzero is the literal port) and HostConfig.Binds
// ["<source>:<target>:ro"]; the response {"Id":…} is returned. 409 is an
// error, and not NotFound.
func TestDockerCreate(t *testing.T) {
	cases := []struct {
		name         string
		spec         runtime.Spec
		status       int
		response     string
		wantErr      bool
		wantPort     string // PortBindings["8080/tcp"][0].HostPort
		wantNotFound bool
	}{
		{
			name:     "daemon picks the port",
			spec:     createSpec(0),
			status:   http.StatusCreated,
			response: `{"Id":"newid","Warnings":[]}`,
			wantPort: "",
		},
		{
			name:     "fixed port",
			spec:     createSpec(9377),
			status:   http.StatusCreated,
			response: `{"Id":"newid","Warnings":[]}`,
			wantPort: "9377",
		},
		{
			name:     "409 conflict",
			spec:     createSpec(0),
			status:   http.StatusConflict,
			response: `{"message":"Conflict. The container name \"/blip-searxng-1000\" is already in use"}`,
			wantErr:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := startEngine(t)
			engine.respond(respondJSON(tc.status, tc.response))
			backend := engine.backend(t)

			id, err := backend.Create(context.Background(), tc.spec)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Create: no error, want one")
				}
				if !tc.wantNotFound && errors.Is(err, runtime.NotFound) {
					t.Fatalf("Create error %v must not be NotFound", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if id != "newid" {
				t.Fatalf("Create returned id %q, want newid", id)
			}

			req := engine.single(t)
			if req.Method != http.MethodPost {
				t.Fatalf("method %q, want POST", req.Method)
			}
			if req.Path != "/containers/create" {
				t.Fatalf("path %q, want the unversioned /containers/create", req.Path)
			}
			query, err := url.ParseQuery(req.Query)
			if err != nil {
				t.Fatalf("parse recorded query %q: %v", req.Query, err)
			}
			if got := query.Get("name"); got != tc.spec.Name {
				t.Fatalf("name query %q, want %q", got, tc.spec.Name)
			}

			var body createBody
			if err := json.Unmarshal(req.Body, &body); err != nil {
				t.Fatalf("decode create body %q: %v", req.Body, err)
			}
			if body.Image != tc.spec.Image {
				t.Fatalf("Image %q, want %q", body.Image, tc.spec.Image)
			}
			if !reflect.DeepEqual(body.Labels, tc.spec.Labels) {
				t.Fatalf("Labels %v, want %v", body.Labels, tc.spec.Labels)
			}
			if want := []string{"SEARXNG_SECRET=s3cr3t"}; !reflect.DeepEqual(body.Env, want) {
				t.Fatalf("Env %q, want %q", body.Env, want)
			}
			if len(body.ExposedPorts) != 1 {
				t.Fatalf("ExposedPorts %v, want exactly 8080/tcp", body.ExposedPorts)
			}
			exposed, ok := body.ExposedPorts["8080/tcp"]
			if !ok {
				t.Fatalf("ExposedPorts %v has no 8080/tcp key", body.ExposedPorts)
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, exposed); err != nil {
				t.Fatalf("compact ExposedPorts[8080/tcp] %q: %v", exposed, err)
			}
			if compact.String() != "{}" {
				t.Fatalf("ExposedPorts[8080/tcp] = %q, want {}", exposed)
			}
			bindings := body.HostConfig.PortBindings["8080/tcp"]
			if len(bindings) != 1 {
				t.Fatalf("PortBindings[8080/tcp] = %v, want one binding", body.HostConfig.PortBindings)
			}
			if bindings[0].HostIp != "127.0.0.1" || bindings[0].HostPort != tc.wantPort {
				t.Fatalf("binding %+v, want HostIp 127.0.0.1 and HostPort %q", bindings[0], tc.wantPort)
			}
			if want := []string{tc.spec.BindSource + ":" + tc.spec.BindTarget + ":ro"}; !reflect.DeepEqual(body.HostConfig.Binds, want) {
				t.Fatalf("Binds %q, want %q", body.HostConfig.Binds, want)
			}
		})
	}
}

// Case 18 — start: POST /containers/<id>/start, 204 is nil, 500 is an error,
// and an already-cancelled context is honoured (the client errors).
func TestDockerStart(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		cancelled bool
		wantErr   bool
	}{
		{name: "204", status: http.StatusNoContent},
		{name: "500", status: http.StatusInternalServerError, wantErr: true},
		{name: "cancelled context", status: http.StatusNoContent, cancelled: true, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := startEngine(t)
			engine.respond(respondJSON(tc.status, ""))
			backend := engine.backend(t)

			ctx := context.Background()
			if tc.cancelled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			err := backend.Start(ctx, "cid")
			if tc.wantErr {
				if err == nil {
					t.Fatal("Start: no error, want one")
				}
				return
			}
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			req := engine.single(t)
			if req.Method != http.MethodPost {
				t.Fatalf("method %q, want POST", req.Method)
			}
			if req.Path != "/containers/cid/start" {
				t.Fatalf("path %q, want /containers/cid/start", req.Path)
			}
		})
	}
}

// Case 19 — stop: POST /containers/<id>/stop?t=<seconds>, with the query
// equal to the seconds argument (two values pin the parameterization), 204
// is nil.
func TestDockerStop(t *testing.T) {
	cases := []struct {
		name    string
		seconds int
	}{
		{name: "timeout 5", seconds: 5},
		{name: "timeout 2", seconds: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := startEngine(t)
			engine.respond(respondJSON(http.StatusNoContent, ""))
			backend := engine.backend(t)

			if err := backend.Stop(context.Background(), "cid", tc.seconds); err != nil {
				t.Fatalf("Stop: %v", err)
			}
			req := engine.single(t)
			if req.Method != http.MethodPost {
				t.Fatalf("method %q, want POST", req.Method)
			}
			if req.Path != "/containers/cid/stop" {
				t.Fatalf("path %q, want /containers/cid/stop", req.Path)
			}
			query, err := url.ParseQuery(req.Query)
			if err != nil {
				t.Fatalf("parse recorded query %q: %v", req.Query, err)
			}
			if got := query.Get("t"); got != strconv.Itoa(tc.seconds) {
				t.Fatalf("stop query t=%q, want %q", got, strconv.Itoa(tc.seconds))
			}
		})
	}
}

// Runner-directed 0127 pin — an already-stopped container: the Engine answers
// 304, which Stop treats as success rather than the "engine status 304" error.
func TestDockerStopAlreadyStopped(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusNotModified, ""))
	backend := engine.backend(t)

	if err := backend.Stop(context.Background(), "cid", 5); err != nil {
		t.Fatalf("Stop on an already-stopped container: %v, want nil (304 is success)", err)
	}
}

// Runner-directed 0127 pin — an already-started container: the Engine answers
// 304, which Start treats as success rather than the "engine status 304" error.
func TestDockerStartAlreadyStarted(t *testing.T) {
	engine := startEngine(t)
	engine.respond(respondJSON(http.StatusNotModified, ""))
	backend := engine.backend(t)

	if err := backend.Start(context.Background(), "cid"); err != nil {
		t.Fatalf("Start on an already-started container: %v, want nil (304 is success)", err)
	}
}

// Case 20 — remove: DELETE /containers/<id>, 204 is nil, 404 is the NotFound
// sentinel for the caller to decide.
func TestDockerRemove(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusNoContent, ""))
		backend := engine.backend(t)

		if err := backend.Remove(context.Background(), "cid"); err != nil {
			t.Fatalf("Remove: %v", err)
		}
		req := engine.single(t)
		if req.Method != http.MethodDelete {
			t.Fatalf("method %q, want DELETE", req.Method)
		}
		if req.Path != "/containers/cid" {
			t.Fatalf("path %q, want /containers/cid", req.Path)
		}
	})
	t.Run("404", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusNotFound, `{"message":"No such container: cid"}`))
		backend := engine.backend(t)

		if err := backend.Remove(context.Background(), "cid"); !errors.Is(err, runtime.NotFound) {
			t.Fatalf("Remove 404 error %v, want errors.Is(err, runtime.NotFound)", err)
		}
	})
}

// Case 21 — pull: POST /images/create?fromImage=<ref>; the scripted chunked
// progress body reaches the writer verbatim, byte-identical. 500 is an
// error, 404 the NotFound sentinel.
func TestDockerPull(t *testing.T) {
	const (
		pullFirstLine   = "{\"status\":\"Pulling from searxng/searxng\"}\r\n"
		pullSecondLine  = "{\"status\":\"Digest: sha256:deadbeef\"}\r\n"
		pullErrorStream = "{\"status\":\"Pulling\"}\r\n{\"errorDetail\":{\"message\":\"manifest unknown\"}}\r\n"
	)

	t.Run("progress forwarded verbatim", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			flush, _ := w.(http.Flusher)
			fmt.Fprint(w, pullFirstLine)
			if flush != nil {
				flush.Flush()
			}
			fmt.Fprint(w, pullSecondLine)
			if flush != nil {
				flush.Flush()
			}
		})
		backend := engine.backend(t)

		var progress bytes.Buffer
		if err := backend.Pull(context.Background(), imageRef, &progress); err != nil {
			t.Fatalf("Pull: %v", err)
		}
		if got, want := progress.String(), pullFirstLine+pullSecondLine; got != want {
			t.Fatalf("progress %q, want %q byte-identical", got, want)
		}

		req := engine.single(t)
		if req.Method != http.MethodPost {
			t.Fatalf("method %q, want POST", req.Method)
		}
		if req.Path != "/images/create" {
			t.Fatalf("path %q, want /images/create", req.Path)
		}
		query, err := url.ParseQuery(req.Query)
		if err != nil {
			t.Fatalf("parse recorded query %q: %v", req.Query, err)
		}
		if got := query.Get("fromImage"); got != imageRef {
			t.Fatalf("fromImage %q, want %q", got, imageRef)
		}
	})

	t.Run("in-stream error object", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			flush, _ := w.(http.Flusher)
			fmt.Fprint(w, pullErrorStream)
			if flush != nil {
				flush.Flush()
			}
		})
		backend := engine.backend(t)

		var progress bytes.Buffer
		err := backend.Pull(context.Background(), imageRef, &progress)
		if err == nil {
			t.Fatalf("Pull with an in-stream error object returned nil, want an error (progress %q)", progress.String())
		}
		if got := progress.String(); got != pullErrorStream {
			t.Fatalf("progress %q, want every byte of %q forwarded verbatim even on failure", got, pullErrorStream)
		}
	})

	t.Run("http 500", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusInternalServerError, `{"message":"pull failed"}`))
		backend := engine.backend(t)

		var progress bytes.Buffer
		if err := backend.Pull(context.Background(), imageRef, &progress); err == nil {
			t.Fatal("a 500 from pull must be an error")
		}
	})

	t.Run("http 404", func(t *testing.T) {
		engine := startEngine(t)
		engine.respond(respondJSON(http.StatusNotFound, `{"message":"No such image: ref"}`))
		backend := engine.backend(t)

		var progress bytes.Buffer
		if err := backend.Pull(context.Background(), imageRef, &progress); !errors.Is(err, runtime.NotFound) {
			t.Fatalf("pull 404 error %v, want errors.Is(err, runtime.NotFound)", err)
		}
	})
}
