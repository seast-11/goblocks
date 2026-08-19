package main

import (
	"context"
	"log"
	"runtime/debug"
	"time"
)

// blockUpdate is a single block's latest text, published to the mux.
type blockUpdate struct {
	name string
	text string
}

// Block is one status bar segment. Each Block runs in its own goroutine
// and owns all of its state (captured in fetch closures); the mux only
// ever reads published updates, so there are no shared mutable globals.
type Block struct {
	name     string
	interval time.Duration
	fetch    func() string
}

// run owns the block goroutine: it fetches immediately (so the bar
// appears as soon as the first block lands), then once per interval.
// A slow fetch delays only this block — the rest of the bar keeps
// showing its last known values.
func (b *Block) run(ctx context.Context, updates chan<- blockUpdate) {
	updates <- blockUpdate{b.name, b.fetchSafe()}

	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			updates <- blockUpdate{b.name, b.fetchSafe()}
		}
	}
}

// fetchSafe keeps the bar alive if a block panics: the block degrades to
// a placeholder and keeps ticking instead of crashing the process. The
// panic (with stack) is logged so it's visible in the log file.
func (b *Block) fetchSafe() (text string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("block %q panicked: %v\n%s", b.name, r, debug.Stack())
			text = b.name + " ?"
		}
	}()
	return b.fetch()
}
