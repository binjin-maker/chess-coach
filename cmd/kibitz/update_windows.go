//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"kibitz/app"
	"kibitz/ui"
)

const (
	repoRaw  = "https://raw.githubusercontent.com/binjin-maker/chess-coach/main/"
	exeAsset = "Kibitz.ex_"
)

var (
	wininet              = windows.NewLazySystemDLL("wininet.dll")
	pInternetOpenW       = wininet.NewProc("InternetOpenW")
	pInternetSetOptionW  = wininet.NewProc("InternetSetOptionW")
	pInternetOpenUrlW    = wininet.NewProc("InternetOpenUrlW")
	pHttpQueryInfoW      = wininet.NewProc("HttpQueryInfoW")
	pInternetReadFile    = wininet.NewProc("InternetReadFile")
	pInternetCloseHandle = wininet.NewProc("InternetCloseHandle")
)

type updater struct {
	mu      sync.Mutex
	state   int
	remote  string
	pct     int
	exe     string
	newPath string
	oldPath string
	tmpPath string
	notify  func()
}

func newUpdater(notify func()) *updater {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	return &updater{exe: exe, newPath: exe + ".new", oldPath: exe + ".old", tmpPath: exe + ".dl", notify: notify}
}

func (u *updater) cleanup() {
	os.Remove(u.oldPath)
	os.Remove(u.tmpPath)
}

func (u *updater) pending() bool {
	st, err := os.Stat(u.newPath)
	return err == nil && st.Size() > 1<<20
}

func (u *updater) swap() bool {
	os.Remove(u.oldPath)
	if err := os.Rename(u.exe, u.oldPath); err != nil {
		return false
	}
	if err := os.Rename(u.newPath, u.exe); err != nil {
		os.Rename(u.oldPath, u.exe)
		return false
	}
	return true
}

func (u *updater) relaunch() bool {
	cmd := exec.Command(u.exe, "--relaunched")
	cmd.Dir = filepath.Dir(u.exe)
	return cmd.Start() == nil
}

func (u *updater) snapshot() (int, string, int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state, u.remote, u.pct
}

func (u *updater) set(state int, remote string) {
	u.mu.Lock()
	u.state = state
	if remote != "" {
		u.remote = remote
	}
	u.mu.Unlock()
	if u.notify != nil {
		u.notify()
	}
}

func httpGet(url string, progress func(done, total int)) ([]byte, error) {
	hi, _, _ := pInternetOpenW.Call(uintptr(unsafe.Pointer(u16("Kibitz-Updater"))), 0, 0, 0, 0)
	if hi == 0 {
		return nil, errors.New("no internet")
	}
	defer pInternetCloseHandle.Call(hi)
	ct, rt := uint32(12000), uint32(30000)
	pInternetSetOptionW.Call(hi, 2, uintptr(unsafe.Pointer(&ct)), 4)
	pInternetSetOptionW.Call(hi, 6, uintptr(unsafe.Pointer(&rt)), 4)
	headers := u16("Cache-Control: no-cache\r\nPragma: no-cache\r\n")
	flags := uintptr(0x80000000 | 0x04000000 | 0x00000100 | 0x00000200)
	hu, _, _ := pInternetOpenUrlW.Call(hi, uintptr(unsafe.Pointer(u16(url))), uintptr(unsafe.Pointer(headers)), ^uintptr(0), flags, 0)
	if hu == 0 {
		return nil, errors.New("offline")
	}
	defer pInternetCloseHandle.Call(hu)
	var code uint32
	sz := uint32(4)
	pHttpQueryInfoW.Call(hu, 19|0x20000000, uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&sz)), 0)
	if code != 200 {
		return nil, fmt.Errorf("HTTP %d", code)
	}
	var total uint32
	sz = 4
	pHttpQueryInfoW.Call(hu, 5|0x20000000, uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&sz)), 0)
	var out []byte
	if total > 0 {
		out = make([]byte, 0, total)
	}
	buf := make([]byte, 1<<16)
	for {
		var got uint32
		r, _, _ := pInternetReadFile.Call(hu, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&got)))
		if r == 0 {
			return nil, errors.New("download interrupted")
		}
		if got == 0 {
			break
		}
		out = append(out, buf[:got]...)
		if progress != nil {
			progress(len(out), int(total))
		}
	}
	return out, nil
}

func (u *updater) check() {
	u.mu.Lock()
	if u.state == updChecking || u.state == updDownloading || u.state == updReady {
		u.mu.Unlock()
		return
	}
	u.state = updChecking
	u.mu.Unlock()
	if u.notify != nil {
		u.notify()
	}
	data, err := httpGet(fmt.Sprintf("%sversion.txt?t=%d", repoRaw, time.Now().UnixNano()), nil)
	if err != nil || len(data) == 0 || len(data) > 64 {
		u.set(updOffline, "")
		return
	}
	remote := app.CleanVersion(data)
	if remote == "" || app.CompareVersions(remote, version) <= 0 {
		u.set(updUpToDate, remote)
		return
	}
	u.set(updDownloading, remote)
	last := time.Now()
	bin, err := httpGet(fmt.Sprintf("%s%s?t=%d", repoRaw, exeAsset, time.Now().UnixNano()), func(done, total int) {
		if total > 0 && time.Since(last) > 250*time.Millisecond {
			last = time.Now()
			u.mu.Lock()
			u.pct = done * 100 / total
			u.mu.Unlock()
			if u.notify != nil {
				u.notify()
			}
		}
	})
	if err != nil || len(bin) < 1<<20 || bin[0] != 'M' || bin[1] != 'Z' || app.FindVersionMark(bin) != remote {
		u.set(updFailed, "")
		return
	}
	if err := os.WriteFile(u.tmpPath, bin, 0o755); err != nil {
		u.set(updFailed, "")
		return
	}
	os.Remove(u.newPath)
	if err := os.Rename(u.tmpPath, u.newPath); err != nil {
		os.Remove(u.tmpPath)
		u.set(updFailed, "")
		return
	}
	u.set(updReady, remote)
}

func (u *updater) loop() {
	time.Sleep(4 * time.Second)
	for {
		u.check()
		st, _, _ := u.snapshot()
		if st == updReady {
			return
		}
		time.Sleep(4 * time.Hour)
	}
}

const (
	updIdle        = ui.UpdIdle
	updChecking    = ui.UpdChecking
	updUpToDate    = ui.UpdUpToDate
	updDownloading = ui.UpdDownloading
	updReady       = ui.UpdReady
	updFailed      = ui.UpdFailed
	updOffline     = ui.UpdOffline
)
