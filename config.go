package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type Config struct {
	Blocks map[string]bool `json:"blocks"`
}

var config Config

// configPath returns the single config source: the XDG user config dir.
// The current directory is deliberately not consulted — the bar must
// behave identically no matter where it is launched from.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "goblocks", "config.json"), nil
}

func loadConfig() {
	path, err := configPath()
	if err != nil {
		log.Printf("config: cannot determine config path: %v (all blocks enabled)", err)
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("config: none found at %s, all blocks enabled", path)
		return
	}

	if err := json.Unmarshal(data, &config); err != nil {
		log.Printf("config: %s: invalid JSON: %v (all blocks enabled)", path, err)
		return
	}
	log.Printf("config: loaded %s (%d blocks configured)", path, len(config.Blocks))
}

func blockEnabled(name string) bool {
	if config.Blocks == nil {
		return true
	}
	e, ok := config.Blocks[name]
	return !ok || e
}
