package security

import (
	"fmt"
	"testing"
	"time"
)

func TestLoginLimiterLimitsAccountAndIPTemporarily(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewLoginLimiter()
	limiter.now = func() time.Time { return now }
	for i := 0; i < 10; i++ {
		if retry := limiter.Allow(fmt.Sprintf("192.0.2.%d", i+1), "person@example.test"); retry != 0 {
			t.Fatalf("premature account limit: %v", retry)
		}
	}
	if retry := limiter.Allow("192.0.2.50", "person@example.test"); retry != 10*time.Minute {
		t.Fatalf("account was not limited: %v", retry)
	}
	now = now.Add(10 * time.Minute)
	if retry := limiter.Allow("192.0.2.50", "person@example.test"); retry != 0 {
		t.Fatalf("account remained blocked after expiry: %v", retry)
	}

	limiter = NewLoginLimiter()
	limiter.now = func() time.Time { return now }
	for i := 0; i < 50; i++ {
		if retry := limiter.Allow("192.0.2.1", fmt.Sprintf("user%d@example.test", i)); retry != 0 {
			t.Fatalf("premature IP limit: %v", retry)
		}
	}
	if retry := limiter.Allow("192.0.2.1", "another@example.test"); retry == 0 {
		t.Fatal("IP was not limited")
	}
}
