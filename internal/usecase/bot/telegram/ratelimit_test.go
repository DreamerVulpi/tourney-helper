package telegram

import (
	"context"
	"testing"
	"time"
)

func TestNewGate_DefaultInterval(t *testing.T) {
	gate := NewGate()
	if gate.ChatInterval != 3*time.Second {
		t.Fatalf("expected default interval 3s, got %v", gate.ChatInterval)
	}
}

func TestGate_SpacesSameChat(t *testing.T) {
	gate := NewGate()
	gate.ChatInterval = 50 * time.Millisecond
	ctx := context.Background()

	if err := gate.WaitChat(ctx, "chat-1"); err != nil {
		t.Fatalf("first wait: %v", err)
	}

	start := time.Now()
	if err := gate.WaitChat(ctx, "chat-1"); err != nil {
		t.Fatalf("second wait: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Fatalf("expected same-chat sends to be spaced, got %v", elapsed)
	}
}

func TestGate_DifferentChatsAreParallel(t *testing.T) {
	gate := NewGate()
	gate.ChatInterval = 50 * time.Millisecond
	ctx := context.Background()

	start := time.Now()
	if err := gate.WaitChat(ctx, "chat-a"); err != nil {
		t.Fatalf("chat a: %v", err)
	}
	if err := gate.WaitChat(ctx, "chat-b"); err != nil {
		t.Fatalf("chat b: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 20*time.Millisecond {
		t.Fatalf("expected different chats not to block each other, got %v", elapsed)
	}
}

func TestBackoff_WaitsUntilCooldown(t *testing.T) {
	backoff := NewBackoff()
	backoff.Set(50 * time.Millisecond)

	start := time.Now()
	if err := backoff.Wait(context.Background()); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Fatalf("expected to wait for the cooldown, got %v", elapsed)
	}
}

func TestBackoff_ContextCancellation(t *testing.T) {
	backoff := NewBackoff()
	backoff.Set(time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := backoff.Wait(ctx); err == nil {
		t.Fatal("expected context cancellation error")
	}
}
