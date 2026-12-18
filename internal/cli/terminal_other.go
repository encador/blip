//go:build !linux

package cli

import "os"

// isTerminalFile is false on non-Linux platforms: help stays plain there.
func isTerminalFile(f *os.File) bool {
	return false
}
