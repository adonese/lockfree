package counter

import "sync/atomic"

// Counter counts requests for one endpoint. Its zero value is ready to use.
type Counter struct {
	// TODO Choose how to store the count.
	count atomic.Int64
}

// Inc records one request.
func (c *Counter) Inc() {

	for {
		old := c.count.Load()
		if !c.count.CompareAndSwap(old, old+1) {
			continue
		} else {
			break
		}
	}
}

// Value returns a snapshot of the count.
func (c *Counter) Value() int64 {
	return c.count.Load()
}
