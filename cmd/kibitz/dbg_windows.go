//go:build windows

package main

import (
	"fmt"
	"os"
	"time"
)

var dbgFile *os.File

func dbg(format string, args ...any) {
	if dbgFile == nil {
		p := os.Getenv("KIBITZ_LOG")
		if p == "" {
			return
		}
		dbgFile, _ = os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if dbgFile == nil {
			return
		}
	}
	fmt.Fprintf(dbgFile, "%s "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
}
