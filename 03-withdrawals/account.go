package withdrawals

import "sync/atomic"

type Account struct {
	// TODO
	balance atomic.Int64
}

// New opens an account with a nonnegative balance in cents.
func New(cents int64) *Account {
	if cents < 0 {
		return nil
	}
	a := &Account{}
	a.balance.Store(cents)
	return a
}

func (a *Account) Balance() int64 {
	return a.balance.Load()
}

// Withdraw returns the balance at the decision and whether the debit succeeded.
func (a *Account) Withdraw(cents int64) (balance int64, ok bool) {
	// withdrawal amount should not be bigger than the actual amount
	if cents <= 0 {
		return a.balance.Load(), false
	}

	for {
		old := a.balance.Load()
		if old < cents {
			return old, false
		}
		if a.balance.CompareAndSwap(old, old-cents) {
			return old - cents, true
		}
	}
}
