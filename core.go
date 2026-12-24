package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

const maxItems = 100000
const maxDepth = 96

type fileID struct {
	A, B, C  uint64
	Size     int64
	Modified int64
	Changed  int64
}
type Entry struct {
	Rel        string
	Name       string
	Dir        bool
	ID         fileID
	Identified bool
}
type Snapshot struct {
	Root      string
	At        time.Time
	RootID    fileID
	Files     []Entry
	Folders   []Entry
	Counts    map[string]int
	Types     map[string]int
	Skipped   int
	Limited   bool
	Cancelled bool
}

func unsafePath(abs string) error {
	if !filepath.IsAbs(abs) {
		return errors.New("Choose an absolute local path.")
	}
	return checkLocalVolume(abs)
}

// All ancestors of the selected directory are checked, including those above it.
func checkDirectory(abs string) error {
	if err := unsafePath(abs); err != nil {
		return err
	}
	var ancestors []string
	for p := abs; ; p = filepath.Dir(p) {
		ancestors = append(ancestors, p)
		if p == filepath.Dir(p) {
			break
		}
	}
	// Validate from the volume root down, never first stat a path whose parent
	// has not yet been checked.
	for k := len(ancestors) - 1; k >= 0; k-- {
		p := ancestors[k]
		info, err := os.Lstat(p)
		if err != nil {
			return fmt.Errorf("Can't check the folder %s: %w", p, err)
		}
		if !info.IsDir() || !safeLocalEntry(p, info) {
			return fmt.Errorf("Not an on-disk local folder: %s", p)
		}
	}
	return nil
}

func Inspect(ctx context.Context, selected string, limit, depth int) (*Snapshot, error) {
	if selected == "" {
		return nil, errors.New("Choose a folder first.")
	}
	if !filepath.IsAbs(selected) {
		return nil, errors.New("Choose an absolute local folder.")
	}
	if err := unsafePath(selected); err != nil {
		return nil, err
	}
	abs := filepath.Clean(selected)
	if err := checkDirectory(abs); err != nil {
		return nil, err
	}
	rid, err := identify(abs, true)
	if err != nil {
		return nil, fmt.Errorf("Could not identify the chosen folder: %w", err)
	}
	s := &Snapshot{Root: abs, At: time.Now(), RootID: rid, Counts: map[string]int{"": 0}, Types: map[string]int{}}
	var stop bool
	n := 0
	var walk func(string, string, int) error
	walk = func(path, rel string, level int) error {
		if ctx.Err() != nil {
			s.Cancelled = true
			stop = true
			return nil
		}
		d, err := os.Open(path)
		if err != nil {
			if level == 0 {
				return err
			}
			s.Skipped++
			return nil
		}
		defer d.Close()
		for !stop {
			list, readErr := d.ReadDir(128)
			for _, item := range list {
				if ctx.Err() != nil {
					s.Cancelled = true
					stop = true
					break
				}
				if n == limit {
					s.Limited = true
					stop = true
					break
				}
				n++
				p := filepath.Join(path, item.Name())
				r := filepath.Join(rel, item.Name())
				i, e := os.Lstat(p)
				if e != nil || !safeLocalEntry(p, i) {
					s.Skipped++
					continue
				}
				if i.IsDir() {
					s.Folders = append(s.Folders, Entry{Rel: r, Name: item.Name(), Dir: true})
					s.Counts[r] = 0
					if level >= depth {
						s.Skipped++
						s.Limited = true
						continue
					}
					// Refuse a directory that changed type since listing. Folder Map assumes
					// a stable tree, not hostile concurrent swaps inside Windows path lookup.
					if e := checkDirectory(p); e != nil {
						s.Skipped++
						continue
					}
					if e := walk(p, r, level+1); e != nil {
						return e
					}
					continue
				}
				if !i.Mode().IsRegular() {
					s.Skipped++
					continue
				}
				id, e := identify(p, false)
				s.Files = append(s.Files, Entry{Rel: r, Name: item.Name(), ID: id, Identified: e == nil})
				ext := strings.ToLower(filepath.Ext(item.Name()))
				if ext == "" {
					ext = "(no extension)"
				}
				s.Types[ext]++
				s.Counts[""]++
				for par := filepath.Dir(r); par != "."; par = filepath.Dir(par) {
					s.Counts[par]++
				}
			}
			if readErr != nil {
				if !errors.Is(readErr, io.EOF) {
					s.Skipped++
				}
				break
			}
			if len(list) == 0 {
				break
			}
		}
		return nil
	}
	if e := walk(abs, "", 0); e != nil {
		return nil, e
	}
	newID, e := identify(abs, true)
	if e != nil || !sameObject(rid, newID) {
		return nil, errors.New("The chosen folder changed. Choose it again.")
	}
	sort.Slice(s.Files, func(i, j int) bool { return strings.ToLower(s.Files[i].Rel) < strings.ToLower(s.Files[j].Rel) })
	sort.Slice(s.Folders, func(i, j int) bool { return strings.ToLower(s.Folders[i].Rel) < strings.ToLower(s.Folders[j].Rel) })
	return s, nil
}

func sameObject(a, b fileID) bool { return a.A == b.A && a.B == b.B && a.C == b.C }
func normalize(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "\\", "/"))
}
func matches(e Entry, q string) bool {
	return strings.Contains(normalize(e.Name), q) || strings.Contains(normalize(e.Rel), q)
}
func (s *Snapshot) Find(q string) []Entry {
	q = normalize(q)
	var out []Entry
	for _, e := range s.Files {
		if matches(e, q) {
			out = append(out, e)
		}
	}
	return out
}

type Relation struct {
	Entry
	Reason string
	score  int
}

func nameWords(name string) map[string]bool {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	m := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(stem), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(word)) >= 3 {
			m[word] = true
		}
	}
	return m
}
func (s *Snapshot) Related(e Entry) []Relation {
	var out []Relation
	words := nameWords(e.Name)
	par := filepath.Dir(e.Rel)
	for _, c := range s.Files {
		if c.Rel == e.Rel {
			continue
		}
		cp := filepath.Dir(c.Rel)
		near := cp == par || filepath.Dir(cp) == filepath.Dir(par) || cp == filepath.Dir(par) || filepath.Dir(cp) == par
		common := []string{}
		for k := range nameWords(c.Name) {
			if words[k] {
				common = append(common, k)
			}
		}
		sort.Strings(common)
		if cp != par && (!near || len(common) == 0) {
			continue
		}
		score := len(common) * 2
		reason := "Nearby folder"
		if cp == par {
			reason = "Same folder"
			score += 6
		}
		if len(common) > 0 {
			reason += " · shares “" + common[0] + "”"
		}
		out = append(out, Relation{c, reason, score})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	return out[:min(len(out), 4)]
}
func (s *Snapshot) Coverage() string {
	if s.Cancelled {
		return "Partial coverage: stopped"
	}
	if s.Limited {
		return "Partial coverage: scan limit reached"
	}
	if s.Skipped > 0 {
		return fmt.Sprintf("Partial coverage: %d entries skipped", s.Skipped)
	}
	return "Scan complete"
}

func blockLaunch(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ade", ".adp", ".appinstaller", ".appref-ms", ".application", ".appx", ".appxbundle", ".bat", ".chm", ".cmd", ".com", ".cpl", ".dll", ".exe", ".gadget", ".hta", ".inf", ".ins", ".iso", ".isp", ".jar", ".js", ".jse", ".lib", ".lnk", ".msc", ".msi", ".msix", ".msixbundle", ".msp", ".mst", ".ocx", ".pif", ".ps1", ".ps1xml", ".ps2", ".psc1", ".reg", ".scf", ".scr", ".sct", ".sh", ".sys", ".url", ".vb", ".vbe", ".vbs", ".vhd", ".vhdx", ".ws", ".wsc", ".wsf", ".wsh":
		return true
	}
	return false
}

func (s *Snapshot) Original(e Entry) (string, error) {
	if e.Dir || e.Rel == "" || !filepath.IsLocal(e.Rel) || !e.Identified || blockLaunch(e.Name) || filepath.Base(e.Rel) != e.Name {
		return "", errors.New("Folder Map can't verify or open that file safely.")
	}
	p := filepath.Join(s.Root, e.Rel)
	if err := checkDirectory(filepath.Dir(p)); err != nil {
		return "", err
	}
	if !safeLaunchPath(e.Rel) {
		return "", errors.New("The Windows shell could reinterpret this filename. Open it yourself if you trust it.")
	}
	rootID, err := identify(s.Root, true)
	if err != nil || !sameObject(rootID, s.RootID) {
		return "", errors.New("The folder changed. Explore it again before opening files.")
	}
	i, err := os.Lstat(p)
	if err != nil || !i.Mode().IsRegular() || i.Mode().Perm()&0111 != 0 && !isWin() || !safeLocalEntry(p, i) {
		return "", errors.New("The file is missing, changed, or not on disk. Explore again.")
	}
	id, err := identify(p, false)
	if err != nil || id != e.ID {
		return "", errors.New("The file changed since the scan. Explore again.")
	}
	return p, nil
}
