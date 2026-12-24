package main

import (
	"errors"
	"os"
	"syscall"
)

func isWin() bool                   { return false }
func checkLocalVolume(string) error { return nil }
func safeLocalEntry(_ string, info os.FileInfo) bool {
	return info != nil && info.Mode()&os.ModeSymlink == 0
}
func identify(p string, dir bool) (fileID, error) {
	var st syscall.Stat_t
	e := syscall.Lstat(p, &st)
	if e != nil {
		return fileID{}, e
	}
	want := uint32(syscall.S_IFREG)
	if dir {
		want = syscall.S_IFDIR
	}
	if st.Mode&syscall.S_IFMT != want || st.Ino == 0 {
		return fileID{}, errors.New("not a normal on-disk entry")
	}
	return fileID{A: uint64(st.Dev), B: uint64(st.Ino), C: 0, Size: st.Size, Modified: st.Mtim.Nano(), Changed: st.Ctim.Nano()}, nil
}

func safeLaunchPath(string) bool { return true }
