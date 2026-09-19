//go:build windows

package main

import (
	"exeggscape/internal/ui"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

func writeCrashLog(v any) {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	text := fmt.Sprintf("Exeggscape crash at %s\n\n%v\n\n%s", time.Now().Format(time.RFC3339), v, debug.Stack())
	_ = os.WriteFile(filepath.Join(dir, "Exeggscape_crash.log"), []byte(text), 0644)
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			writeCrashLog(r)
		}
	}()
	if err := ui.Run(); err != nil {
		writeCrashLog(err)
	}
}
