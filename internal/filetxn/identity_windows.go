//go:build windows

package filetxn

import (
	"os"
	"syscall"
)

// directoryIdentity reads the volume serial number and file index that identify
// a directory on Windows. Lstat's FileInfo carries only attributes, so the path
// is opened through the os package, which applies Windows long-path handling
// and FILE_FLAG_BACKUP_SEMANTICS for directories, then queried by handle.
func directoryIdentity(path string, _ os.FileInfo) (uint64, uint64, bool) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, false
	}
	defer file.Close()
	var data syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &data); err != nil {
		return 0, 0, false
	}
	inode := uint64(data.FileIndexHigh)<<32 | uint64(data.FileIndexLow)
	return uint64(data.VolumeSerialNumber), inode, true
}
