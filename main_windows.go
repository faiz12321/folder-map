package main

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

const (
	wmDestroy    = 2
	wmSize       = 5
	wmClose      = 16
	wmPaint      = 15
	wmErase      = 20
	wmDraw       = 43
	wmMinMax     = 36
	wmCommand    = 273
	wmEditColor  = 307
	wmDpi        = 0x02E0
	wmScanDone   = 0x8021
	chooseID     = 100
	scanID       = 101
	saveID       = 102
	queryID      = 103
	clearID      = 104
	listID       = 105
	openID       = 106
	backID       = 107
	homeID       = 108
	overviewID   = 109
	inspectID    = 110
	prevID       = 111
	nextID       = 112
	branchPrevID = 113
	branchNextID = 114
	folderID     = 120
	resultID     = 140
	nodeCount    = 6
	rowCount     = resultRowCount
)

var (
	bg    = rgb(11, 16, 28)
	card  = rgb(16, 24, 39)
	well  = rgb(12, 20, 34)
	rule  = rgb(43, 61, 86)
	ink   = rgb(239, 246, 255)
	muted = rgb(162, 181, 209)
	teal  = rgb(130, 242, 220)
	green = rgb(21, 53, 47)
	lav   = rgb(194, 181, 247)
)

type scanResult struct {
	snap *Snapshot
	err  error
}
type winUI struct {
	h, instance                      uintptr
	buttons                          map[int]uintptr
	fonts                            [4]uintptr
	editBrush                        uintptr
	dpi, ww, hh                      int
	browsePath, focus, query, status string
	selected                         *Entry
	snap                             *Snapshot
	nodes, rows, listPool            []Entry
	hitMap                           map[string]int
	childCount, hits                 int
	showingList, overview            bool
	branchPage, listPage             int
	scan                             chan scanResult
	cancel                           context.CancelFunc
}

var ui = winUI{dpi: 96, buttons: map[int]uintptr{}, status: "Choose a local folder. Nothing is scanned until you press Explore."}

func main() {
	runtime.LockOSThread()
	if setDPI.Find() == nil {
		setDPI.Call(^uintptr(3))
	}
	hr, _, _ := coInit.Call(0, 2)
	if hrFail(hr) {
		alert.Call(0, uintptr(unsafe.Pointer(wide("Could not start the Windows user interface."))), uintptr(unsafe.Pointer(wide("Folder Map"))), 16)
		return
	}
	defer coUninit.Call()
	ui.instance, _, _ = getInstance.Call(0)
	c, _, _ := loadCursor.Call(0, 32512)
	cl := wide("FolderMapAppWindow")
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Style: 3, Proc: syscall.NewCallback(windowProc), Instance: ui.instance, Cursor: c, Class: cl}
	r, _, _ := register.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return
	}
	m := uintptr(0x80000000)
	win, _, _ := create.Call(0, uintptr(unsafe.Pointer(cl)), uintptr(unsafe.Pointer(wide("Folder Map"))), 0x06cf0000, m, m, 1200, 825, 0, 0, ui.instance, 0)
	if win == 0 {
		return
	}
	ui.h = win
	if getDPI.Find() == nil {
		d, _, _ := getDPI.Call(win)
		if d > 0 {
			ui.dpi = int(d)
		}
	}
	var dark uint32 = 1
	if windowTheme.Find() == nil {
		windowTheme.Call(win, 20, uintptr(unsafe.Pointer(&dark)), 4)
	}
	ui.fontSetup()
	ui.controls()
	ui.refresh()
	show.Call(win, 5)
	update.Call(win)
	var m0 msg
	for {
		n, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&m0)), 0, 0, 0)
		if int32(n) <= 0 {
			break
		}
		handled, _, _ := dialogKeys.Call(win, uintptr(unsafe.Pointer(&m0)))
		if handled == 0 {
			translate.Call(uintptr(unsafe.Pointer(&m0)))
			dispatch.Call(uintptr(unsafe.Pointer(&m0)))
		}
	}
}

func (a *winUI) scale(x int) int { return (x*a.dpi + 48) / 96 }
func (a *winUI) r(x, y, w, h int) rect {
	return rect{int32(a.scale(x)), int32(a.scale(y)), int32(a.scale(x + w)), int32(a.scale(y + h))}
}
func (a *winUI) fontSetup() {
	old := a.fonts
	for i, sz := range []int{14, 22, 12, 14} {
		weight := 400
		if i == 1 || i == 3 {
			weight = 650
		}
		a.fonts[i], _, _ = createFont.Call(num(-a.scale(sz)), 0, 0, 0, num(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	}
	if a.editBrush == 0 {
		a.editBrush, _, _ = createBrush.Call(uintptr(card))
	}
	for _, h := range a.buttons {
		send.Call(h, 0x30, a.fonts[0], 1)
	}
	for _, f := range old {
		if f != 0 {
			dispose.Call(f)
		}
	}
}
func (a *winUI) child(id int, name string, edit bool) {
	class := "BUTTON"
	style := uintptr(0x5001000b)
	ex := uintptr(0)
	if edit {
		class = "EDIT"
		style = 0x50010080
		ex = 0x00000200
	}
	h, _, _ := create.Call(ex, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(name))), style, 0, 0, 0, 0, a.h, num(id), a.instance, 0)
	a.buttons[id] = h
	send.Call(h, 0x30, a.fonts[0], 1)
	if edit {
		send.Call(h, 0xC5, 256, 0)
		send.Call(h, 0x1501, 1, uintptr(unsafe.Pointer(wide("Search names and paths"))))
	}
}
func (a *winUI) controls() {
	for _, v := range []struct {
		id    int
		label string
	}{{chooseID, "Choose folder"}, {scanID, "Explore"}, {saveID, "Save guide"}, {queryID, ""}, {clearID, "Clear"}, {listID, "Show matches"}, {openID, "Open original"}, {backID, "Up"}, {homeID, "Whole folder"}, {overviewID, "Folder overview"}, {inspectID, "Selected file"}, {prevID, "Previous"}, {nextID, "Next"}, {branchPrevID, "Previous"}, {branchNextID, "Next"}} {
		a.child(v.id, v.label, v.id == queryID)
	}
	for i := 0; i < nodeCount; i++ {
		a.child(folderID+i, "", false)
	}
	for i := 0; i < rowCount; i++ {
		a.child(resultID+i, "", false)
	}
}
func (a *winUI) text(h uintptr, s string) {
	setText.Call(h, uintptr(unsafe.Pointer(wide(s))))
	invalidate.Call(h, 0, 0)
}
func getEdit(h uintptr) string {
	n, _, _ := textLen.Call(h)
	b := make([]uint16, n+1)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func (a *winUI) move(id, x, y, w, h int, visible bool) {
	v := a.buttons[id]
	if v == 0 {
		return
	}
	if !visible {
		show.Call(v, 0)
		return
	}
	setPos.Call(v, num(a.scale(x)), num(a.scale(y)), num(a.scale(w)), num(a.scale(h)), 1)
	show.Call(v, 5)
}
func (a *winUI) layout() {
	if len(a.buttons) == 0 {
		return
	}
	var rc rect
	clientRect.Call(a.h, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.R)*96/a.dpi, int(rc.B)*96/a.dpi
	a.ww = w
	a.hh = h
	if w < 760 || h < 535 {
		return
	}
	m := 21
	if w < 1100 {
		m = 15
	}
	ins := 274
	if w < 1100 {
		ins = 240
	}
	bottom := h - 86
	right := w - m
	left := right - ins
	mapRight := left - 12
	a.move(saveID, right-122, 93, 115, 32, true)
	a.move(scanID, right-208, 93, 78, 32, true)
	a.move(chooseID, right-339, 93, 123, 32, true)
	a.move(queryID, m+4, 142, min(350, w/3), 32, true)
	a.move(clearID, right-166, 142, 55, 32, true)
	a.move(listID, right-104, 142, 104, 32, true)
	a.move(inspectID, left+9, 195, 96, 29, true)
	a.move(overviewID, left+111, 195, ins-121, 29, true)
	a.move(openID, left+13, 306, ins-26, 34, a.selected != nil && !a.showingList && !a.overview)
	a.move(homeID, mapRight-170, 191, 93, 28, a.focus != "")
	a.move(backID, mapRight-70, 191, 58, 28, a.focus != "")
	mH := bottom - 223
	nW := min(150, max(113, (mapRight-m-30)/4))
	for i := 0; i < nodeCount; i++ {
		x, y := a.nodePoint(i, m, mapRight, 223, mH)
		visible := a.snap != nil && (i == 0 || i-1 < len(a.nodes))
		a.move(folderID+i, x-nW/2, y-25, nW, 50, visible)
	}
	rowStride, rowHeight, navTop := resultListMetrics(bottom)
	for i := 0; i < rowCount; i++ {
		a.move(resultID+i, left+11, resultRowTop+i*rowStride, ins-22, rowHeight, i < len(a.rows) && !a.overview)
	}
	a.move(prevID, left+11, navTop, 82, 30, a.showingList && a.listPage > 0 && !a.overview)
	a.move(nextID, right-89, navTop, 78, 30, a.showingList && (a.listPage+1)*rowCount < len(a.listPool) && !a.overview)
	a.move(branchPrevID, m+11, bottom-37, 82, 28, a.branchPage > 0)
	a.move(branchNextID, mapRight-82, bottom-37, 70, 28, (a.branchPage+1)*4 < a.childCount)
	a.paintSoon()
}
func (a *winUI) nodePoint(i, left, right, y, h int) (int, int) {
	if i == 0 {
		return left + (right-left)/2, y + h*46/100
	}
	x := [6]int{50, 20, 80, 20, 80, 51}
	yy := [6]int{46, 21, 21, 72, 72, 83}
	return left + (right-left)*x[i]/100, y + h*yy[i]/100
}
func (a *winUI) paintSoon()            { invalidate.Call(a.h, 0, 0) }
func (a *winUI) changeStatus(s string) { a.status = s; a.paintSoon() }
func (a *winUI) resultsCount() int     { return a.hits }
func (a *winUI) refresh() {
	a.nodes = nil
	a.rows = nil
	a.listPool = nil
	a.hits = 0
	a.childCount = 0
	a.hitMap = map[string]int{}
	if a.snap != nil {
		var kids []Entry
		for _, e := range a.snap.Folders {
			if parentRel(e.Rel) == a.focus {
				kids = append(kids, e)
			}
		}
		for _, e := range a.snap.Files {
			if parentRel(e.Rel) == a.focus {
				kids = append(kids, e)
			}
		}
		q := normalize(a.query)
		hitMap := a.hitMap
		a.childCount = len(kids)
		var hits []Entry
		if q != "" {
			hits = a.snap.Find(q)
			a.hits = len(hits)
			for _, hit := range hits {
				for p := parentRel(hit.Rel); p != ""; p = parentRel(p) {
					hitMap[p]++
				}
			}
		}
		sort.SliceStable(kids, func(i, j int) bool {
			if q == "" {
				return false
			}
			score := func(e Entry) int {
				if e.Dir {
					return hitMap[e.Rel]
				}
				if matches(e, q) {
					return 1
				}
				return 0
			}
			return score(kids[i]) > score(kids[j])
		})
		// Four immediate branches at a time. The explicit list handles wide folders.
		start := min(a.branchPage*4, len(kids))
		a.nodes = append(a.nodes, kids[start:min(start+4, len(kids))]...)
		if a.selected != nil && !a.selected.Dir && len(a.nodes) == 4 && parentRel(a.selected.Rel) != a.focus {
			for _, node := range a.nodes {
				if node.Dir && strings.HasPrefix(a.selected.Rel, node.Rel+string(filepath.Separator)) {
					a.nodes = append(a.nodes, *a.selected)
					break
				}
			}
		}
		if a.showingList && !a.overview {
			list := hits
			if strings.TrimSpace(a.query) == "" {
				list = kids
			}
			a.listPool = list
			k := min(a.listPage*rowCount, len(list))
			a.rows = append(a.rows, list[k:min(k+rowCount, len(list))]...)
		}
		label := filepath.Base(a.snap.Root)
		if a.focus != "" {
			label = filepath.Base(a.focus)
		}
		a.text(a.buttons[folderID], fmt.Sprintf("%s\n%d files indexed", label, a.snap.Counts[a.focus]))
		for i, e := range a.nodes {
			tail := "File"
			if e.Dir {
				tail = fmt.Sprintf("%d files", a.snap.Counts[e.Rel])
				if n := hitMap[e.Rel]; n > 0 {
					tail += fmt.Sprintf(" · %d matches", n)
				}
			}
			if a.selected != nil && e.Rel == a.selected.Rel {
				tail = "Selected file"
			}
			a.text(a.buttons[folderID+1+i], squashLabel(e.Name, 28)+"\n"+tail)
		}
	}
	for i, e := range a.rows {
		a.text(a.buttons[resultID+i], squashLabel(e.Name, 37))
	}
	a.text(a.buttons[listID], map[bool]string{true: "Hide matches", false: "Show matches"}[a.showingList])
	enable.Call(a.buttons[saveID], boolWin(a.snap != nil))
	enable.Call(a.buttons[scanID], boolWin(a.browsePath != "" || a.cancel != nil))
	a.layout()
}
func parentRel(p string) string {
	d := filepath.Dir(p)
	if d == "." {
		return ""
	}
	return d
}
func squashLabel(s string, n int) string {
	p := []rune(s)
	if len(p) > n {
		return string(p[:n-1]) + "…"
	}
	return s
}
func boolWin(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}

func (a *winUI) do(id int, notify uintptr) {
	switch id {
	case chooseID:
		if a.cancel != nil {
			return
		}
		p, e := dialog(a.h, false)
		if e != nil {
			a.changeStatus(e.Error())
			return
		}
		if p == "" {
			return
		}
		if e = checkDirectory(p); e != nil {
			a.changeStatus(e.Error())
			return
		}
		a.browsePath = p
		a.snap = nil
		a.selected = nil
		a.focus = ""
		a.branchPage = 0
		a.listPage = 0
		a.overview = false
		a.showingList = false
		a.changeStatus("Folder selected. Press Explore.")
		a.refresh()
	case scanID:
		if a.cancel != nil {
			a.cancel()
			a.changeStatus("Stopping after the current folder read…")
			return
		}
		if a.browsePath == "" {
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.cancel = cancel
		a.scan = make(chan scanResult, 1)
		ch := a.scan
		win, p := a.h, a.browsePath
		a.text(a.buttons[scanID], "Cancel")
		a.changeStatus("Scanning names and paths…")
		go func() {
			s, e := Inspect(ctx, p, maxItems, maxDepth)
			ch <- scanResult{s, e}
			post.Call(win, wmScanDone, 0, 0)
		}()
	case saveID:
		if a.snap == nil {
			return
		}
		p, e := dialog(a.h, true)
		if e != nil {
			a.changeStatus(e.Error())
			return
		}
		if p == "" {
			return
		}
		if e = a.snap.SaveGuide(p); e != nil {
			a.changeStatus("Guide not saved. Choose a new local .html file; existing files are not overwritten.")
			return
		}
		a.changeStatus("Guide saved: " + p)
	case queryID:
		if notify == 0x0300 {
			a.query = getEdit(a.buttons[queryID])
			a.listPage = 0
			a.branchPage = 0
			a.refresh()
		}
	case clearID:
		a.text(a.buttons[queryID], "")
		setFocus.Call(a.buttons[queryID])
	case listID:
		a.showingList = !a.showingList
		a.overview = false
		a.listPage = 0
		a.refresh()
	case homeID:
		a.focus = ""
		a.branchPage = 0
		a.refresh()
	case backID:
		a.focus = parentRel(a.focus)
		a.branchPage = 0
		a.refresh()
	case openID:
		if a.selected == nil || a.snap == nil {
			return
		}
		p, e := a.snap.Original(*a.selected)
		if e == nil {
			e = openOriginal(a.h, p)
		}
		if e != nil {
			a.changeStatus(e.Error())
			return
		}
		a.changeStatus("Asked Windows to open " + a.selected.Name)
	case inspectID:
		a.overview = false
		a.showingList = false
		a.refresh()
	case overviewID:
		a.overview = true
		a.showingList = false
		a.refresh()
	case branchPrevID, branchNextID:
		if id == branchPrevID && a.branchPage > 0 {
			a.branchPage--
		}
		if id == branchNextID {
			a.branchPage++
		}
		a.refresh()
	case prevID, nextID:
		if id == prevID && a.listPage > 0 {
			a.listPage--
		}
		if id == nextID {
			a.listPage++
		}
		a.refresh()
	default:
		if a.snap == nil {
			return
		}
		if id == folderID {
			if a.focus != "" {
				a.focus = parentRel(a.focus)
				a.branchPage = 0
				a.refresh()
			}
			return
		}
		var entry Entry
		if i := id - folderID - 1; i >= 0 && i < len(a.nodes) {
			entry = a.nodes[i]
		} else if i := id - resultID; i >= 0 && i < len(a.rows) {
			entry = a.rows[i]
		} else {
			return
		}
		a.showingList = false
		a.overview = false
		a.listPage = 0
		if entry.Dir {
			a.focus = entry.Rel
			a.branchPage = 0
			a.selected = nil
		} else {
			a.selected = &entry
		}
		a.refresh()
	}
}

func windowProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case wmSize:
		ui.layout()
		return 0
	case wmClose:
		if ui.cancel != nil {
			ui.cancel()
		}
	case wmDestroy:
		for _, f := range ui.fonts {
			if f != 0 {
				dispose.Call(f)
			}
		}
		if ui.editBrush != 0 {
			dispose.Call(ui.editBrush)
		}
		quit.Call(0)
		return 0
	case wmErase:
		return 1
	case wmPaint:
		var p paintstruct
		beginPaint.Call(h, uintptr(unsafe.Pointer(&p)))
		ui.draw(p.DC)
		endPaint.Call(h, uintptr(unsafe.Pointer(&p)))
		return 0
	case wmDraw:
		ui.drawButton((*drawitem)(unsafe.Pointer(l)))
		return 1
	case wmDpi:
		d := int(w & 0xffff)
		if d > 0 {
			ui.dpi = d
			ui.fontSetup()
			if l != 0 {
				r := (*rect)(unsafe.Pointer(l))
				setPos.Call(h, num(int(r.L)), num(int(r.T)), num(int(r.R-r.L)), num(int(r.B-r.T)), 1)
			}
			ui.layout()
		}
		return 0
	case wmMinMax:
		p := (*minmaxinfo)(unsafe.Pointer(l))
		p.MinTrack.X = int32(ui.scale(780))
		p.MinTrack.Y = int32(ui.scale(590))
		return 0
	case wmEditColor:
		textColor.Call(w, uintptr(ink))
		bkColor.Call(w, uintptr(card))
		return ui.editBrush
	case wmCommand:
		ui.do(int(w&0xffff), w>>16)
		return 0
	case wmScanDone:
		if ui.scan == nil {
			return 0
		}
		r := <-ui.scan
		ui.cancel()
		ui.cancel = nil
		ui.scan = nil
		ui.text(ui.buttons[scanID], "Explore")
		ui.focus = ""
		ui.branchPage = 0
		ui.listPage = 0
		ui.selected = nil
		ui.snap = r.snap
		ui.showingList = false
		ui.overview = false
		if r.err != nil {
			ui.changeStatus(r.err.Error())
		} else {
			ui.changeStatus(r.snap.Coverage())
		}
		ui.refresh()
		return 0
	}
	v, _, _ := def.Call(h, uintptr(m), w, l)
	return v
}
