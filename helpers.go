package main

import (
	"fmt"
	"os"
	"os/exec"
)

func humanBytes(b uint64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%3.1fG", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%3.1fM", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%3.0fK", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%3dB", b)
	}
}

func setRoot(debug bool, blocks string) {
	if debug {
		fmt.Println(blocks)
	} else {
		if err := exec.Command("xsetroot", "-name", blocks).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "xsetroot:", err)
		}
	}
}
