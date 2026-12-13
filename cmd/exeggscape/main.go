package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"exeggscape/internal/ui"
)

func crashLog(value any) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "Exeggscape")
	_ = os.MkdirAll(dir, 0700)
	_ = os.WriteFile(filepath.Join(dir, "crash.log"), []byte(fmt.Sprintf("%s\n%v\n%s", time.Now().Format(time.RFC3339), value, debug.Stack())), 0600)
}

func main() {
	defer func() {
		if v := recover(); v != nil {
			crashLog(v)
			os.Exit(1)
		}
	}()
	if err := ui.Run(); err != nil {
		crashLog(err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
