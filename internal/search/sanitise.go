package search

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxTextRunes = 500
	maxURLRunes  = 4096
)

// CSI (ESC or C1) and OSC sequences are removed whole before removing
// individual control runes. An unterminated CSI consumes the tail.
var ansiRE = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|(?:\x1b\[|\x{009B})[0-?]*[ -/]*(?:[@-~]|[\s\S]*)`)

func cleanText(s string) (string, bool) {
	s = ansiRE.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxTextRunes {
		return s, false
	}
	return string([]rune(s)[:maxTextRunes]), true
}

// resultURL decodes at most one known wrapper and validates the destination.
// Only the wrapper can be relative. Preserve the destination's spelling.
func resultURL(raw string) string {
	u := parseResultURL(raw)
	if u == nil {
		return ""
	}
	if u.EscapedPath() == "/l/" && (u.Scheme == "" || u.Scheme == "https" || u.Scheme == "http") {
		host := strings.ToLower(u.Hostname())
		if strings.HasPrefix(raw, "/l/") {
			host = liteHost
		}
		switch host {
		case "duckduckgo.com", "www.duckduckgo.com", liteHost:
			if values := u.Query(); values.Has("uddg") {
				raw = values.Get("uddg")
				u = parseResultURL(raw)
			}
		}
	}
	if u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || utf8.RuneCountInString(raw) > maxURLRunes {
		return ""
	}
	return raw
}

func parseResultURL(raw string) *url.URL {
	if strings.ContainsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return nil
	}
	return u
}
