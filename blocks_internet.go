package main

import (
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

func reachable(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func hasDefaultRoute() bool {
	out, err := exec.Command("ip", "route", "show", "default").Output()
	if err != nil {
		return false
	}
	return len(out) > 0
}

// linkUp reports whether the active interface's operstate is "up".
func linkUp() bool {
	iface := activeNetIface()
	if iface == "" {
		return false
	}
	data, err := os.ReadFile("/sys/class/net/" + iface + "/operstate")
	return err == nil && strings.TrimSpace(string(data)) == "up"
}

// newInetBlock returns an internet block that owns its link-state memory.
// The closure captures wasOnline, so the block is goroutine-local: no globals.
func newInetBlock() func() string {
	wasOnline := linkUp() // start from reality, not an assumption

	return func() string {
		online := linkUp()

		if online != wasOnline {
			if online {
				exec.Command("notify-send", "Network", "Link restored", "--urgency=normal").Run()
			} else {
				exec.Command("notify-send", "Network", "Link lost", "--urgency=critical").Run()
			}
			wasOnline = online
		}

		var icon string
		var fg string
		switch {
		case !online:
			icon = "󱙝"
			fg = ColorRed
		case online:
			if reachable("1.1.1.1:443") {
				icon = "󱚻"
				fg = ColorGreen
			} else if hasDefaultRoute() {
				icon = "󱚼"
				fg = ColorYellow
			} else {
				icon = "󱙝"
				fg = ColorRed
			}
		}

		return walFg(fg, icon)
	}
}
