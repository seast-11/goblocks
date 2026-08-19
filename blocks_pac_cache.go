package main

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
)

func pacCacheBlock() string {
	var size uint64
	fs.WalkDir(os.DirFS("/var/cache/pacman/pkg"), ".", func(_ string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			info, _ := d.Info()
			size += uint64(info.Size())
		}
		return nil
	})
	return wal(fmt.Sprintf("󰮯 %s", strings.TrimSpace(humanBytes(size))))
}
