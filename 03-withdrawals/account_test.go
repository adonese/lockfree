package withdrawals

import "testing"

func TestReceipts(t *testing.T) {
	a := New(500)
	if got := a.Balance(); got != 500 {
		t.Fatalf("opening balance = %d, want 500", got)
	}
	for _, tc := range []struct {
		amount, want int64
		ok           bool
	}{
		{200, 300, true},
		{301, 300, false},
		{0, 300, false},
		{-1, 300, false},
		{300, 0, true},
		{1, 0, false},
	} {
		got, ok := a.Withdraw(tc.amount)
		if got != tc.want || ok != tc.ok || a.Balance() != tc.want {
			t.Fatalf("Withdraw(%d) = (%d, %t), balance %d. Want (%d, %t) and balance %d",
				tc.amount, got, ok, a.Balance(), tc.want, tc.ok, tc.want)
		}
	}
}

func TestConcurrentReceipts(t *testing.T) {
	const opening, callers = 50, 100
	a := New(opening)
	type receipt struct {
		balance int64
		ok      bool
	}
	start := make(chan struct{})
	results := make(chan receipt, callers)
	for range callers {
		go func() {
			<-start
			left, ok := a.Withdraw(1)
			results <- receipt{left, ok}
		}()
	}
	close(start)
	seen := make(map[int64]bool)
	for range callers {
		r := <-results
		if !r.ok {
			if r.balance != 0 {
				t.Errorf("rejected a cent with %d left", r.balance)
			}
			continue
		}
		if r.balance < 0 || r.balance >= opening || seen[r.balance] {
			t.Fatalf("impossible or duplicate receipt for %d cents remaining", r.balance)
		}
		seen[r.balance] = true
	}
	if len(seen) != opening || a.Balance() != 0 {
		t.Fatalf("got %d distinct successes and %d cents left, want 50 and 0", len(seen), a.Balance())
	}
}
