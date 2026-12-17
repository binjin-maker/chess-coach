//go:build windows

package main

import (
	"fmt"
	"image"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"

	"kibitz/app"
	"kibitz/assets"
	"kibitz/coach"
	"kibitz/engine"
	"kibitz/ui"
)

type App struct {
	hwnd      uintptr
	scale     float64
	st        ui.State
	hits      []ui.Hit
	buf       []byte
	coach     *coach.Coach
	scanner   *app.Scanner
	store     *app.SetStore
	saved     app.Saved
	savedPath string

	engMu sync.Mutex
	eng   *engine.Engine

	refreshPending int32
	tracking       bool
	animating      bool
	lastMoves      int
	lastCur        int
	localToast     string
	localToastTil  time.Time

	flashMu   sync.Mutex
	flashRect image.Rectangle

	upd         *updater
	updApplying bool
	sel         *selector
	selPending  bool
	selMu       sync.Mutex
	selReady    *selector
	flashes     map[uintptr]*flashWin

	arrow   arrowWin
	catTick int

	hist         *app.History
	histSig      string
	histAt       time.Time
	autoReviewed int64
	endGame      int64
}

var A *App

var (
	mainProcCB   = syscall.NewCallback(mainProc)
	selectProcCB = syscall.NewCallback(selectProc)
	flashProcCB  = syscall.NewCallback(flashProc)
)

func init() { runtime.LockOSThread() }

func sleepPump(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func coachSettings(s ui.AppSettings) coach.Settings {
	gd, md := 16, 20
	switch s.Strength {
	case 0:
		gd, md = 13, 16
	case 2:
		gd, md = 18, 24
	}
	return coach.Settings{GradeDepth: gd, MaxDepth: md, Hints: s.Hints}
}

func main() {
	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3))
	} else if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	mutexName := u16("Local\\KibitzChessCoach")
	relaunched := len(os.Args) > 1 && os.Args[1] == "--relaunched"
	for i := 0; ; i++ {
		h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mutexName)))
		if h != 0 && err == syscall.Errno(ERROR_ALREADY_EXISTS) {
			windows.CloseHandle(windows.Handle(h))
			if relaunched && i < 60 {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			w, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(u16("KibitzMain"))), 0)
			if w != 0 {
				pShowWindow.Call(w, SW_RESTORE)
				pShowWindow.Call(w, SW_SHOW)
				pSetForegroundWindow.Call(w)
			}
			return
		}
		mutexHandle = h
		break
	}
	upd := newUpdater(nil)
	upd.cleanup()
	if upd.pending() && upd.swap() {
		releaseMutex()
		if upd.relaunch() {
			return
		}
	}
	dbg("start %s", versionMark)
	initJob()
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = os.TempDir()
	}
	cfg = filepath.Join(cfg, "Kibitz")
	A = &App{flashes: map[uintptr]*flashWin{}, upd: upd}
	upd.notify = A.requestRefresh
	A.savedPath = filepath.Join(cfg, "settings.json")
	A.saved = app.LoadSaved(A.savedPath)
	A.store = app.LoadStore(filepath.Join(cfg, "pieces.json"), assets.BuiltinSets)
	A.hist = app.LoadHistory(filepath.Join(cfg, "games.json"))
	book := coach.NewBook()
	go book.Load(assets.Openings)
	A.coach = coach.New(book, coachSettings(A.saved.Settings), A.requestRefresh)
	A.scanner = app.NewScanner(gdiCapture{}, A.coach, A.store, assets.BuiltinSets)
	A.scanner.Notify = A.requestRefresh
	A.scanner.OnFound = A.requestFlash
	A.st = ui.State{Set: A.saved.Settings, Version: "v" + version, AutoScroll: true, EvalFrac: 0.5, Status: "Starting…"}
	A.st.SetsCount = A.store.Learned()
	if !A.createWindow() {
		messageBox("Kibitz could not create its window.", "Kibitz")
		return
	}
	go A.restartEngine(threadCount(A.saved.Settings.Threads))
	go upd.loop()
	stop := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		A.scanner.Run(stop)
	}()
	var msg MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	close(stop)
	A.saved.Write(A.savedPath)
	A.hist.Save()
	A.engMu.Lock()
	if A.eng != nil {
		A.eng.Close()
	}
	A.engMu.Unlock()
}

func registerClass(name string, proc uintptr, cursor int, style uint32, icon uintptr) bool {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cur, _, _ := pLoadCursorW.Call(0, uintptr(cursor))
	wc := WNDCLASSEXW{Style: style, WndProc: proc, Instance: hInst, Cursor: cur, ClassName: u16(name), Icon: icon, IconSm: icon}
	wc.Size = uint32(unsafe.Sizeof(wc))
	r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	return r != 0
}

func (a *App) createWindow() bool {
	big := makeIcon(48)
	small := makeIcon(16)
	if !registerClass("KibitzMain", mainProcCB, IDC_ARROW, CS_DROPSHADOW, big) {
		return false
	}
	registerClass("KibitzSelect", selectProcCB, IDC_CROSS, 0, 0)
	registerClass("KibitzFlash", flashProcCB, IDC_ARROW, 0, 0)
	registerClass("KibitzArrow", pDefWindowProcW.Addr(), IDC_ARROW, 0, 0)
	ex := uintptr(WS_EX_APPWINDOW)
	if a.saved.Settings.OnTop {
		ex |= WS_EX_TOPMOST
	}
	w, h := int(ui.W), int(ui.H)
	x, y := 0, 0
	work := primaryWork()
	if a.saved.HasPos && onAnyMonitor(a.saved.X+40, a.saved.Y+20) {
		x, y = a.saved.X, a.saved.Y
	} else if !work.Empty() {
		x, y = work.Max.X-w-24, work.Min.Y+24
	}
	hInst, _, _ := pGetModuleHandleW.Call(0)
	hwnd, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16("KibitzMain"))), uintptr(unsafe.Pointer(u16("Kibitz"))),
		WS_POPUP|WS_MINIMIZEBOX|WS_SYSMENU|WS_CLIPCHILDREN, uintptr(int32(x)), uintptr(int32(y)), uintptr(w), uintptr(h), 0, 0, hInst, 0)
	if hwnd == 0 {
		return false
	}
	a.hwnd = hwnd
	a.scale = float64(dpiFor(hwnd)) / 96
	sw, shh := int(math.Ceil(ui.W*a.scale)), int(math.Ceil(ui.H*a.scale))
	if !a.saved.HasPos && !work.Empty() {
		x = work.Max.X - sw - 24
	}
	after := HWND_NOTOPMOST
	if a.saved.Settings.OnTop {
		after = HWND_TOPMOST
	}
	setWindowPos(hwnd, after, x, y, sw, shh, SWP_NOACTIVATE)
	pref := uint32(2)
	pDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&pref)), 4)
	pSendMessageW.Call(hwnd, WM_SETICON, 1, big)
	pSendMessageW.Call(hwnd, WM_SETICON, 0, small)
	pRegisterHotKey.Call(hwnd, 1, MOD_CONTROL|MOD_SHIFT|MOD_NOREPEAT, 'K')
	a.refresh()
	pShowWindow.Call(hwnd, SW_SHOW)
	pUpdateWindow.Call(hwnd)
	pSetTimer.Call(hwnd, 2, 500, 0)
	pSetTimer.Call(hwnd, 3, 60, 0)
	a.scheduleBlink()
	return true
}

func makeIcon(size int) uintptr {
	c := ui.NewCanvas(float64(size), float64(size), 1)
	c.Logo(0, 0, float64(size))
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bmi := BITMAPINFO{Header: BITMAPINFOHEADER{Size: 40, Width: int32(size), Height: -int32(size), Planes: 1, BitCount: 32, Compression: BI_RGB}}
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return 0
	}
	dst := unsafe.Slice((*byte)(bits), size*size*4)
	src := c.Img.Pix
	for i := 0; i < size*size; i++ {
		al := int(src[i*4+3])
		un := func(v byte) byte {
			if al == 0 {
				return 0
			}
			x := int(v) * 255 / al
			if x > 255 {
				x = 255
			}
			return byte(x)
		}
		dst[i*4] = un(src[i*4+2])
		dst[i*4+1] = un(src[i*4+1])
		dst[i*4+2] = un(src[i*4])
		dst[i*4+3] = byte(al)
	}
	mask := make([]byte, ((size+15)/16)*2*size)
	hmask, _, _ := pCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, uintptr(unsafe.Pointer(&mask[0])))
	ii := ICONINFO{FIcon: 1, HbmMask: hmask, HbmColor: hbm}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(hbm)
	pDeleteObject.Call(hmask)
	return icon
}

func (a *App) requestRefresh() {
	atomic.StoreInt32(&a.refreshPending, 1)
}

func (a *App) requestFlash(r image.Rectangle) {
	a.flashMu.Lock()
	a.flashRect = r
	a.flashMu.Unlock()
	if a.hwnd != 0 {
		postMessage(a.hwnd, WM_APP_FLASH, 0, 0)
	}
}

func (a *App) toastLocal(t string) {
	a.localToast = t
	a.localToastTil = time.Now().Add(2500 * time.Millisecond)
	a.refresh()
}

func (a *App) refresh() {
	v := a.coach.Snapshot()
	st, kind, detail := a.scanner.Status()
	a.st.V = v
	a.st.Status, a.st.StatusKind, a.st.Detail = st, kind, detail
	a.st.Paused = a.scanner.Paused()
	toast, _ := a.scanner.Toast()
	if toast == "" && time.Now().Before(a.localToastTil) {
		toast = a.localToast
	}
	a.st.Toast = toast
	a.st.SetsCount = a.store.Learned()
	a.engMu.Lock()
	if a.eng != nil {
		a.st.EngineName = a.eng.Name
	}
	a.engMu.Unlock()
	a.st.UpdState, a.st.UpdVer, a.st.UpdPct = a.upd.snapshot()
	if a.st.UpdState == updReady && !a.updApplying && kind != 1 && !a.st.V.Active {
		a.updApplying = true
		a.localToast = "Updating to " + a.st.UpdVer + " — restarting…"
		a.localToastTil = time.Now().Add(5 * time.Second)
		a.st.Toast = a.localToast
		pSetTimer.Call(a.hwnd, 4, 1800, 0)
	}
	if len(v.Moves) != a.lastMoves || v.Cur != a.lastCur {
		a.st.AutoScroll = true
		a.lastMoves, a.lastCur = len(v.Moves), v.Cur
	}
	target := ui.EvalFraction(v)
	if !v.Active {
		target = 0.5
	}
	if math.Abs(target-a.st.EvalFrac) > 0.002 && !a.animating {
		a.animating = true
		pSetTimer.Call(a.hwnd, 1, 16, 0)
	}
	a.syncArrow()
	a.syncCat()
	a.syncHistory()
	invalidate(a.hwnd)
}

func (a *App) setReview(rv coach.Review, live bool) {
	old := a.st.Review
	follow := old == nil || old.ID != rv.ID || a.st.ReviewPly >= len(old.Moves)
	a.st.Review = &rv
	a.st.ReviewPos = rv.Positions()
	a.st.ReviewLive = live
	if follow || a.st.ReviewPly > len(rv.Moves) {
		a.st.ReviewPly = len(rv.Moves)
	}
}

func (a *App) openReview(rv coach.Review, live bool, from int) {
	a.st.Review = nil
	a.setReview(rv, live)
	a.st.Page, a.st.ReviewTab, a.st.ReviewFrom = ui.PageReview, 0, from
}

func (a *App) syncHistory() {
	v := a.st.V
	a.st.LiveID = v.GameID
	pend := 0
	for _, m := range v.Moves {
		if m.Pending {
			pend++
		}
	}
	sig := fmt.Sprintf("%d|%d|%d|%d", v.GameID, len(v.Moves), pend, v.Terminal)
	if v.Active && (sig != a.histSig || time.Since(a.histAt) > 15*time.Second) {
		a.histSig, a.histAt = sig, time.Now()
		if rv, ok := a.coach.Review(); ok {
			if app.Worth(&rv) {
				a.hist.Put(rv)
				pSetTimer.Call(a.hwnd, 8, 2500, 0)
			}
			if a.st.Page == ui.PageReview && a.st.ReviewLive && a.st.Review != nil && a.st.Review.ID == rv.ID {
				a.setReview(rv, true)
			}
		}
	}
	a.st.Games = a.hist.Games()
	if v.Terminal != coach.TermNone && v.GameID != 0 && v.Cur == len(v.Moves) && a.endGame != v.GameID {
		a.endGame = v.GameID
		pSetTimer.Call(a.hwnd, 9, 4000, 0)
	}
}

func (a *App) autoReview() {
	v := a.st.V
	if v.Terminal == coach.TermNone || v.GameID != a.endGame || a.autoReviewed == v.GameID || a.st.Page == ui.PageSettings {
		return
	}
	a.autoReviewed = v.GameID
	if rv, ok := a.coach.Review(); ok && len(rv.Moves) >= 2 {
		a.openReview(rv, true, ui.PageMain)
		invalidate(a.hwnd)
	}
}

func (a *App) reviewStep(id string) {
	rv := a.st.Review
	if rv == nil {
		return
	}
	n := len(rv.Moves)
	p := a.st.ReviewPly
	switch id {
	case "rv_first":
		p = 0
	case "rv_prev":
		p--
	case "rv_next":
		p++
	case "rv_last":
		p = n
	case "rv_mistake":
		found := -1
		for k := 1; k <= n && found < 0; k++ {
			j := (p+k-1)%n + 1
			m := rv.Moves[j-1]
			if m.Color == rv.User && m.Graded {
				switch m.Class {
				case coach.CInaccuracy, coach.CMistake, coach.CMiss, coach.CBlunder:
					found = j
				}
			}
		}
		if found < 0 {
			a.toastLocal("No mistakes in this game — nice!")
			return
		}
		p = found
	}
	if p < 0 {
		p = 0
	}
	if p > n {
		p = n
	}
	a.st.ReviewPly, a.st.ReviewTab = p, 1
}

func (a *App) syncCat() {
	if !a.st.Set.Coach {
		a.st.Cat = ui.CatSays{}
		a.st.CatTyping = false
		return
	}
	cs := ui.CatLine(a.st.V, ui.CatContext(&a.st))
	if cs.Key != a.st.Cat.Key {
		a.st.CatTyping, a.st.CatShown = true, 0
		a.st.Pose.Pop = 0.01
		a.catTick = 0
		pSetTimer.Call(a.hwnd, 5, 40, 0)
	}
	a.st.Cat = cs
}

func (a *App) catStep() {
	n := utf8.RuneCountInString(a.st.Cat.Text)
	a.catTick++
	if a.st.CatTyping {
		a.st.CatShown += 3
		a.st.Pose.Talk = (a.catTick/2)%2 == 0
		if a.st.CatShown >= n {
			a.st.CatTyping = false
			a.st.Pose.Talk = false
		}
	}
	if a.st.Pose.Pop > 0 {
		a.st.Pose.Pop += 0.1
		if a.st.Pose.Pop >= 1 {
			a.st.Pose.Pop = 0
		}
	}
	if !a.st.CatTyping && a.st.Pose.Pop == 0 {
		pKillTimer.Call(a.hwnd, 5)
	}
	invalidate(a.hwnd)
}

func (a *App) scheduleBlink() {
	pSetTimer.Call(a.hwnd, 6, uintptr(2200+rand.Intn(3800)), 0)
}

func (a *App) blink() {
	a.scheduleBlink()
	if !a.st.Set.Coach || !a.panelVisible() {
		return
	}
	switch rand.Intn(10) {
	case 0:
		a.st.Pose.Ear = 1
	case 1:
		a.st.Pose.Ear = 2
	default:
		a.st.Pose.Blink = true
	}
	invalidate(a.hwnd)
	pSetTimer.Call(a.hwnd, 7, 150, 0)
}

func (a *App) paint() {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	img, hits := ui.Render(&a.st, a.scale)
	a.hits = hits
	n := len(img.Pix)
	if len(a.buf) != n {
		a.buf = make([]byte, n)
	}
	p := img.Pix
	for i := 0; i < n; i += 4 {
		a.buf[i] = p[i+2]
		a.buf[i+1] = p[i+1]
		a.buf[i+2] = p[i]
		a.buf[i+3] = 255
	}
	b := img.Bounds()
	blitBGRA(hdc, 0, 0, b.Dx(), b.Dy(), a.buf)
	pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (a *App) logical(x, y int) (float64, float64) {
	return float64(x) / a.scale, float64(y) / a.scale
}

func (a *App) saveSettings() {
	a.saved.Settings = a.st.Set
	r := windowRect(a.hwnd)
	a.saved.X, a.saved.Y, a.saved.HasPos = int(r.Left), int(r.Top), true
	a.saved.Write(a.savedPath)
}

var mutexHandle uintptr

func releaseMutex() {
	if mutexHandle != 0 {
		windows.CloseHandle(windows.Handle(mutexHandle))
		mutexHandle = 0
	}
}

func (a *App) applyUpdate() {
	if st, _, _ := a.upd.snapshot(); st != updReady || !a.upd.pending() {
		return
	}
	a.saveSettings()
	a.hist.Save()
	if !a.upd.swap() {
		a.upd.set(updFailed, "")
		a.updApplying = false
		a.toastLocal("Couldn't install the update")
		return
	}
	a.engMu.Lock()
	if a.eng != nil {
		a.eng.Close()
	}
	a.engMu.Unlock()
	pShowWindow.Call(a.hwnd, SW_HIDE)
	releaseMutex()
	a.upd.relaunch()
	os.Exit(0)
}

func (a *App) restartEngine(threads int) {
	a.coach.SetEngine(nil, "")
	a.engMu.Lock()
	old := a.eng
	a.eng = nil
	a.engMu.Unlock()
	if old != nil {
		old.Close()
	}
	e, err := startEngine(threads)
	if err != nil {
		a.coach.SetEngine(nil, err.Error())
		a.requestRefresh()
		return
	}
	a.engMu.Lock()
	a.eng = e
	a.engMu.Unlock()
	a.coach.SetEngine(e, "")
	a.requestRefresh()
}

func (a *App) action(id string) {
	dbg("action %s", id)
	set := &a.st.Set
	if strings.HasPrefix(id, "rvp") {
		if k, err := strconv.Atoi(id[3:]); err == nil {
			a.st.ReviewTab, a.st.ReviewPly = 1, k
		}
		a.refresh()
		return
	}
	if strings.HasPrefix(id, "gm") && id != "gm_back" {
		if i, err := strconv.Atoi(id[2:]); err == nil && i >= 0 && i < len(a.st.Games) {
			g := a.st.Games[i]
			a.openReview(g, g.ID == a.st.V.GameID, ui.PageGames)
		}
		a.refresh()
		return
	}
	switch id {
	case "close":
		postMessage(a.hwnd, WM_CLOSE, 0, 0)
	case "min":
		pShowWindow.Call(a.hwnd, SW_MINIMIZE)
	case "gear":
		if a.st.Page == ui.PageSettings {
			a.st.Page = ui.PageMain
		} else {
			a.st.Page = ui.PageSettings
		}
	case "done":
		a.st.Page = 0
	case "pause":
		a.scanner.SetPaused(!a.scanner.Paused())
	case "pin", "tg_top":
		set.OnTop = !set.OnTop
		after := HWND_NOTOPMOST
		if set.OnTop {
			after = HWND_TOPMOST
		}
		setWindowPos(a.hwnd, after, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
		a.saveSettings()
	case "find":
		a.scanner.Find()
		a.toastLocal("Looking for a chessboard…")
	case "select":
		a.startSelect()
	case "flip":
		a.coach.Flip()
		a.toastLocal("Flipped — reading the board again")
	case "learn":
		a.scanner.Learn()
	case "str0", "str1", "str2":
		set.Strength = int(id[3] - '0')
		a.coach.SetSettings(coachSettings(*set))
		a.saveSettings()
	case "thr0", "thr1", "thr2":
		lvl := int(id[3] - '0')
		if lvl != set.Threads {
			set.Threads = lvl
			go a.restartEngine(threadCount(lvl))
			a.saveSettings()
		}
	case "tg_eval":
		set.ShowEval = !set.ShowEval
		a.saveSettings()
	case "tg_hints":
		set.Hints = !set.Hints
		a.coach.SetSettings(coachSettings(*set))
		a.saveSettings()
	case "tg_opp":
		set.GradeOpp = !set.GradeOpp
		a.saveSettings()
	case "tg_coach":
		set.Coach = !set.Coach
		a.saveSettings()
	case "tg_auto":
		set.AutoShow = !set.AutoShow
		a.saveSettings()
	case "forget":
		a.scanner.ResetStyles()
	case "update":
		a.applyUpdate()
	case "chk":
		go a.upd.check()
	case "games":
		if a.st.Page == ui.PageGames {
			a.st.Page = ui.PageMain
		} else {
			a.st.Page = ui.PageGames
		}
	case "gm_back":
		a.st.Page = ui.PageMain
	case "review":
		if rv, ok := a.coach.Review(); ok {
			a.openReview(rv, true, ui.PageMain)
		} else {
			a.toastLocal("Play a move first")
		}
	case "rv_back":
		a.st.Page = a.st.ReviewFrom
	case "rvt0", "rvt1":
		a.st.ReviewTab = int(id[3] - '0')
	case "rv_first", "rv_prev", "rv_next", "rv_last", "rv_mistake":
		a.reviewStep(id)
	case "hint":
		if _, revealed := ui.HintState(&a.st); revealed {
			a.st.RevealFEN, a.st.HideFEN = "", a.st.V.FEN
		} else {
			a.st.RevealFEN, a.st.HideFEN = a.st.V.FEN, ""
		}
	}
	a.refresh()
}

func mainProc(hwnd, msg, wp, lp uintptr) uintptr {
	a := A
	if a == nil || (a.hwnd != 0 && hwnd != a.hwnd) {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	}
	switch msg {
	case WM_NCHITTEST:
		x, y := screenToClient(hwnd, loword(lp), hiword(lp))
		lx, ly := a.logical(x, y)
		if ui.HeaderDrag(lx, ly, a.hits) {
			return HTCAPTION
		}
		return HTCLIENT
	case WM_SETCURSOR:
		if loword(lp) == HTCLIENT {
			id := a.st.Hover
			cur := uintptr(IDC_ARROW)
			if id != "" && id != "list" {
				cur = IDC_HAND
			}
			hc, _, _ := pLoadCursorW.Call(0, cur)
			pSetCursor.Call(hc)
			return 1
		}
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		a.paint()
		return 0
	case WM_MOUSEMOVE:
		lx, ly := a.logical(loword(lp), hiword(lp))
		id := ui.HitTest(a.hits, lx, ly)
		if !a.tracking {
			tme := TRACKMOUSEEVENT{Flags: TME_LEAVE, HwndTrack: hwnd}
			tme.Size = uint32(unsafe.Sizeof(tme))
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.tracking = true
		}
		if id != a.st.Hover {
			a.st.Hover = id
			invalidate(hwnd)
		}
		return 0
	case WM_MOUSELEAVE:
		a.tracking = false
		if a.st.Hover != "" {
			a.st.Hover = ""
			invalidate(hwnd)
		}
		return 0
	case WM_LBUTTONDOWN:
		dbg("lbuttondown %d %d", loword(lp), hiword(lp))
		lx, ly := a.logical(loword(lp), hiword(lp))
		a.st.Pressed = ui.HitTest(a.hits, lx, ly)
		pSetCapture.Call(hwnd)
		invalidate(hwnd)
		return 0
	case WM_LBUTTONUP:
		dbg("lbuttonup %d %d pressed=%s", loword(lp), hiword(lp), a.st.Pressed)
		pReleaseCapture.Call()
		lx, ly := a.logical(loword(lp), hiword(lp))
		id := ui.HitTest(a.hits, lx, ly)
		pressed := a.st.Pressed
		a.st.Pressed = ""
		if id != "" && id == pressed && id != "list" {
			a.action(id)
		}
		invalidate(hwnd)
		return 0
	case WM_MOUSEWHEEL:
		delta := float64(hiword(wp)) / 120
		a.st.Scroll -= delta * 46
		a.st.AutoScroll = false
		invalidate(hwnd)
		return 0
	case WM_TIMER:
		switch wp {
		case 1:
			target := ui.EvalFraction(a.st.V)
			if !a.st.V.Active {
				target = 0.5
			}
			d := target - a.st.EvalFrac
			if math.Abs(d) < 0.002 {
				a.st.EvalFrac = target
				a.animating = false
				pKillTimer.Call(hwnd, 1)
			} else {
				a.st.EvalFrac += d * 0.18
			}
			invalidate(hwnd)
		case 2:
			if a.st.Toast != "" {
				a.refresh()
			}
		case 3:
			if atomic.SwapInt32(&a.refreshPending, 0) == 1 {
				a.refresh()
			}
		case 4:
			pKillTimer.Call(hwnd, 4)
			a.applyUpdate()
		case 5:
			a.catStep()
		case 6:
			a.blink()
		case 7:
			pKillTimer.Call(hwnd, 7)
			a.st.Pose.Blink, a.st.Pose.Ear = false, 0
			invalidate(hwnd)
		case 8:
			pKillTimer.Call(hwnd, 8)
			a.hist.Save()
		case 9:
			pKillTimer.Call(hwnd, 9)
			a.autoReview()
		}
		return 0
	case WM_HOTKEY:
		vis, _, _ := pIsWindowVisible.Call(hwnd)
		ic, _, _ := pIsIconic.Call(hwnd)
		if vis != 0 && ic == 0 {
			pShowWindow.Call(hwnd, SW_HIDE)
		} else {
			pShowWindow.Call(hwnd, SW_RESTORE)
			pShowWindow.Call(hwnd, SW_SHOW)
			pSetForegroundWindow.Call(hwnd)
		}
		a.refresh()
		return 0
	case WM_SIZE:
		a.requestRefresh()
	case WM_DPICHANGED:
		a.scale = float64(hiword(wp)) / 96
		if a.scale <= 0 {
			a.scale = 1
		}
		r := (*RECT)(unsafe.Pointer(lp))
		setWindowPos(hwnd, 0, int(r.Left), int(r.Top), int(math.Ceil(ui.W*a.scale)), int(math.Ceil(ui.H*a.scale)), SWP_NOZORDER|SWP_NOACTIVATE)
		invalidate(hwnd)
		return 0
	case WM_APP_SELECT:
		a.openSelector()
		return 0
	case WM_APP_FLASH:
		a.flashMu.Lock()
		r := a.flashRect
		a.flashMu.Unlock()
		a.showFlash(r)
		return 0
	case WM_KEYDOWN:
		if a.st.Page == ui.PageReview {
			ids := map[uintptr]string{VK_LEFT: "rv_prev", VK_RIGHT: "rv_next", VK_HOME: "rv_first", VK_END: "rv_last"}
			if id, ok := ids[wp]; ok {
				a.reviewStep(id)
				invalidate(hwnd)
				return 0
			}
		}
	case WM_CLOSE:
		a.hideArrow()
		a.hist.Save()
		a.saveSettings()
		pUnregisterHotKey.Call(hwnd, 1)
		pDestroyWindow.Call(hwnd)
		return 0
	case WM_DESTROY:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}
