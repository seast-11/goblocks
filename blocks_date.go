package main

import (
	"time"
)

func dateBlock() string {
	return wal(time.Now().Format("Mon 02 Jan 15:04:05"))
}
