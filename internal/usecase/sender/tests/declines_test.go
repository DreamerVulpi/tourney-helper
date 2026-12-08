package sender_test

import (
	"context"
	"testing"
	"time"

	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func TestDeclineServiceDebugFlow(t *testing.T) {
	service := usecaseSender.NewDeclineService(nil)
	ctx := context.Background()

	if err := service.StartSession(ctx, "Startgg", "tournament/test/event/test", true); err != nil {
		t.Fatalf("start debug session: %v", err)
	}

	token := service.IssueToken(usecaseSender.DeclineTokenMeta{
		ParticipantNickname: "DebugPlayer",
		SetID:               10,
		Side:                1,
		DeliveryMethod:      "Discord",
		DeliveryRef:         "discord:0",
		Debug:               true,
	})

	first, isDebug, err := service.RecordToken(ctx, token)
	if err != nil {
		t.Fatalf("record first decline: %v", err)
	}
	if !isDebug {
		t.Fatal("expected debug decline")
	}
	if service.IsDeclined(1) {
		t.Fatal("debug decline must not block real participants")
	}

	time.Sleep(10 * time.Millisecond)

	second, isDebug, err := service.RecordToken(ctx, token)
	if err != nil {
		t.Fatalf("record second decline: %v", err)
	}
	if !isDebug {
		t.Fatal("expected debug decline on repeat")
	}
	if second.SetId != first.SetId || second.Side != first.Side {
		t.Fatalf("unexpected changed debug decline: %#v", second)
	}
	if !second.ReceivedAt.After(first.ReceivedAt) {
		t.Fatal("expected received_at update")
	}

	list, count := service.Snapshot()
	if count != 1 || len(list) != 1 || !list[0].IsDebug {
		t.Fatalf("unexpected snapshot: count=%d list=%#v", count, list)
	}

	secondToken := service.IssueToken(usecaseSender.DeclineTokenMeta{
		ParticipantNickname: "DebugPlayer2",
		SetID:               11,
		Side:                2,
		DeliveryMethod:      "Discord",
		DeliveryRef:         "discord:0",
		Debug:               true,
	})
	if _, isDebug, err := service.RecordToken(ctx, secondToken); err != nil {
		t.Fatalf("record second debug token: %v", err)
	} else if !isDebug {
		t.Fatal("expected second debug decline")
	}

	list, count = service.Snapshot()
	if count != 2 || len(list) != 2 {
		t.Fatalf("expected two debug declines, got count=%d list=%#v", count, list)
	}

	if err := service.Materialize(ctx); err != nil {
		t.Fatalf("debug materialize must be a no-op: %v", err)
	}

	service.StopSession()
	list, count = service.Snapshot()
	if count != 0 || len(list) != 0 {
		t.Fatalf("expected cleared debug declines, got %#v", list)
	}
}
