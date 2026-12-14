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

// Resolve validates only the winning input and selects one endpoint for the
// invocation. Nil flags were not passed; an empty result means direct.
func Resolve(noProxy bool, poolFlag, urlFlag *string) (string, error) {
	if noProxy {
		return "", nil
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
	return "", nil
}

func selectURL(value, name string) (string, error) {
	value = strings.TrimSpace(value)
	if !validEndpoint(value) {
		return "", fmt.Errorf("invalid %s: expected an unauthenticated SOCKS5 URL with a host and port", name)
	}
	return value, nil
}

func selectPool(value, name string) (string, error) {
	if strings.TrimSpace(value) == "" || value == "-" || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return "", fmt.Errorf("invalid %s: expected a pool file path", name)
	}
	path, err := filepath.Abs(value)
	if err != nil || !utf8.ValidString(path) {
		return "", fmt.Errorf("invalid %s: cannot resolve pool file path", name)
	}
	// Reject special files even if the path is swapped before open. Nonblocking
	// open prevents a FIFO from waiting for a writer before we can fstat it.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", fmt.Errorf("invalid %s: cannot open pool file", name)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("invalid %s: expected a regular pool file", name)
	}
	if info.Size() > maxPoolBytes {
		return "", fmt.Errorf("invalid %s: pool file exceeds 1 MiB", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPoolBytes+1))
	if err != nil {
		return "", fmt.Errorf("invalid %s: cannot read pool file", name)
	}
	if len(data) > maxPoolBytes {
		return "", fmt.Errorf("invalid %s: pool file exceeds 1 MiB", name)
	}
	var endpoints []string
	for i, line := range strings.Split(string(data), "\n") {
		entry := strings.TrimSpace(line)
		if entry == "" {
			continue
		}
		if !validEndpoint(entry) {
			return "", fmt.Errorf("invalid %s: bad SOCKS5 endpoint on line %d", name, i+1)
		}
		endpoints = append(endpoints, entry)
	}
	if len(endpoints) == 0 {
		return "", fmt.Errorf("invalid %s: pool file has no endpoints", name)
	}
	return endpoints[rand.IntN(len(endpoints))], nil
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
