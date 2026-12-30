//go:build windows

package qapi

import "testing"

// makeProfileFifo has no equivalent on Windows: named pipes are created
// through a system call the Go standard library does not expose, so the
// non-regular profile case is skipped there.
func makeProfileFifo(t *testing.T, path string) {
	t.Helper()
	t.Skip("named pipes are not created with mkfifo on Windows")
}
