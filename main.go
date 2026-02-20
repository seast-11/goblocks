package main

import (
	"flag"
	"strings"
	"time"
)

func main() {
	debugMode := flag.Bool("D", false, "pass switch to write to console instead of xsetroot")
	flag.Parse()

	const tick = time.Second

	// prime cpu and net and load pywals
	prevCPU = readCPUStat()
	prevNet = readNetStat()
	refreshWalColors()

	blocks := []*Block{
		{interval: 5 * time.Second, fetch: cmusBlock},
		{interval: 5 * time.Second, fetch: netBlock},
		{interval: 5 * time.Second, fetch: tempBlock},
		{interval: 5 * time.Second, fetch: cpuBlock},
		{interval: 5 * time.Second, fetch: memBlock},
		{interval: 60 * time.Second, fetch: func() string { return diskBlock("/", "󰌽") }},
		{interval: 60 * time.Second, fetch: func() string { return diskBlock("/home", "󰋜") }},
		{interval: 60 * time.Second, fetch: pacCacheBlock},
		{interval: 60 * time.Minute, fetch: pacUpdatesBlock},
		{interval: 2 * time.Second, fetch: volBlock},
		{interval: 5 * time.Second, fetch: dateBlock},
		{interval: 5 * time.Second, fetch: inetBlock},
	}

	parts := make([]string, len(blocks))

	for i, b := range blocks {
		b.last = b.fetch()
		parts[i] = b.last
	}
	setRoot(*debugMode, strings.Join(parts, "|"))

	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	walElapsed := time.Duration(0)
	walInterval := 60 * time.Second

	for range ticker.C {
		// periodically refresh pywals
		walElapsed += tick
		if walElapsed >= walInterval {
			refreshWalColors()
			walElapsed = 0
		}

		// loop forever on blocks and fetch when interval for block is breached
		for i, b := range blocks {
			b.elapsed += tick
			if b.elapsed >= b.interval {
				b.last = b.fetch()
				b.elapsed = 0
				parts[i] = b.last
			}
		}

		// update with latest and greatest
		setRoot(*debugMode, strings.Join(parts, "|"))
	}
}
