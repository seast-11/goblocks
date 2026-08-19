package main

import (
	"time"
)

func dateBlock() string {
	return wal(time.Now().Format("3:04 PM"))
}
