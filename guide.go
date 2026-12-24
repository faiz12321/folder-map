package main

import (
	"bytes"
	"errors"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

var guidePage = template.Must(template.New("guide").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<title>Folder guide · {{.Name}}</title><style>
*{box-sizing:border-box}body{margin:0;background:#0b101c;color:#eef5ff;font:15px system-ui,sans-serif;line-height:1.5}.wrap{max-width:930px;margin:auto;padding:24px 16px 50px}.eyebrow{font:700 11px ui-monospace,monospace;color:#82f2dc;letter-spacing:.15em}h1{line-height:1.1;margin:.45em 0}.note{color:#a9bbd4;font-size:14px;overflow-wrap:anywhere}.scan{border:1px solid #2c4155;background:#142137;border-radius:8px;padding:10px 12px}.scan strong{color:#82f2dc}.branches{display:flex;flex-wrap:wrap;gap:8px}.branch{min-width:80px;padding:7px 10px;border:1px solid #344764;border-radius:7px;background:#14243c;overflow-wrap:anywhere}.branch small{display:block;color:#b1c1d8}.search{display:grid;gap:6px;margin-top:18px}input{width:100%;border-radius:7px;background:#17273f;color:#f1f6ff;border:1px solid #577999;padding:10px;font:inherit}input:focus-visible{outline:2px solid #82f2dc}#hits{color:#a9bbd4}.listing{list-style:none;margin:10px 0 0;padding:0}.listing li{border-top:1px solid #344764;padding:8px 0;overflow-wrap:anywhere}.listing small{display:block;color:#a9bbd4}.muted{color:#a9bbd4}footer{margin-top:20px;color:#a9bbd4}</style></head><body><div class="wrap">
<div class="eyebrow">FOLDER MAP · SAVED GUIDE</div><h1>{{.Name}}</h1><p class="note">{{.Root}}<br>Scanned {{.At}}</p><div class="scan"><strong>{{.Coverage}}</strong> · {{len .Files}} indexed file{{if ne (len .Files) 1}}s{{end}} · {{.Folders}} folder{{if ne .Folders 1}}s{{end}} seen</div>
{{if .Branches}}<h2>Top-level folders</h2><div class="branches">{{range .Branches}}<div class="branch">{{.Name}}<small>{{.Count}} files indexed</small></div>{{end}}</div>{{end}}
<label class="search" for="q">Search filenames and paths<input id="q" type="search" autocomplete="off" placeholder="Example: Cabinet quote"><span id="hits" role="status">{{len .Files}} indexed files</span></label>
<noscript>Use your browser's Find command to search this guide.</noscript><ul class="listing">{{range .Files}}<li data-file>{{.Name}}<small>{{.Rel}}</small></li>{{end}}</ul><p id="empty" hidden>No matching names or paths.</p>
<footer>Paths describe the folder at scan time. This guide does not store file contents or open originals. Keep it private if the filenames or paths are sensitive.</footer></div>
<script>(()=>{const field=document.querySelector('#q'),hits=document.querySelector('#hits'),rows=[...document.querySelectorAll('[data-file]')],empty=document.querySelector('#empty');const norm=s=>s.toLowerCase().trim().replace(/\\/g,'/');const keys=rows.map(r=>norm(r.textContent));function redraw(){const q=norm(field.value);let n=0;rows.forEach((r,i)=>{const good=!q||keys[i].includes(q);r.hidden=!good;if(good)n++});hits.textContent=q?n+' of '+rows.length+' indexed files match':rows.length+' indexed files';empty.hidden=!q||n!==0}field.addEventListener('input',redraw);redraw()})();</script></body></html>`))

type overviewBranch struct {
	Name  string
	Count int
}
type guideView struct {
	Root, Name, At, Coverage string
	Folders                  int
	Files                    []Entry
	Branches                 []overviewBranch
}

func (s *Snapshot) guide() ([]byte, error) {
	v := guideView{Root: s.Root, Name: filepath.Base(s.Root), At: s.At.Format("2006-01-02 15:04 MST"), Coverage: s.Coverage(), Folders: len(s.Folders), Files: s.Files}
	for _, e := range s.Folders {
		if filepath.Dir(e.Rel) == "." {
			v.Branches = append(v.Branches, overviewBranch{e.Name, s.Counts[e.Rel]})
			if len(v.Branches) == 24 {
				break
			}
		}
	}
	var b bytes.Buffer
	e := guidePage.Execute(&b, v)
	return b.Bytes(), e
}

func (s *Snapshot) SaveGuide(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".html") {
		return errors.New("Choose a new local .html filename.")
	}
	if e := unsafePath(path); e != nil {
		return e
	}
	if e := checkDirectory(filepath.Dir(path)); e != nil {
		return e
	}
	data, e := s.guide()
	if e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
