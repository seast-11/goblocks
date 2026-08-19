package main

import (
	"fmt"
	"syscall"
)

func diskBlock(path, icon string) string {
	var s syscall.Statfs_t
	if err := syscall.Statfs(path, &s); err != nil {
		return wal(icon + " ?")
	}
	free := s.Bfree
	total := s.Blocks
	used := total - free
	pct := 100 * used / total
	fg := thresholdColor(int(pct), 40, 70)
	if fg == ColorGreen {
		return wal(fmt.Sprintf("%s %d%%", icon, pct))
	}
	return walFg(fg, fmt.Sprintf("%s %d%%", icon, pct))
}
