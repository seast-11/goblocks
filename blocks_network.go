package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type netStat struct{ rx, tx uint64 }

func activeNetIface() string {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return ""
	}
	for _, e := range entries {
		name := e.Name()
		if name == "lo" {
			continue
		}
		data, err := os.ReadFile("/sys/class/net/" + name + "/operstate")
		if err == nil && strings.TrimSpace(string(data)) == "up" {
			return name
		}
	}
	return ""
}

func readNetStat() netStat {
	iface := activeNetIface()
	if iface == "" {
		return netStat{}
	}
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return netStat{}
	}
	defer f.Close()

	prefix := iface + ":"
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(line, prefix))
		if len(fields) < 9 {
			break
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		return netStat{rx, tx}
	}
	return netStat{}
}

// newNetBlock returns a network block that owns its previous-sample state.
// The closure captures prev, so the block is goroutine-local: no globals.
func newNetBlock() func() string {
	prev := readNetStat()
	return func() string {
		cur := readNetStat()
		var drx, dtx uint64
		if cur.rx >= prev.rx && cur.tx >= prev.tx {
			// Normal case: counters are monotonic. Otherwise the counters
			// reset or the active interface changed — report 0 instead of
			// wrapping to an absurd number.
			drx = cur.rx - prev.rx
			dtx = cur.tx - prev.tx
		}
		prev = cur
		return wal(fmt.Sprintf("↑%s ↓%s", humanBytes(dtx), humanBytes(drx)))
	}
}
