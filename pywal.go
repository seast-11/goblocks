package main

import (
	"fmt"
	"os"
	"strings"
)

var (
	walBG = "#000000"
	walFG = "#ffffff"
)

func refreshWalColors() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	data, err := os.ReadFile(home + "/.cache/wal/colors")
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) >= 1 {
		walBG = strings.TrimSpace(lines[0])
	}
	if len(lines) >= 7 {
		walFG = strings.TrimSpace(lines[6])
	}
}

func wal(s string) string {
	return fmt.Sprintf("^b%s^^c%s^ %s ^d^", walBG, walFG, s)
}
