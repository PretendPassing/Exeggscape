//go:build !windows

package ui

import "fmt"

func Run() error {
	return fmt.Errorf("the Exeggscape desktop app runs on Windows; use exeggscape-cli on this platform")
}
