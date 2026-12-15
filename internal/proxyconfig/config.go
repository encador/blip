// Package proxyconfig selects and validates explicit SOCKS5 routing inputs.
package proxyconfig

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

const maxPoolBytes = 1 << 20

// maxRouteAttempts bounds the ordered selection from a winning pool: one
// initial endpoint plus at most three alternates (DESIGN §4).
const maxRouteAttempts = 4

// Resolve validates only the winning input and selects the invocation's
// ordered route. An empty result means direct; one entry is a single
// explicit proxy; a pool yields its ordered random selection of distinct
// endpoints. Nil flags were not passed.
func Resolve(noProxy bool, poolFlag, urlFlag *string) ([]string, error) {
	if noProxy {
		return nil, nil
	}
	if poolFlag != nil {
		return selectPool(*poolFlag, "--proxies")
	}
	if urlFlag != nil {
		return selectURL(*urlFlag, "--proxy")
	}
	if value := os.Getenv("BLIP_PROXIES"); strings.TrimSpace(value) != "" {
		return selectPool(value, "BLIP_PROXIES")
	}
	if value := os.Getenv("BLIP_PROXY"); strings.TrimSpace(value) != "" {
		return selectURL(value, "BLIP_PROXY")
	}
	return nil, nil
}

func selectURL(value, name string) ([]string, error) {
	value = strings.TrimSpace(value)
	if !validEndpoint(value) {
		return nil, fmt.Errorf("invalid %s: expected an unauthenticated SOCKS5 URL with a host and port", name)
	}
	return []string{value}, nil
}

func selectPool(value, name string) ([]string, error) {
	if strings.TrimSpace(value) == "" || value == "-" || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return nil, fmt.Errorf("invalid %s: expected a pool file path", name)
	}
	path, err := filepath.Abs(value)
	if err != nil || !utf8.ValidString(path) {
		return nil, fmt.Errorf("invalid %s: cannot resolve pool file path", name)
	}
	// Reject special files even if the path is swapped before open. Nonblocking
	// open prevents a FIFO from waiting for a writer before we can fstat it.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: cannot open pool file", name)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid %s: expected a regular pool file", name)
	}
	if info.Size() > maxPoolBytes {
		return nil, fmt.Errorf("invalid %s: pool file exceeds 1 MiB", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPoolBytes+1))
	if err != nil {
		return nil, fmt.Errorf("invalid %s: cannot read pool file", name)
	}
	if len(data) > maxPoolBytes {
		return nil, fmt.Errorf("invalid %s: pool file exceeds 1 MiB", name)
	}
	var endpoints []string
	for i, line := range strings.Split(string(data), "\n") {
		entry := strings.TrimSpace(line)
		if entry == "" {
			continue
		}
		if !validEndpoint(entry) {
			return nil, fmt.Errorf("invalid %s: bad SOCKS5 endpoint on line %d", name, i+1)
		}
		endpoints = append(endpoints, entry)
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("invalid %s: pool file has no endpoints", name)
	}
	return poolSelection(endpoints), nil
}

// poolSelection draws the invocation's ordered route from the pool's
// distinct endpoints: an ordered random selection without replacement of
// one initial endpoint plus at most three alternates (DESIGN §4). Endpoints
// are distinct by host and numeric port across the socks5/socks5h schemes,
// ignoring DNS case and equivalent numeric port or IP spellings, without
// resolving names; the first trimmed spelling of each distinct endpoint
// is kept for reporting.
func poolSelection(endpoints []string) []string {
	seen := make(map[string]bool, len(endpoints))
	distinct := make([]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		key := endpointKey(endpoint)
		if seen[key] {
			continue
		}
		seen[key] = true
		distinct = append(distinct, endpoint)
	}
	rand.Shuffle(len(distinct), func(i, j int) { distinct[i], distinct[j] = distinct[j], distinct[i] })
	if len(distinct) > maxRouteAttempts {
		distinct = distinct[:maxRouteAttempts]
	}
	return distinct
}

// endpointKey normalizes one validated endpoint for distinctness: the
// socks5/socks5h schemes are one endpoint, the host is case-insensitive
// with its trailing dot ignored, an IP literal is normalized, and the
// port is its numeric value (DESIGN §4). Names are never resolved.
func endpointKey(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return endpoint
	}
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return u.Host
	}
	if n, err := strconv.ParseUint(port, 10, 16); err == nil {
		port = strconv.FormatUint(n, 10)
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if addr, err := netip.ParseAddr(host); err == nil {
		host = addr.Unmap().String()
	}
	return net.JoinHostPort(host, port)
}

// validEndpoint checks a trimmed endpoint without resolving it or returning
// errors that could contain input. Its original spelling is kept by callers.
func validEndpoint(value string) bool {
	if !utf8.ValidString(value) || strings.ContainsAny(value, "?#") || strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "socks5" && u.Scheme != "socks5h") || u.User != nil || u.Path != "" {
		return false
	}
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil || host == "" || strings.ContainsFunc(port, func(r rune) bool { return r < '0' || r > '9' }) {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return false
	}
	if strings.HasPrefix(u.Host, "[") {
		addr, err := netip.ParseAddr(host)
		return err == nil && addr.Is6() && addr.Zone() == ""
	}
	// Check ASCII DNS host syntax (including IDNA A-labels) without a DNS
	// request or a Unicode-to-IDNA conversion of untrusted input.
	host = strings.TrimSuffix(host, ".")
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' ||
			strings.ContainsFunc(label, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-')
			}) {
			return false
		}
	}
	return true
}
