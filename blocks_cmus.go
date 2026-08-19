package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func cmusBlock() string {
	out, err := exec.Command("cmus-remote", "-Q").Output()
	if err != nil {
		return wal("")
	}

	info := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := scanner.Text()
		if after, ok := strings.CutPrefix(line, "tag "); ok {
			parts := strings.SplitN(after, " ", 2)
			if len(parts) == 2 {
				info["tag_"+parts[0]] = parts[1]
			}
		}
		if parts := strings.SplitN(line, " ", 2); len(parts) == 2 {
			info[parts[0]] = parts[1]
		}
	}

	status := info["status"]
	if status == "stopped" {
		return wal("♪ stopped")
	}

	icon := "▶"
	if status == "paused" {
		icon = "⏸"
	}

	artist := info["tag_artist"]
	title := info["tag_title"]
	dur, _ := strconv.Atoi(info["duration"])
	pos, _ := strconv.Atoi(info["position"])

	var elapsed string
	if dur > 0 {
		elapsed = fmt.Sprintf(" [%d:%02d/%d:%02d]", pos/60, pos%60, dur/60, dur%60)
	}

	var s string
	switch {
	case artist != "" && title != "":
		s = fmt.Sprintf("%s %s - %s%s", icon, artist, title, elapsed)
	case title != "":
		s = fmt.Sprintf("%s %s%s", icon, title, elapsed)
	default:
		s = fmt.Sprintf("%s %s%s", icon, status, elapsed)
	}
	return wal(s)
}
