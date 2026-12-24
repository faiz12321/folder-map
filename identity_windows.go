package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const denyAttributes = 0x400 | 0x1000 | 0x40000 | 0x400000
const directoryAttribute = 0x10

var systemKernel = syscall.NewLazyDLL("kernel32.dll")
var queryDos = systemKernel.NewProc("QueryDosDeviceW")
var driveType = systemKernel.NewProc("GetDriveTypeW")
var fileInfoEx = systemKernel.NewProc("GetFileInformationByHandleEx")

type basicInfo struct {
	Created, Accessed, Modified, Changed int64
	Attr                                 uint32
	pad                                  uint32
}

func isWin() bool               { return true }
func longLocal(p string) string { return `\\?\` + p }
func checkLocalVolume(path string) error {
	v := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(v) != 2 || v[1] != ':' || strings.HasPrefix(path, `\\`) || strings.Count(path, ":") != 1 {
		return errors.New("Choose a fixed or removable local drive, not a network or device path.")
	}
	d, _ := syscall.UTF16PtrFromString(v)
	buf := make([]uint16, 32768)
	got, _, _ := queryDos.Call(uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if got == 0 || strings.HasPrefix(syscall.UTF16ToString(buf), `\??\`) {
		return errors.New("Substituted or unverifiable drive aliases are not supported.")
	}
	q, _ := syscall.UTF16PtrFromString(v + `\`)
	n, _, _ := driveType.Call(uintptr(unsafe.Pointer(q)))
	if n != 2 && n != 3 {
		return errors.New("Only fixed or removable local drives are supported.")
	}
	return nil
}
func safeLocalEntry(p string, i os.FileInfo) bool {
	if i == nil || i.Mode()&os.ModeSymlink != 0 {
		return false
	}
	q, e := syscall.UTF16PtrFromString(longLocal(p))
	if e != nil {
		return false
	}
	a, e := syscall.GetFileAttributes(q)
	return e == nil && a&denyAttributes == 0
}
func identify(p string, dir bool) (fileID, error) {
	q, e := syscall.UTF16PtrFromString(longLocal(p))
	if e != nil {
		return fileID{}, e
	}
	h, e := syscall.CreateFile(q, 0x80, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, 0x02200000, 0)
	if e != nil {
		return fileID{}, e
	}
	defer syscall.CloseHandle(h)
	var i syscall.ByHandleFileInformation
	if e = syscall.GetFileInformationByHandle(h, &i); e != nil {
		return fileID{}, e
	}
	if i.FileAttributes&denyAttributes != 0 || ((i.FileAttributes&directoryAttribute) != 0) != dir || i.FileIndexHigh == 0 && i.FileIndexLow == 0 {
		return fileID{}, errors.New("not a normal local entry")
	}
	var b basicInfo
	r, _, callErr := fileInfoEx.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b))
	if r == 0 {
		return fileID{}, callErr
	}
	return fileID{A: uint64(i.VolumeSerialNumber), B: uint64(i.FileIndexHigh), C: uint64(i.FileIndexLow), Size: int64(uint64(i.FileSizeHigh)<<32 | uint64(i.FileSizeLow)), Modified: b.Modified, Changed: b.Changed}, nil
}

func safeLaunchPath(path string) bool {
	for _, part := range strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }) {
		if strings.TrimRight(part, " .") != part || !filepath.IsLocal(part) {
			return false
		}
	}
	return true
}
