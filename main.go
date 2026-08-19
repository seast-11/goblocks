package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	debugMode := flag.Bool("D", false, "pass switch to write to console instead of xsetroot")
	flag.Parse()

	setupLogging(*debugMode)
	loadConfig()
	// One-time wal color pull: walBG/walFG are set before any block
	// goroutine starts and never written again, so they are read-only
	// for the life of the program.
	loadWalColors()

	allBlocks := []*Block{
		{"cmus", 5 * time.Second, cmusBlock},
		{"network", 5 * time.Second, newNetBlock()},
		{"ai", 5 * time.Second, aiBlock},
		{"temperature", 5 * time.Second, tempBlock},
		{"cpu", 5 * time.Second, newCPUBlock()},
		{"memory", 5 * time.Second, memBlock},
		{"swap", 5 * time.Second, swapBlock},
		{"disk_root", 60 * time.Second, func() string { return diskBlock("/", "󰌽") }},
		{"disk_home", 60 * time.Second, func() string { return diskBlock("/home", "󰋜") }},
		{"pac_cache", 60 * time.Second, pacCacheBlock},
		{"pac_updates", 60 * time.Minute, pacUpdatesBlock},
		{"volume", 2 * time.Second, volBlock},
		{"date", 5 * time.Second, dateBlock},
		{"internet", 5 * time.Second, newInetBlock()},
	}

	// Stable output order: the slice, not the map, drives rendering.
	order := make([]string, 0, len(allBlocks))
	enabled := make([]*Block, 0, len(allBlocks))
	for _, b := range allBlocks {
		if blockEnabled(b.name) {
			order = append(order, b.name)
			enabled = append(enabled, b)
		}
	}
	log.Printf("started: %d/%d blocks enabled", len(enabled), len(allBlocks))

	// Buffered so blocks never block on the mux (it may be mid-setRoot).
	updates := make(chan blockUpdate, len(enabled))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, b := range enabled {
		go b.run(ctx, updates)
	}

	parts := make(map[string]string)
	lastOut := ""

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Mux: the only goroutine that renders or touches the root window.
	for {
		select {
		case u := <-updates:
			parts[u.name] = u.text
			out := render(order, parts)
			if out != lastOut {
				lastOut = out
				setRoot(*debugMode, out)
			}

		case sig := <-sigCh:
			log.Printf("goblocks: received %v, restoring root name", sig)
			cancel()
			setRoot(*debugMode, "") // restore the root window name
			return
		}
	}
}

// render joins block texts in stable order. Blocks that haven't reported
// yet render as "" until their first update lands.
func render(order []string, parts map[string]string) string {
	out := make([]string, 0, len(order))
	for _, name := range order {
		out = append(out, parts[name])
	}
	return strings.Join(out, BlockSeparator)
}
