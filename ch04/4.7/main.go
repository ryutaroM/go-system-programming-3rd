package main

import (
	"iter"
	"time"
)

func ticker(interval time.Duration) iter.Seq[time.Time] {
	return func(yield func(time.Time) bool) {
		for {
			time.Sleep(interval)
			if !yield(time.Now()) {
				break
			}
		}
	}
}
