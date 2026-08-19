package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// setupLogging routes the standard logger to a portable, XDG-compliant
// log file: $XDG_STATE_HOME/goblocks/goblocks.log (default:
// ~/.local/state/goblocks/goblocks.log). In -D debug mode output also
// goes to stderr. If the state dir can't be created or written (e.g. a
// read-only HOME), logging degrades to stderr so the bar still runs
// on any machine.
// userStateDir returns the XDG state directory: $XDG_STATE_HOME, or
// ~/.local/state when unset (the XDG default).
func userStateDir() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state"), nil
}

func setupLogging(debug bool) {
	log.SetFlags(log.LstdFlags)

	if dir, err := userStateDir(); err == nil {
		logDir := filepath.Join(dir, "goblocks")
		if err := os.MkdirAll(logDir, 0o755); err == nil {
			path := filepath.Join(logDir, "goblocks.log")
			if f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
				if debug {
					log.SetOutput(io.MultiWriter(f, os.Stderr))
				} else {
					log.SetOutput(f)
				}
				log.Printf("logging to %s", path)
				return
			}
		}
	}
	log.SetOutput(os.Stderr)
	log.Printf("logging to stderr (state dir unavailable)")
}
