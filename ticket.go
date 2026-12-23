package main

import "sync/atomic"

// Each worker makes one attempt. Only positive starting counts are used here.
// Recording the count right after the write is safe for this trace because
// collide pauses the other worker. Real programs can't assume that.
type attempt struct {
	read, left int64
	won        bool
}

func commit(left *atomic.Int64, old int64, useCAS bool) attempt {
	if old == 0 {
		return attempt{old, left.Load(), false}
	}
	won := true
	if useCAS {
		won = left.CompareAndSwap(old, old-1)
	} else {
		left.Store(old - 1) // Deliberately broken. Another caller may have won.
	}
	return attempt{old, left.Load(), won}
}

// collide forces the order A reads, B reads, A commits, B commits.
// The channels control the experiment. They are never part of the algorithm.
func collide(stock int64, useCAS bool) (a, b attempt) {
	var left atomic.Int64
	left.Store(stock)
	bReady := make(chan struct{})
	aDone := make(chan struct{})
	result := make(chan attempt)

	oldA := left.Load()
	go func() {
		oldB := left.Load()
		close(bReady)
		<-aDone
		result <- commit(&left, oldB, useCAS)
	}()
	<-bReady
	a = commit(&left, oldA, useCAS)
	close(aDone)
	return a, <-result
}
