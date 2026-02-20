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
	free := s.Bfree * uint64(s.Bsize) / (1 << 30)
	total := s.Blocks * uint64(s.Bsize) / (1 << 30)
	used := total - free
	return wal(fmt.Sprintf("%s %d/%dGB", icon, used, total))
}
