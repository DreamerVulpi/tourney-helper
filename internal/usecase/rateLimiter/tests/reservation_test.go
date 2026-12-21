package rateLimiter_test

import (
	"testing"

	entityMetrics "github.com/dreamervulpi/tourney-helper/internal/entity/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
)

func TestDelay_AccountsForReservations(t *testing.T) {
	limiter := newLimiter(
		platformRules.Limits{RequestPerSecond: 2, RequestPerMinute: 100},
		entityMetrics.Snapshot{},
	)

	operation := entityRateLimiter.Operation{
		Type: entityRateLimiter.OperationRequest,
		Cost: 1,
	}

	if err := limiter.Allow(operation); err != nil {
		t.Fatalf("first allow: %v", err)
	}
	if err := limiter.Allow(operation); err != nil {
		t.Fatalf("second allow: %v", err)
	}
	if err := limiter.Allow(operation); err == nil {
		t.Fatal("expected the third allow to be rejected")
	}

	// The previous bug returned 0 here (Delay ignored reservations), which made
	// Wait() bypass the limit.
	if delay := limiter.Delay(operation); delay <= 0 {
		t.Fatalf("expected a positive delay when reservations exhaust the limit, got %v", delay)
	}
}

func TestDelay_AccountsForReservationsPerMinute(t *testing.T) {
	limiter := newLimiter(
		platformRules.Limits{RequestPerMinute: 2},
		entityMetrics.Snapshot{},
	)

	operation := entityRateLimiter.Operation{
		Type: entityRateLimiter.OperationRequest,
		Cost: 1,
	}

	for i := 0; i < 2; i++ {
		if err := limiter.Allow(operation); err != nil {
			t.Fatalf("allow #%d: %v", i+1, err)
		}
	}
	if err := limiter.Allow(operation); err == nil {
		t.Fatal("expected the third allow to be rejected")
	}

	if delay := limiter.Delay(operation); delay <= 0 {
		t.Fatalf("expected a positive delay for the minute limit, got %v", delay)
	}
}
