// Package proxyconfig selects and validates explicit SOCKS5 routing inputs.
package proxyconfig

import (
	"fmt"
	"io"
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

// Source describes the winning input without opening its pool file. The zero
// value means direct; a selected source has exactly one of File and URL set.
// name is only for redacted argument errors.
type Source struct {
	File string
	URL  string
	name string
}

// Select implements command-local precedence. A nil flag was not passed.
func Select(poolFlag, urlFlag *string, poolEnv, urlEnv string) (Source, error) {
	if poolFlag != nil {
		return selectFile(*poolFlag, "--proxies")
	}
	if urlFlag != nil {
		return selectURL(*urlFlag, "--proxy")
	}
	if value := os.Getenv(poolEnv); strings.TrimSpace(value) != "" {
		return selectFile(value, poolEnv)
	}
	if value := os.Getenv(urlEnv); strings.TrimSpace(value) != "" {
		return selectURL(value, urlEnv)
	}
	return Source{}, nil
}

func selectFile(value, name string) (Source, error) {
	if strings.TrimSpace(value) == "" || value == "-" || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return Source{}, fmt.Errorf("invalid %s: expected a pool file path", name)
	}
	path, err := filepath.Abs(value)
	if err != nil || !utf8.ValidString(path) {
		return Source{}, fmt.Errorf("invalid %s: cannot resolve pool file path", name)
	}
	return Source{File: path, name: name}, nil
}

func selectURL(value, name string) (Source, error) {
	value = strings.TrimSpace(value)
	if !ValidEndpoint(value) {
		return Source{}, fmt.Errorf("invalid %s: expected an unauthenticated SOCKS5 URL with a host and port", name)
	}
	return Source{URL: value, name: name}, nil
}

// Endpoints loads the selected pool, or returns the single endpoint or nil
// for direct routing. Never call it to verify an already installed pool.
func (s Source) Endpoints() ([]string, error) {
	if s.File == "" {
		if s.URL != "" {
			return []string{s.URL}, nil
		}
		return nil, nil
	}
	// Reject special files even if the path is swapped before open. Nonblocking
	// open prevents a FIFO from waiting for a writer before we can fstat it.
	file, err := os.OpenFile(s.File, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: cannot open pool file", s.name)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid %s: expected a regular pool file", s.name)
	}
	if info.Size() > maxPoolBytes {
		return nil, fmt.Errorf("invalid %s: pool file exceeds 1 MiB", s.name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPoolBytes+1))
	if err != nil {
		return nil, fmt.Errorf("invalid %s: cannot read pool file", s.name)
	}
	if len(data) > maxPoolBytes {
		return nil, fmt.Errorf("invalid %s: pool file exceeds 1 MiB", s.name)
	}
	var endpoints []string
	for i, line := range strings.Split(string(data), "\n") {
		entry := strings.TrimSpace(line)
		if entry == "" {
			continue
		}
		if !ValidEndpoint(entry) {
			return nil, fmt.Errorf("invalid %s: bad SOCKS5 endpoint on line %d", s.name, i+1)
		}
		endpoints = append(endpoints, entry)
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("invalid %s: pool file has no endpoints", s.name)
	}
	return endpoints, nil
}

// ValidEndpoint checks a trimmed endpoint without resolving it or returning
// errors that could contain input. Its original spelling is kept by callers.
func ValidEndpoint(value string) bool {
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
