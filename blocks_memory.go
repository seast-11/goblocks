package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func memBlock() string {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return wal("󰍛 ?")
	}
	defer f.Close()

	m := make(map[string]uint64)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		m[strings.TrimSuffix(fields[0], ":")] = v
	}

	total, avail := m["MemTotal"], m["MemAvailable"]
	if total == 0 {
		return wal("󰍛 ?")
	}
	used := total - avail
	usedGB := float64(used) / (1 << 20)
	return wal(fmt.Sprintf("󰍛 %.1fGB", usedGB))
}
