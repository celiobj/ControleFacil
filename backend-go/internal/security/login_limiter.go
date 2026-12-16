package security

import (
	"crypto/sha256"
	"sync"
	"time"
)

type loginWindow struct {
	count int
	until time.Time
}

type LoginLimiter struct {
	mu          sync.Mutex
	windows     map[[32]byte]loginWindow
	now         func() time.Time
	nextCleanup time.Time
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{windows: make(map[[32]byte]loginWindow), now: time.Now}
}

// Allow limits attempts regardless of whether the account exists or the login succeeds.
func (l *LoginLimiter) Allow(ip, account string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if !now.Before(l.nextCleanup) {
		for key, window := range l.windows {
			if !now.Before(window.until) {
				delete(l.windows, key)
			}
		}
		l.nextCleanup = now.Add(time.Minute)
	}
	ipKey := sha256.Sum256([]byte("ip:" + ip))
	accountKey := sha256.Sum256([]byte("account:" + account))
	keys := [][32]byte{ipKey, accountKey}
	limits := []int{50, 10}
	var retry time.Duration
	for i, key := range keys {
		window := l.windows[key]
		if now.Before(window.until) && window.count >= limits[i] && window.until.Sub(now) > retry {
			retry = window.until.Sub(now)
		}
	}
	if retry > 0 {
		return retry
	}
	if len(l.windows) >= 20000 {
		return time.Minute
	}
	for _, key := range keys {
		window := l.windows[key]
		if !now.Before(window.until) {
			window.count = 0
			window.until = now.Add(10 * time.Minute)
		}
		window.count++
		l.windows[key] = window
	}
	return 0
}
