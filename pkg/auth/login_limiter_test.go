package auth

import (
	"testing"
	"time"
)

// The limiter has to hold three rules together: let attempts through until the
// limit, lock out once it's hit, release after the cool-down, and forgive old
// failures that fall outside the window. A controllable clock lets us assert each
// boundary without sleeping.
func TestLoginLimiter(t *testing.T) {
	base := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	clock := base
	lim := NewLoginLimiter(3, 10*time.Minute, 15*time.Minute)
	lim.now = func() time.Time { return clock }

	const key = "203.0.113.7"

	// First two failures are still allowed — the user may just be mistyping.
	for i := 0; i < 2; i++ {
		if ok, _ := lim.Allowed(key); !ok {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
		lim.Fail(key)
	}
	if ok, _ := lim.Allowed(key); !ok {
		t.Fatal("third attempt should still be allowed (limit not yet reached)")
	}

	// The third failure reaches the limit and arms the lockout.
	lim.Fail(key)
	ok, retry := lim.Allowed(key)
	if ok {
		t.Fatal("key should be locked out after 3 failures")
	}
	if retry <= 0 || retry > 15*time.Minute {
		t.Fatalf("retry-after %v should be within the 15m lockout", retry)
	}

	// Still locked just before the cool-down ends...
	clock = base.Add(15*time.Minute - time.Second)
	if ok, _ := lim.Allowed(key); ok {
		t.Fatal("key should remain locked until the cool-down elapses")
	}
	// ...and free once it has passed.
	clock = base.Add(15*time.Minute + time.Second)
	if ok, _ := lim.Allowed(key); !ok {
		t.Fatal("key should be allowed again after the lockout expires")
	}

	// A successful login clears the record entirely.
	lim.Fail(key)
	lim.Reset(key)
	if ok, _ := lim.Allowed(key); !ok {
		t.Fatal("Reset should clear all failures")
	}
}

// Failures that age out of the rolling window must not accumulate toward a lockout.
func TestLoginLimiterWindowForgives(t *testing.T) {
	base := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	clock := base
	lim := NewLoginLimiter(3, 10*time.Minute, 15*time.Minute)
	lim.now = func() time.Time { return clock }

	const key = "198.51.100.4"
	lim.Fail(key) // 1
	lim.Fail(key) // 2

	// Two failures, then a long gap: the window resets, so the next two failures
	// start a fresh count and do not trip the lockout.
	clock = base.Add(11 * time.Minute)
	lim.Fail(key) // fresh window, count = 1
	lim.Fail(key) // count = 2
	if ok, _ := lim.Allowed(key); !ok {
		t.Fatal("stale failures should be forgiven; key must not be locked")
	}
}
