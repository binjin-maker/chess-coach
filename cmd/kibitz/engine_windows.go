//go:build windows

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"kibitz/assets"
	"kibitz/engine"
)

var jobHandle uintptr

func initJob() {
	h, _, _ := pCreateJobObjectW.Call(0, 0)
	if h == 0 {
		return
	}
	type basicLimit struct {
		PerProcessUserTimeLimit int64
		PerJobUserTimeLimit     int64
		LimitFlags              uint32
		MinimumWorkingSetSize   uintptr
		MaximumWorkingSetSize   uintptr
		ActiveProcessLimit      uint32
		Affinity                uintptr
		PriorityClass           uint32
		SchedulingClass         uint32
	}
	type ioCounters struct {
		A, B, C, D, E, F uint64
	}
	type extLimit struct {
		Basic                 basicLimit
		IoInfo                ioCounters
		ProcessMemoryLimit    uintptr
		JobMemoryLimit        uintptr
		PeakProcessMemoryUsed uintptr
		PeakJobMemoryUsed     uintptr
	}
	var info extLimit
	info.Basic.LimitFlags = 0x2000
	r, _, _ := pSetInformationJobObject.Call(h, 9, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if r != 0 {
		jobHandle = h
	}
}

func assignToJob(pid int) {
	if jobHandle == 0 || pid == 0 {
		return
	}
	ph, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return
	}
	pAssignProcessToJobObject.Call(jobHandle, uintptr(ph))
	windows.CloseHandle(ph)
}

func enginePath() (string, error) {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "stockfish.exe")
		if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
			return p, nil
		}
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "Kibitz")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, assets.EngineName)
	gz := assets.EngineGz
	want := int64(binary.LittleEndian.Uint32(gz[len(gz)-4:]))
	if st, err := os.Stat(path); err == nil && st.Size() == want {
		return path, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, zr)
	f.Close()
	zr.Close()
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	os.Remove(path)
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}

func threadCount(level int) int {
	n := runtime.NumCPU()
	switch level {
	case 0:
		if n <= 2 {
			return 1
		}
		return 2
	case 2:
		t := n - 1
		if t < 1 {
			t = 1
		}
		if t > 32 {
			t = 32
		}
		return t
	}
	t := n / 2
	if t < 1 {
		t = 1
	}
	if t > 8 {
		t = 8
	}
	return t
}

func startEngine(threads int) (*engine.Engine, error) {
	if len(assets.EngineGz) == 0 {
		return nil, errors.New("no engine bundled")
	}
	path, err := enginePath()
	if err != nil {
		return nil, err
	}
	prep := func(c *exec.Cmd) {
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		c.Dir = filepath.Dir(path)
	}
	e, err := engine.Start(path, prep, map[string]string{"Threads": strconv.Itoa(threads), "Hash": "128"})
	if err != nil {
		return nil, err
	}
	assignToJob(e.Pid())
	return e, nil
}
