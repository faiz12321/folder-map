// Command pecheck inspects a Windows GUI executable without running it.
package main

import (
	"debug/buildinfo"
	"debug/pe"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: pecheck app.exe")
	}
	f, e := pe.Open(os.Args[1])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	h, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || f.Machine != 0x8664 || h.Subsystem != 2 {
		panic("expected Windows GUI x64 PE")
	}
	b, e := buildinfo.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	if b.Path != "foldermap" || b.GoVersion != "go1.27.5" || len(b.Deps) > 0 {
		panic("unexpected Go source, version, or modules")
	}
	settings := map[string]string{}
	for _, s := range b.Settings {
		settings[s.Key] = s.Value
	}
	if settings["CGO_ENABLED"] != "0" || settings["GOOS"] != "windows" || settings["GOARCH"] != "amd64" {
		panic("unexpected target or cgo")
	}
	syms, e := f.ImportedSymbols()
	if e != nil {
		panic(e)
	}
	imports := map[string]bool{}
	for _, s := range syms {
		_, dll, ok := strings.Cut(s, ":")
		if ok {
			imports[strings.ToLower(dll)] = true
		}
	}
	allow := map[string]bool{"kernel32.dll": true, "user32.dll": true, "gdi32.dll": true, "dwmapi.dll": true, "shell32.dll": true, "ole32.dll": true, "advapi32.dll": true, "bcryptprimitives.dll": true, "bcrypt.dll": true, "ntdll.dll": true}
	for d := range imports {
		if !allow[d] {
			panic("unreviewed static import: " + d)
		}
	}
	fmt.Println("PE: Windows x64 GUI; Go 1.27.5; cgo disabled; no external Go modules")
	fmt.Println("Static DLL imports:", imports)
	fmt.Println("This static check does not establish the DLLs loaded at runtime.")
}
