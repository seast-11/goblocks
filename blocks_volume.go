package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func volBlock() string {
	out, err := exec.Command("amixer", "get", "Master").Output()
	if err != nil {
		return ""
	}

	var vol int
	muted := false
	for line := range strings.SplitSeq(string(out), "\n") {
		if !strings.Contains(line, "Playback") || !strings.Contains(line, "%") {
			continue
		}
		s := line[strings.Index(line, "[")+1:]
		s = s[:strings.Index(s, "%")]
		vol, _ = strconv.Atoi(strings.TrimSpace(s))
		if strings.Contains(line, "[off]") {
			muted = true
		}
		break
	}

	if muted {
		vol = 0
	}

	var icon string
	switch {
	case vol == 0:
		icon = "󰖁"
	case vol > 70:
		icon = "󰕾"
	case vol > 30:
		icon = "󰖀"
	default:
		icon = "󰕿"
	}

	return wal(fmt.Sprintf("%s %d%%", icon, vol))
}
