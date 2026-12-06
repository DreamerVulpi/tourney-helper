package sender

import (
	"context"
	"testing"
	"time"

	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func TestSendDebugNotifications_NilDeliveryMethod(t *testing.T) {
	ns := &NotificationSystem{}

	// Must not panic when the delivery method was cleared during shutdown.
	ns.sendDebugNotifications(
		context.Background(),
		entitySender.SetData{},
		entitySender.Participant{},
		entitySender.Participant{},
	)
}

func TestProcessSets_NilDeliveryMethod(t *testing.T) {
	ns := &NotificationSystem{}

	if err := ns.ProcessSets(context.Background(), "slug", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEstimateRemaining_DebugTelegramPerChat(t *testing.T) {
	ns := &NotificationSystem{
		DebugMode:       true,
		PerChatInterval: 3 * time.Second,
	}

	if got := ns.estimateRemaining(10); got != 30*time.Second {
		t.Fatalf("expected 30s, got %v", got)
	}
}

func TestEffectiveParallelism(t *testing.T) {
	tests := []struct {
		name     string
		workers  int
		debug    bool
		expected int
	}{
		{name: "default", workers: 0, expected: 1},
		{name: "parallel", workers: 8, expected: 8},
		{name: "debug forces one", workers: 8, debug: true, expected: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ns := &NotificationSystem{Parallelism: tt.workers, DebugMode: tt.debug}
			if got := ns.effectiveParallelism(); got != tt.expected {
				t.Fatalf("expected %d, got %d", tt.expected, got)
			}
		})
	}
}
