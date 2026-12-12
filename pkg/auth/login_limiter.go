package auth

import (
	"sync"
	"time"
)

// LoginLimiter throttles repeated failed logins to blunt brute-force attacks.
// It counts failures per key (typically the client IP) inside a rolling window;
// once the limit is reached the key is locked out for a cool-down period. It is
// safe for concurrent use and keeps its state in memory — enough for a single
// instance, and a clean seam to swap for a shared store (e.g. Redis) later.
type LoginLimiter struct {
	mu          sync.Mutex
	attempts    map[string]*attempt
	maxFailures int
	window      time.Duration
	lockout     time.Duration
	now         func() time.Time // injectable clock, for deterministic tests
}

type attempt struct {
	failures     int
	windowStart  time.Time
	blockedUntil time.Time
}

// NewLoginLimiter locks a key out for `lockout` once it accumulates `maxFailures`
// failed attempts within `window`.
func NewLoginLimiter(maxFailures int, window, lockout time.Duration) *LoginLimiter {
	return &LoginLimiter{
		attempts:    make(map[string]*attempt),
		maxFailures: maxFailures,
		window:      window,
		lockout:     lockout,
		now:         time.Now,
	}
}

// Allowed reports whether an attempt from key may proceed. When the key is
// locked out it returns false and how long the caller must wait.
func (l *LoginLimiter) Allowed(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	a := l.attempts[key]
	if a == nil {
		return true, 0
	}
	if now := l.now(); now.Before(a.blockedUntil) {
		return false, a.blockedUntil.Sub(now)
	}
	return true, 0
}

// Fail records a failed attempt. Failures older than the window are forgiven by
// starting a fresh window; reaching the limit arms the lockout.
func (l *LoginLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	a := l.attempts[key]
	if a == nil || now.Sub(a.windowStart) > l.window {
		a = &attempt{windowStart: now}
		l.attempts[key] = a
	}
	a.failures++
	if a.failures >= l.maxFailures {
		a.blockedUntil = now.Add(l.lockout)
	}
}

// Reset clears a key's record, called after a successful login.
func (l *LoginLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
