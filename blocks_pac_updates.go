package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func pacUpdatesBlock() string {
	out, _ := exec.Command("checkupdates").Output()
	count := 0
	for line := range strings.SplitSeq(string(out), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}

	if count > 0 {
		return walFg(ColorRed, fmt.Sprintf("󰊠 %d", count))
	}
	return walFg(ColorGreen, "󰄳")
}
