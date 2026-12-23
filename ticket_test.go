package main

import "testing"

func TestCollisions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stock int64
		cas   bool
		wantB attempt
	}{
		{"unconditional store oversells", 1, false, attempt{1, 0, true}},
		{"CAS protects the last ticket", 1, true, attempt{1, 0, false}},
		{"CAS can fail with stock left", 2, true, attempt{2, 1, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := collide(tc.stock, tc.cas)
			wantA := attempt{tc.stock, tc.stock - 1, true}
			if a != wantA || b != tc.wantB {
				t.Fatalf("got A=%+v B=%+v, want A=%+v B=%+v", a, b, wantA, tc.wantB)
			}
		})
	}
}
