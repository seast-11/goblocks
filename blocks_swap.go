package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func swapBlock() string {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return wal("󰾆 ?")
	}
	defer f.Close()

	var total, free uint64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "SwapTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.ParseUint(fields[1], 10, 64)
				total = v
			}
		}
		if strings.HasPrefix(line, "SwapFree:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.ParseUint(fields[1], 10, 64)
				free = v
			}
		}
	}

	if total == 0 {
		return wal("󰾆 off")
	}

	used := total - free
	usedMB := float64(used) / (1 << 10) // kB to MB

	var usedStr string
	if usedMB >= 1024 {
		usedStr = fmt.Sprintf("%.1fG", usedMB/1024)
	} else {
		usedStr = fmt.Sprintf("%.0fM", usedMB)
	}

	fg := thresholdColor(int(usedMB), 500, 1000)
	if fg == ColorGreen {
		return wal("󰾆 " + usedStr)
	}
	return walFg(fg, "󰾆 "+usedStr)
}
