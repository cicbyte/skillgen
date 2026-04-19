package ui

import "fmt"

func getTerminalWidth() (int, error) {
	return 0, fmt.Errorf("not supported on windows")
}
