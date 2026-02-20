package main

import (
	"os"
	"os/exec"
	"strings"
)

var wasOnline = true

func inetBlock() string {
	data, err := os.ReadFile("/sys/class/net/" + netIface + "/operstate")
	online := err == nil && strings.TrimSpace(string(data)) == "up"

	if online != wasOnline {
		if online {
			exec.Command("notify-send", "Network", "Link restored", "--urgency=normal").Run()
		} else {
			exec.Command("notify-send", "Network", "Link lost", "--urgency=critical").Run()
		}
		wasOnline = online
	}

	var icon string
	switch {
	case !online:
		icon = "󱙝"
	case online:
		if exec.Command("ping", "-c", "1", "-W", "1", "1.1.1.1").Run() != nil {
			icon = "󱚼"
		} else {
			icon = "󱚻"
		}
	}

	return wal(icon)
}
