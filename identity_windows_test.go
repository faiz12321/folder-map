package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWindowsDriveGuards(t *testing.T) {
	for _, p := range []string{`\\server\share`, `\\?\C:\Windows`, `\\.\C:\scratch`, `C:relative`, `C:\fixture.txt:stream`} {
		if e := checkLocalVolume(p); e == nil {
			t.Fatalf("accepted %q", p)
		}
	}
	for _, p := range []string{`folder\name.txt.`, `folder.\name.txt`, `folder\COM1.txt`} {
		if safeLaunchPath(p) {
			t.Fatalf("shell-ambiguous path %q", p)
		}
	}
}
func TestWindowsRealJunction(t *testing.T) {
	d, root := fixture(t)
	target := filepath.Join(d, "Outside synthetic fixture")
	junction := filepath.Join(root, "Do not enter")
	if e := os.Mkdir(target, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(target, "Outside junction sentinel.txt"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	ps := filepath.Join(sysDir, `WindowsPowerShell\v1.0\powershell.exe`)
	cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop';New-Item -ItemType Junction -Path $env:FM_JUNCTION -Target $env:FM_FIXTURE_TARGET | Out-Null`)
	cmd.Env = append(os.Environ(), "FM_JUNCTION="+junction, "FM_FIXTURE_TARGET="+target)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("real junction fixture could not be set up: %v: %s", e, b)
	}
	t.Cleanup(func() { _ = os.Remove(junction) })
	s := scanOK(t, root)
	if s.Skipped != 1 || len(s.Files) != 3 || len(s.Find("junction sentinel")) != 0 {
		t.Fatalf("junction not skipped correctly: %+v", s)
	}
	if _, e := Inspect(context.Background(), junction, maxItems, maxDepth); e == nil {
		t.Fatal("selected a junction as the root")
	}
}
