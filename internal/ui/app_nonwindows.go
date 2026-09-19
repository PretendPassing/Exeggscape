//go:build !windows

package ui

import "fmt"

func Run() error { return fmt.Errorf("Exeggscape GUI is available on Windows") }
