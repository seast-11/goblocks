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

// loadWalColors pulls the pywal palette once at startup. It must be
// called before block goroutines are spawned: walBG/walFG are read-only
// from that point on, which is what makes them race-free.
func loadWalColors() {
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

func walFg(fg, s string) string {
	return fmt.Sprintf("^b%s^^c%s^ %s ^d^", walBG, fg, s)
}

func walFgSegment(fg, s string) string {
	return fmt.Sprintf("^b%s^^c%s^%s^d^", walBG, fg, " "+s)
}
