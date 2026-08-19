package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type cpuStat struct{ total, idle uint64 }

func readCPUStat() cpuStat {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuStat{}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		var v [8]uint64
		for i := 0; i < 8 && i < len(fields); i++ {
			v[i], _ = strconv.ParseUint(fields[i], 10, 64)
		}
		idle := v[3] + v[4]
		total := v[0] + v[1] + v[2] + v[3] + v[4] + v[5] + v[6] + v[7]
		return cpuStat{total, idle}
	}
	return cpuStat{}
}

// newCPUBlock returns a cpu block that owns its previous-sample state.
// The closure captures prev, so the block is goroutine-local: no globals.
func newCPUBlock() func() string {
	prev := readCPUStat()
	return func() string {
		cur := readCPUStat()
		if cur.total < prev.total { // /proc/stat counter reset (suspend/boot)
			prev = cur
			return wal("󰻠   0%")
		}
		dtotal := cur.total - prev.total
		didle := cur.idle - prev.idle
		prev = cur
		if dtotal == 0 {
			return wal("󰻠   0%")
		}
		pct := float64(dtotal-didle) / float64(dtotal) * 100
		return wal(fmt.Sprintf("󰻠 %.1f%%", pct))
	}
}
