package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type netStat struct{ rx, tx uint64 }

// Change to your interface name: ip link / ls /sys/class/net
var netIface = "enp5s0"

func readNetStat() netStat {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return netStat{}
	}
	defer f.Close()

	prefix := netIface + ":"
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

var prevNet netStat

func netBlock() string {
	cur := readNetStat()
	drx := cur.rx - prevNet.rx
	dtx := cur.tx - prevNet.tx
	prevNet = cur
	return wal(fmt.Sprintf("↑%s ↓%s", humanBytes(dtx), humanBytes(drx)))
}
