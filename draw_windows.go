package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unsafe"
)

const dtCenter = 0x0001
const dtVC = 0x0004
const dtSingle = 0x0020
const dtWords = 0x0010
const dtEnd = 0x8000
const dtNoPre = 0x0800

func fill(dc uintptr, r rect, color uint32) {
	b, _, _ := createBrush.Call(uintptr(color))
	if b == 0 {
		return
	}
	fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	dispose.Call(b)
}
func (a *winUI) panel(dc uintptr, x, y, w, h int, inner uint32) {
	fill(dc, a.r(x, y, w, h), rule)
	fill(dc, a.r(x+1, y+1, w-2, h-2), inner)
}
func (a *winUI) label(dc uintptr, r rect, s string, font int, color uint32, flags uintptr) {
	if s == "" {
		return
	}
	old, _, _ := selectGDI.Call(dc, a.fonts[font])
	bkMode.Call(dc, 1)
	textColor.Call(dc, uintptr(color))
	dtext.Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|dtNoPre)
	selectGDI.Call(dc, old)
}
func (a *winUI) horizontal(dc uintptr, x, y, w int, color uint32) { fill(dc, a.r(x, y, w, 1), color) }
func (a *winUI) segment(dc uintptr, x, y, x1, y1 int, color uint32) {
	pen, _, _ := createPen.Call(0, num(max(1, a.scale(1))), uintptr(color))
	if pen == 0 {
		return
	}
	old, _, _ := selectGDI.Call(dc, pen)
	moveGDI.Call(dc, num(a.scale(x)), num(a.scale(y)), 0)
	lineGDI.Call(dc, num(a.scale(x1)), num(a.scale(y1)))
	selectGDI.Call(dc, old)
	dispose.Call(pen)
}

func (a *winUI) draw(dc uintptr) {
	w, h := a.ww, a.hh
	if w <= 0 || h <= 0 {
		return
	}
	fill(dc, a.r(0, 0, w, h), bg)
	if w < 760 || h < 535 {
		return
	}
	m := 21
	ins := 274
	if w < 1100 {
		m = 15
		ins = 240
	}
	right := w - m
	left := right - ins
	mapRight := left - 12
	bottom := h - 86
	available := w - 2*m
	a.label(dc, a.r(m, 14, 208, 23), "F O L D E R   M A P", 3, teal, dtSingle)
	a.label(dc, a.r(m, 37, 460, 33), "Explore a local folder", 1, ink, dtSingle)
	a.label(dc, a.r(m, 67, 480, 21), "Find a file, follow its location, or save a guide for later.", 2, muted, dtSingle)
	a.label(dc, a.r(right-172, 32, 171, 24), "LOCAL FOLDER GUIDE", 2, teal, dtSingle)
	a.panel(dc, m, 86, available, 46, card)
	p := a.browsePath
	if p == "" {
		p = "No folder selected"
	}
	a.label(dc, a.r(m+11, 93, available-355, 31), p, 0, muted, dtVC|dtSingle|dtEnd)
	if a.snap != nil && strings.TrimSpace(a.query) != "" {
		a.label(dc, a.r(m+min(350, w/3)+16, 143, 210, 29), fmt.Sprintf("%d of %d files match", a.resultsCount(), len(a.snap.Files)), 2, teal, dtSingle|dtVC)
	}
	a.panel(dc, m, 185, mapRight-m, bottom-185, well)
	a.panel(dc, left, 185, ins, bottom-185, card)
	fill(dc, a.r(m+1, 186, mapRight-m-2, 37), card)
	a.label(dc, a.r(m+11, 191, 145, 26), "Folder map", 3, ink, dtSingle|dtVC)
	a.horizontal(dc, m+1, 223, mapRight-m-2, rule)
	a.horizontal(dc, left+1, 227, ins-2, rule)
	if a.snap == nil {
		a.label(dc, a.r(m+18, 255, mapRight-m-36, 34), "Choose a folder to see its map", 1, ink, dtSingle|dtCenter)
		a.label(dc, a.r(m+24, 300, mapRight-m-48, 45), "Folder Map reads names and paths, not document contents.", 0, muted, dtCenter|dtWords)
		a.label(dc, a.r(left+13, 248, ins-25, 54), "Select a file to see its location, or use Folder overview to see the scan summary.", 0, muted, dtWords)
	} else {
		for x := m + 10; x < mapRight-10; x += 17 {
			for y := 232; y < bottom-16; y += 18 {
				setPixel.Call(dc, num(a.scale(x)), num(a.scale(y)), uintptr(rgb(49, 66, 95)))
			}
		}
		x, y := a.nodePoint(0, m, mapRight, 223, bottom-223)
		for i, e := range a.nodes {
			x1, y1 := a.nodePoint(i+1, m, mapRight, 223, bottom-223)
			color := rgb(67, 96, 134)
			if a.selected != nil && e.Rel == a.selected.Rel {
				color = lav
			}
			if i == 4 {
				for j, branch := range a.nodes[:4] {
					if branch.Dir && strings.HasPrefix(e.Rel, branch.Rel+string(filepath.Separator)) {
						x2, y2 := a.nodePoint(j+1, m, mapRight, 223, bottom-223)
						a.segment(dc, x2, y2, x1, y1, color)
						break
					}
				}
			} else {
				a.segment(dc, x, y, x1, y1, color)
			}
		}
		a.drawInspector(dc, left, ins, bottom)
	}
	a.panel(dc, m, bottom+10, available, 42, rgb(16, 30, 43))
	a.label(dc, a.r(m+12, bottom+14, available-24, 19), "Your saved guide is a searchable HTML file", 3, ink, dtSingle)
	a.label(dc, a.r(m+12, bottom+32, available-24, 16), "Open it later, even offline. It keeps filenames and paths, not document contents.", 2, muted, dtSingle|dtEnd)
	a.label(dc, a.r(m, bottom+56, available-6, 25), a.status, 2, teal, dtSingle|dtVC|dtEnd)
}

func (a *winUI) drawInspector(dc uintptr, left, ins, bottom int) {
	x := left + 12
	w := ins - 24
	if a.showingList && !a.overview {
		if len(a.rows) == 0 {
			a.label(dc, a.r(x, 246, w, 46), "No matching files in the scanned items.", 0, muted, dtWords)
		}
		return
	}
	if a.overview || a.selected == nil {
		a.label(dc, a.r(x, 242, w, 32), squashLabel(filepath.Base(a.snap.Root), 26), 1, ink, dtSingle|dtEnd)
		a.label(dc, a.r(x, 276, w, 22), fmt.Sprintf("%d files · %d folders seen", len(a.snap.Files), len(a.snap.Folders)), 0, muted, dtSingle)
		a.label(dc, a.r(x, 301, w, 43), a.snap.Coverage(), 2, teal, dtWords)
		a.horizontal(dc, x, 345, w, rule)
		a.label(dc, a.r(x, 353, w, 21), "Common file types", 3, ink, dtSingle)
		type pair struct {
			N string
			C int
		}
		var pairs []pair
		for n, c := range a.snap.Types {
			pairs = append(pairs, pair{n, c})
		}
		sort.Slice(pairs, func(i, j int) bool {
			if pairs[i].C == pairs[j].C {
				return pairs[i].N < pairs[j].N
			}
			return pairs[i].C > pairs[j].C
		})
		for i, p := range pairs {
			y := 378 + i*21
			if i == 5 || y+20 > bottom {
				break
			}
			a.label(dc, a.r(x, y, w, 21), fmt.Sprintf("%s · %d", p.N, p.C), 2, muted, dtSingle)
		}
		return
	}
	e := *a.selected
	ext := strings.TrimPrefix(strings.ToUpper(filepath.Ext(e.Name)), ".")
	if ext == "" {
		ext = "LOCAL"
	}
	a.label(dc, a.r(x, 239, w, 17), ext+" FILE", 2, lav, dtSingle|dtEnd)
	a.label(dc, a.r(x, 257, w, 23), e.Name, 3, ink, dtSingle|dtEnd)
	a.label(dc, a.r(x, 280, w, 25), e.Rel, 2, muted, dtWords|dtEnd)
	a.horizontal(dc, x, 349, w, rule)
	a.label(dc, a.r(x, 358, w, 24), "Possibly related", 3, ink, dtSingle|dtEnd)
	relatives := a.snap.Related(e)
	if len(relatives) == 0 {
		a.label(dc, a.r(x, 385, w, 32), "No nearby files found.", 2, muted, dtWords)
	}
	for i, e := range relatives {
		y := 379 + 36*i
		if y+34 >= bottom {
			break
		}
		a.label(dc, a.r(x, y, w, 18), e.Name, 2, ink, dtSingle|dtEnd)
		a.label(dc, a.r(x, y+17, w, 17), e.Reason, 2, muted, dtSingle|dtEnd)
	}
}

func (a *winUI) drawButton(d *drawitem) {
	id := int(d.CtlID)
	r := d.R
	back, fg, edge := rgb(23, 35, 55), ink, rgb(51, 69, 91)
	switch id {
	case saveID:
		back = teal
		fg = rgb(8, 40, 32)
		edge = teal
	case scanID, openID:
		back = green
		fg = teal
		edge = rgb(54, 100, 87)
	case folderID:
		back = rgb(20, 49, 59)
		fg = ink
		edge = teal
	case inspectID:
		if !a.overview {
			fg = teal
			edge = teal
		}
	case overviewID:
		if a.overview {
			fg = teal
			edge = teal
		}
	}
	if n := id - folderID - 1; n >= 0 && n < len(a.nodes) {
		e := a.nodes[n]
		if a.selected != nil && e.Rel == a.selected.Rel {
			back = rgb(36, 32, 58)
			edge = lav
			fg = lav
		} else if a.snap != nil && e.Dir && strings.TrimSpace(a.query) != "" {
			if a.hitMap[e.Rel] > 0 {
				edge = teal
			}
		}
	}
	if d.State&4 != 0 {
		back = rgb(24, 31, 43)
		fg = rgb(116, 131, 153)
		edge = rgb(56, 67, 86)
	}
	if d.State&1 != 0 {
		edge = ink
	}
	fill(d.DC, r, edge)
	r.L++
	r.T++
	r.R--
	r.B--
	fill(d.DC, r, back)
	label := getEdit(d.Hwnd)
	if strings.Contains(label, "\n") {
		lines := strings.SplitN(label, "\n", 2)
		top := r
		top.T += int32(a.scale(6))
		top.B = top.T + int32(a.scale(20))
		a.label(d.DC, top, lines[0], 3, fg, dtSingle|dtCenter|dtVC|dtEnd)
		low := r
		low.T = top.B
		a.label(d.DC, low, lines[1], 2, muted, dtSingle|dtCenter|dtEnd)
	} else {
		r.L += int32(a.scale(3))
		r.R -= int32(a.scale(3))
		a.label(d.DC, r, label, 3, fg, dtSingle|dtCenter|dtVC|dtEnd)
	}
	if d.State&16 != 0 {
		r.L += 2
		r.R -= 2
		r.T += 2
		r.B -= 2
		showFocus.Call(d.DC, uintptr(unsafe.Pointer(&r)))
	}
}
