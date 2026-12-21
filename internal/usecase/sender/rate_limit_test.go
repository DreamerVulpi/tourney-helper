package sender

import (
	"fmt"
	"testing"
	"time"
)

type fakeRateLimitError struct {
	limit bool
	after time.Duration
}

func (e fakeRateLimitError) Error() string                     { return "rate limited" }
func (e fakeRateLimitError) IsRateLimit() bool                 { return e.limit }
func (e fakeRateLimitError) RetryAfterDuration() time.Duration { return e.after }

func TestRateLimitDelay(t *testing.T) {
	delay, ok := rateLimitDelay(fmt.Errorf("wrapped: %w", fakeRateLimitError{limit: true, after: 5 * time.Second}))
	if !ok || delay != 5*time.Second {
		t.Fatalf("unexpected delay: %v, %v", delay, ok)
	}

	delay, ok = rateLimitDelay(fakeRateLimitError{limit: true})
	if !ok || delay != defaultRateLimitDelay {
		t.Fatalf("unexpected default delay: %v, %v", delay, ok)
	}

	if _, ok := rateLimitDelay(fakeRateLimitError{limit: false, after: time.Second}); ok {
		t.Fatal("expected non-rate-limit error to be ignored")
	}
}
