package main

import "time"

type Block struct {
	interval time.Duration
	fetch    func() string
	last     string
	elapsed  time.Duration
}
