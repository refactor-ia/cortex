//go:build !windows

package qapi

import (
	"syscall"
	"testing"
)

// makeProfileFifo creates a named pipe where the operating system exposes
// mkfifo; the caller then checks that a non-regular profile file is refused.
func makeProfileFifo(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
}
