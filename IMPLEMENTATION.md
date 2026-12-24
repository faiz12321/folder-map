# Folder Map implementation

Folder Map is a native Windows x64 desktop application written in Go. It calls Windows system libraries for its window, dialogs, and file-opening action. It has no third-party Go modules and does not bundle Microsoft binaries, Python or WebView.

The scanner works on local directory entries and file metadata. Search uses names and paths, not document text. The HTML guide is a separate, offline snapshot. The save code creates a new local `.html` file and refuses to overwrite it. Opening an original is an explicit action in the desktop app, not a feature of the HTML guide.

Folder Map checks local paths and directory ancestors and avoids links and offline entries it can identify. When opening a file, it rechecks the file and its path, and refuses common runnable types. It is not a sandbox: another process can change a folder after the final check, and the Windows file association controls what happens when a file is opened. Only open files you trust.

## Build from source

The tested Windows build used Go 1.27.5, with cgo disabled. To build a Windows x64 executable from the source root in PowerShell:

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui' -o FolderMap.exe .
```

A local build is not necessarily byte-for-byte equal to the downloaded executable. See `qa/README.md` for test commands and `README.md` for the tested Windows scope.
