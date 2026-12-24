package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (string, string) {
	t.Helper()
	d := t.TempDir()
	root := filepath.Join(d, "Fictional folder")
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(root, "Suppliers"), 0700); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{"Brief.txt", filepath.Join("Suppliers", "Cabinet quote é.pdf"), filepath.Join("Suppliers", "Kitchen quote.xlsx")} {
		if e := os.WriteFile(filepath.Join(root, n), []byte("FILE BODY MUST NOT BE SAVED"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	return d, root
}
func scanOK(t *testing.T, root string) *Snapshot {
	t.Helper()
	s, e := Inspect(context.Background(), root, maxItems, maxDepth)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestCountsAndSearch(t *testing.T) {
	_, p := fixture(t)
	s := scanOK(t, p)
	if len(s.Files) != 3 || s.Counts["Suppliers"] != 2 || s.Coverage() != "Scan complete" {
		t.Fatalf("%+v", s)
	}
	if h := s.Find(`SUPPLIERS\cabinet`); len(h) != 1 || !strings.Contains(h[0].Name, "é") {
		t.Fatalf("bad search: %+v", h)
	}
}
func TestGuideNoOverwriteAndPrivate(t *testing.T) {
	d, p := fixture(t)
	s := scanOK(t, p)
	dst := filepath.Join(d, "Folder guide.html")
	if e := s.SaveGuide(dst); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(dst)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(b), "FILE BODY") || !strings.Contains(string(b), "Cabinet quote é.pdf") || strings.Contains(string(b), "href=") {
		t.Fatal("guide contains unexpected data")
	}
	if e := s.SaveGuide(dst); !errors.Is(e, os.ErrExist) {
		t.Fatalf("overwrite not refused: %v", e)
	}
	if e := s.SaveGuide(filepath.Join(d, "thing.txt")); e == nil {
		t.Fatal("wrong suffix")
	}
}
func TestGuardOpenAndReplace(t *testing.T) {
	_, p := fixture(t)
	s := scanOK(t, p)
	hit := s.Find("Cabinet")[0]
	target, e := s.Original(hit)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(target, []byte("changed size"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Original(hit); e == nil {
		t.Fatal("opened changed file")
	}
	hit.Rel = "../outside.txt"
	if _, e = s.Original(hit); e == nil {
		t.Fatal("opened outside root")
	}
	for _, n := range []string{"Launch.CmD", "setup.exe", "Click.lnk", "addin.cpl"} {
		if !blockLaunch(n) {
			t.Fatal(n)
		}
	}
}
func TestDirectoryLinksSkipped(t *testing.T) {
	if isWin() {
		t.Skip("Windows native junction scenario is an integration test")
	}
	d, p := fixture(t)
	if e := os.Symlink(d, filepath.Join(p, "Link")); e != nil {
		t.Fatal(e)
	}
	s := scanOK(t, p)
	if s.Skipped != 1 || len(s.Files) != 3 || !strings.Contains(s.Coverage(), "Partial") {
		t.Fatalf("bad coverage: %+v", s)
	}
	if _, e := Inspect(context.Background(), filepath.Join(p, "Link"), 99, 4); e == nil {
		t.Fatal("accepted linked root")
	}
}
func TestLimitAndCancel(t *testing.T) {
	_, p := fixture(t)
	s, e := Inspect(context.Background(), p, 1, 96)
	if e != nil || !s.Limited {
		t.Fatalf("%+v %v", s, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s, e = Inspect(ctx, p, maxItems, maxDepth)
	if e != nil || !s.Cancelled || len(s.Files) != 0 {
		t.Fatalf("%+v %v", s, e)
	}
}
func TestBigFixtureAndGuideEscape(t *testing.T) {
	d, p := fixture(t)
	for i := 0; i < 1200; i++ {
		n := fmt.Sprintf("Budget %04d.txt", i)
		if e := os.WriteFile(filepath.Join(p, n), nil, 0600); e != nil {
			t.Fatal(e)
		}
	}
	s := scanOK(t, p)
	if len(s.Files) != 1203 {
		t.Fatal(len(s.Files))
	}
	s.Files = append(s.Files, Entry{Rel: `<b>sample</b>.txt`, Name: `<b>sample</b>.txt`})
	b, e := s.guide()
	if e != nil || strings.Contains(string(b), `<b>sample</b>`) || !strings.Contains(string(b), `&lt;b&gt;sample&lt;/b&gt;`) {
		t.Fatalf("guide escaping: %v", e)
	}
	s.At = time.Now()
	if e := s.SaveGuide(filepath.Join(d, "test.html")); e != nil {
		t.Fatal(e)
	}
}

func TestRelatedUsesOnlyNameAndLocation(t *testing.T) {
	_, p := fixture(t)
	near := filepath.Join(p, "Budgets")
	if e := os.Mkdir(near, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(near, "Cabinet plan.txt"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	s := scanOK(t, p)
	es := s.Find("cabinet quote")
	if len(es) != 1 {
		t.Fatal(es)
	}
	got := s.Related(es[0])
	if len(got) != 2 || !strings.Contains(got[0].Reason, "Same folder") || !strings.Contains(got[1].Reason, "shares “cabinet”") {
		t.Fatalf("%+v", got)
	}
}
