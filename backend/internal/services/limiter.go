package services

import (
	"sync"
	"time"
)

// Limiter allows one call per key per window. State is in memory and resets on restart.
type Limiter struct {
	mu     sync.Mutex
	last   map[string]time.Time
	window time.Duration
	now    func() time.Time
}

func NewLimiter(window time.Duration) *Limiter {
	return &Limiter{last: map[string]time.Time{}, window: window, now: time.Now}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if t, ok := l.last[key]; ok && now.Sub(t) < l.window {
		return false
	}
	l.last[key] = now
	// Drop old keys so the map stays small.
	if len(l.last) > 2048 {
		for k, t := range l.last {
			if now.Sub(t) > l.window {
				delete(l.last, k)
			}
		}
	}
	return true
}
