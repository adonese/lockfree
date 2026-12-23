package counter

import (
	"sync"
	"testing"
)

func TestSequential(t *testing.T) {
	var hits, other Counter
	if got := hits.Value(); got != 0 {
		t.Fatalf("new counter = %d, want 0", got)
	}
	for want := int64(1); want <= 3; want++ {
		hits.Inc()
		if got := hits.Value(); got != want {
			t.Fatalf("after %d call(s) to Inc, Value() = %d, want %d", want, got, want)
		}
	}
	if got := other.Value(); got != 0 {
		t.Fatalf("a different endpoint now has %d hits, want 0", got)
	}
}

func TestConcurrent(t *testing.T) {
	const workers, requests = 8, 10_000
	const want = workers * requests
	var hits Counter
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range requests {
				hits.Inc()
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := hits.Value(); got != want {
		t.Fatalf("%d workers × %d requests = %d, but Value() returned %d", workers, requests, want, got)
	}
}

func TestLiveReads(t *testing.T) {
	var hits Counter
	start := make(chan struct{})
	done := make(chan struct{})
	go func() {
		<-start
		for range 1_000 {
			hits.Inc()
		}
		close(done)
	}()
	close(start)
	var previous int64
	for range 1_000 {
		current := hits.Value()
		if current < previous || current > 1_000 {
			t.Errorf("dashboard went from %d to %d with 1,000 requests total", previous, current)
			break
		}
		previous = current
	}
	<-done
	if got := hits.Value(); got != 1_000 {
		t.Fatalf("final dashboard count = %d, want 1000", got)
	}
}
