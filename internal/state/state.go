package state

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Instance is the on-disk record written by `blip instance up`
// (~/.local/state/blip/instance.json, from the account home).
type Instance struct {
	URL         string    `json:"url"`
	ContainerID string    `json:"container_id"`
	Backend     string    `json:"backend"`
	Version     string    `json:"version"`
	StartedAt   time.Time `json:"started_at"`
	ProxyFile   string    `json:"proxy_file,omitempty"`
	ProxyURL    string    `json:"proxy_url,omitempty"`
}

// Load reads the instance record from path. Any unreadable, malformed or
// incomplete file is an error; callers decide what to do with it.
func Load(path string) (Instance, error) {
	var inst Instance
	data, err := os.ReadFile(path)
	if err != nil {
		return Instance{}, fmt.Errorf("state: read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &inst); err != nil {
		return Instance{}, fmt.Errorf("state: parse %s: %w", path, err)
	}
	if inst.URL == "" {
		return Instance{}, fmt.Errorf("state: %s records no url", path)
	}
	return inst, nil
}

// Save writes inst to path atomically: a temp file in the same directory,
// then a rename. The parent directory is created (0700) and the record is
// 0600.
func Save(path string, inst Instance) error {
	data, err := json.Marshal(inst)
	if err != nil {
		return fmt.Errorf("state: encode %s: %w", path, err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("state: create %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".instance-*.json")
	if err != nil {
		return fmt.Errorf("state: create temp file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // a no-op once the rename has moved it away
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("state: set mode on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("state: write %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("state: write %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("state: rename %s to %s: %w", tmpName, path, err)
	}
	return nil
}

// LookupAccountHome returns the home directory of the OS account named by
// uid. It is a variable so tests can point the managed path at a disposable
// account-home fixture; production always resolves the account of the same
// UID the ownership label records.
var LookupAccountHome = lookupAccountHome

// lookupAccountHome reads the Linux local account database directly. In the
// project's cgo-disabled build, os/user.LookupId can synthesize a current
// account from $USER and $HOME after a failed database lookup.
func lookupAccountHome(uid string) (string, error) {
	f, err := os.Open("/etc/passwd")
	if err != nil {
		return "", err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			continue
		}
		fields := strings.SplitN(line, ":", 7)
		if len(fields) != 7 || fields[2] != uid {
			continue
		}
		if !filepath.IsAbs(fields[5]) {
			return "", fmt.Errorf("state: account %s has no absolute home directory", uid)
		}
		return fields[5], nil
	}
	if err := s.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("state: account %s not found in /etc/passwd", uid)
}

// DefaultPath returns the instance record path:
// ~/.local/state/blip/instance.json, where home comes from the OS account for
// the current UID. There is no environment-selected fallback: a lookup
// failure is an error, not a guessed path.
func DefaultPath() (string, error) {
	home, err := LookupAccountHome(strconv.Itoa(os.Getuid()))
	if err != nil {
		return "", fmt.Errorf("state: locate account home: %w", err)
	}
	return filepath.Join(home, ".local", "state", "blip", "instance.json"), nil
}
