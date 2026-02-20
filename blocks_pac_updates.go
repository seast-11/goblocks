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
		return wal(fmt.Sprintf("󰊠 %d updates", count))
	}
	return wal("󰄳 up to date")
}
