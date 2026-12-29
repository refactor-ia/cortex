//go:build !windows

package filetxn

import (
	"os"
	"syscall"
)

// directoryIdentity reads the device and inode that identify a directory from
// the platform's stat data. The path is unused because the caller's FileInfo
// already carries the identity on Unix platforms.
func directoryIdentity(_ string, info os.FileInfo) (uint64, uint64, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	return uint64(stat.Dev), uint64(stat.Ino), true
}
