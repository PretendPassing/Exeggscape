//go:build !windows

package main

import (
	"exeggscape/internal/ui"
	"fmt"
)

func main() {
	if err := ui.Run(); err != nil {
		fmt.Println(err)
	}
}
