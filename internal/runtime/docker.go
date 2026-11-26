package runtime

// The Docker Engine API client, shared by the docker and podman backends
// (DESIGN §9, §12: net/http over net.Dial("unix", …), no Docker client
// library). Every path is unversioned (/containers/json, never /v1.xx/...):
// the daemon accepts the unversioned API and the frozen cases pin it.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

const (
	// searxngPort is the one port blip publishes on the loopback
	// interface; the instance flow reaches SearXNG at 127.0.0.1:<HostPort>.
	searxngPort = "8080/tcp"

	// labelImage carries the image ref both backends share: nerdctl's
	// inspect .Image is a sha, so the label is the only consistent source.
	labelImage = "com.blip.image"

	// engineHost is the URL host of the unix-socket transport; the
	// transport ignores it and dials the socket path instead.
	engineHost = "docker"
)

// engineClient speaks the Docker Engine API over one unix socket. docker
// and podman differ only in the name it reports.
type engineClient struct {
	name string
	http *http.Client
}

// newEngineClient builds the client for the unix socket at path.
func newEngineClient(name, socket string) *engineClient {
	transport := &http.Transport{
		// A unix socket is local by construction; honouring a proxy
		// variable here would send the request somewhere else entirely.
		Proxy: nil,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}
	return &engineClient{name: name, http: &http.Client{Transport: transport}}
}

// Name names the backend ("docker" or "podman").
func (c *engineClient) Name() string { return c.name }

// enginePort is one port binding as the Engine API carries it: both fields
// are strings on the wire.
type enginePort struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

// ListByLabel returns the ids of the containers carrying key=value, in the
// daemon's order.
func (c *engineClient) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	filters, err := json.Marshal(map[string][]string{"label": {key + "=" + value}})
	if err != nil {
		return nil, fmt.Errorf("runtime: encode label filter: %w", err)
	}
	// all=1 is required: /containers/json defaults to running containers,
	// so an exited labelled container would be invisible to adoption and
	// the down sweep, and a later create would hit a 409 name clash.
	path := "/containers/json?" + url.Values{
		"all":     {"1"},
		"filters": {string(filters)},
	}.Encode()
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if !ok(resp) {
		return nil, statusError("list containers", resp)
	}
	defer resp.Body.Close()

	var listed []struct {
		ID string `json:"Id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		return nil, fmt.Errorf("runtime: decode container list: %w", err)
	}
	ids := make([]string, len(listed))
	for i, item := range listed {
		ids[i] = item.ID
	}
	return ids, nil
}

// Inspect returns the container's state, labels, name and published port.
// A 404 is NotFound; any other non-2xx names the status.
func (c *engineClient) Inspect(ctx context.Context, id string) (Container, error) {
	resp, err := c.do(ctx, http.MethodGet, "/containers/"+url.PathEscape(id)+"/json", nil)
	if err != nil {
		return Container{}, err
	}
	if !ok(resp) {
		return Container{}, statusError("inspect "+id, resp)
	}
	defer resp.Body.Close()

	var wire struct {
		ID    string
		Name  string
		State struct {
			Running bool
		}
		Config struct {
			Labels map[string]string
		}
		NetworkSettings struct {
			Ports map[string][]enginePort
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&wire); err != nil {
		return Container{}, fmt.Errorf("runtime: decode inspect %s: %w", id, err)
	}

	container := Container{
		ID:      wire.ID,
		Name:    strings.TrimPrefix(wire.Name, "/"),
		Image:   wire.Config.Labels[labelImage],
		Labels:  wire.Config.Labels,
		Running: wire.State.Running,
	}
	if container.ID == "" {
		container.ID = id
	}
	if bindings := wire.NetworkSettings.Ports[searxngPort]; len(bindings) > 0 {
		// The daemon always writes the port it published; a malformed
		// one leaves HostPort 0, which the instance flow treats as
		// "no published port".
		container.HostPort, _ = strconv.Atoi(bindings[0].HostPort)
	}
	return container, nil
}

// createRequest is the POST /containers/create body blip sends.
type createRequest struct {
	Image        string              `json:"Image"`
	Labels       map[string]string   `json:"Labels,omitempty"`
	Env          []string            `json:"Env,omitempty"`
	ExposedPorts map[string]struct{} `json:"ExposedPorts"`
	HostConfig   struct {
		PortBindings map[string][]enginePort `json:"PortBindings"`
		Binds        []string                `json:"Binds,omitempty"`
	} `json:"HostConfig"`
}

// Create makes the container and returns its id. HostPort 0 sends an empty
// binding so the daemon picks the port; a nonzero one is sent literally
// (the nerdctl mode). 409 is an error and not NotFound; 404 is NotFound.
func (c *engineClient) Create(ctx context.Context, spec Spec) (string, error) {
	hostPort := ""
	if spec.HostPort != 0 {
		hostPort = strconv.Itoa(spec.HostPort)
	}

	var body createRequest
	body.Image = spec.Image
	body.Labels = spec.Labels
	body.Env = envList(spec.Env)
	body.ExposedPorts = map[string]struct{}{searxngPort: {}}
	body.HostConfig.PortBindings = map[string][]enginePort{
		searxngPort: {{HostIP: "127.0.0.1", HostPort: hostPort}},
	}
	if spec.BindSource != "" && spec.BindTarget != "" {
		body.HostConfig.Binds = []string{spec.BindSource + ":" + spec.BindTarget + ":ro"}
	}

	path := "/containers/create?" + url.Values{"name": {spec.Name}}.Encode()
	resp, err := c.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return "", err
	}
	if !ok(resp) {
		return "", statusError("create "+spec.Name, resp)
	}
	defer resp.Body.Close()

	var created struct {
		ID string `json:"Id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return "", fmt.Errorf("runtime: decode create %s: %w", spec.Name, err)
	}
	return created.ID, nil
}

// Start starts the container. A 304 is the Engine's "already started"
// answer and therefore success.
func (c *engineClient) Start(ctx context.Context, id string) error {
	resp, err := c.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(id)+"/start", nil)
	if err != nil {
		return err
	}
	if !okOrNotModified(resp) {
		return statusError("start "+id, resp)
	}
	resp.Body.Close()
	return nil
}

// Stop stops the container, waiting up to seconds for it to exit. A 304 is
// the Engine's "already stopped" answer and therefore success.
func (c *engineClient) Stop(ctx context.Context, id string, seconds int) error {
	path := "/containers/" + url.PathEscape(id) + "/stop?" + url.Values{"t": {strconv.Itoa(seconds)}}.Encode()
	resp, err := c.do(ctx, http.MethodPost, path, nil)
	if err != nil {
		return err
	}
	if !okOrNotModified(resp) {
		return statusError("stop "+id, resp)
	}
	resp.Body.Close()
	return nil
}

// Remove deletes the container. A 404 is NotFound, for the caller to
// decide: already gone is success for `down`.
func (c *engineClient) Remove(ctx context.Context, id string) error {
	resp, err := c.do(ctx, http.MethodDelete, "/containers/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	if !ok(resp) {
		return statusError("remove "+id, resp)
	}
	resp.Body.Close()
	return nil
}

// Pull fetches the image, forwarding the daemon's progress stream to
// progress verbatim. The status is checked before the body is consumed, so
// a success stream reaches the writer unread. The Engine reports pull
// failures inside a 200 stream, so the same lines are scanned as they pass
// and an error object makes Pull fail after every byte has been forwarded.
func (c *engineClient) Pull(ctx context.Context, image string, progress io.Writer) error {
	path := "/images/create?" + url.Values{"fromImage": {image}}.Encode()
	resp, err := c.do(ctx, http.MethodPost, path, nil)
	if err != nil {
		return err
	}
	if !ok(resp) {
		return statusError("pull "+image, resp)
	}
	defer resp.Body.Close()

	if progress == nil {
		progress = io.Discard
	}

	// One line at a time, so the writer sees each chunk as it arrives (a
	// whole-stream buffer would hide progress behind a slow pull) and no
	// engine error line goes unnoticed. ReadBytes keeps the delimiter, so
	// the forwarded bytes stay byte-identical.
	var pullErr error
	reader := bufio.NewReader(resp.Body)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			if _, err := progress.Write(line); err != nil {
				return fmt.Errorf("runtime: pull %s: write progress: %w", image, err)
			}
			if pullErr == nil {
				pullErr = pullStreamError(line)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return fmt.Errorf("runtime: pull %s: read progress: %w", image, readErr)
		}
	}
	if pullErr != nil {
		return fmt.Errorf("runtime: pull %s: %w", image, pullErr)
	}
	return nil
}

// pullStreamError decodes one line of the pull progress stream and returns
// the Engine's error object when the line carries one: `{"error":…}` and
// `{"errorDetail":{"message":…}}` are the two shapes the Engine emits.
// Progress lines, blank lines and anything that is not JSON are not errors.
func pullStreamError(line []byte) error {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var object struct {
		Error       string `json:"error"`
		ErrorDetail struct {
			Message string `json:"message"`
		} `json:"errorDetail"`
	}
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return nil
	}
	message := object.Error
	if message == "" {
		message = object.ErrorDetail.Message
	}
	if message == "" {
		return nil
	}
	return errors.New(message)
}

// do sends one Engine API request, JSON-encoding a non-nil payload. The
// request carries ctx, so a cancelled context is an error before the
// socket is even dialed.
func (c *engineClient) do(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("runtime: %s %s: encode body: %w", method, path, err)
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://"+engineHost+path, body)
	if err != nil {
		return nil, fmt.Errorf("runtime: %s %s: %w", method, path, err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("runtime: %s %s: %w", method, path, err)
	}
	return resp, nil
}

// ok reports a 2xx answer.
func ok(resp *http.Response) bool {
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// okOrNotModified reports a 2xx answer or a 304. Only Start and Stop use it:
// there the Engine documents 304 as "already in the wanted state", while a
// 304 from create/list/inspect/remove is not an answer. statusError still
// renders any other status.
func okOrNotModified(resp *http.Response) bool {
	return ok(resp) || resp.StatusCode == http.StatusNotModified
}

// statusError closes resp and renders a non-2xx answer. A 404 wraps
// NotFound; anything else names the status code.
func statusError(op string, resp *http.Response) error {
	defer resp.Body.Close()
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	message := strings.TrimSpace(string(detail))
	switch {
	case resp.StatusCode == http.StatusNotFound && message != "":
		return fmt.Errorf("runtime: %s: %w: %s", op, NotFound, message)
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("runtime: %s: %w", op, NotFound)
	case message != "":
		return fmt.Errorf("runtime: %s: engine status %d: %s", op, resp.StatusCode, message)
	default:
		return fmt.Errorf("runtime: %s: engine status %d", op, resp.StatusCode)
	}
}

// envList renders an environment map as KEY=value strings, sorted so the
// create body is deterministic.
func envList(env map[string]string) []string {
	if len(env) == 0 {
		return nil
	}
	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	list := make([]string, len(keys))
	for i, key := range keys {
		list[i] = key + "=" + env[key]
	}
	return list
}
