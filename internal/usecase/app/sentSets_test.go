package application

import (
	"testing"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

func TestMergeSentSetDeclinesPrefersRealAndAddsSyntheticRows(t *testing.T) {
	now := time.Now()
	realActor := entityDB.DeclineActor{Platform: "Discord", PlatformID: "1", Nickname: "Real"}
	debugActor := entityDB.DeclineActor{Platform: "Discord", PlatformID: "2", Nickname: "Debug"}
	otherActor := entityDB.DeclineActor{Platform: "Discord", PlatformID: "3", Nickname: "Other"}
	debugOnly := entityDB.DeclineActor{Platform: "Telegram", PlatformID: "4", Nickname: "DebugOnly"}

	sets := []entityDB.SentSet{
		{
			SetId:              100,
			TournamentPlatform: "Startgg",
			DeliveryMethod:     "Discord",
			DeliveryRef:        "discord:0",
			TournamentSlug:     "slug",
			State:              entityDB.PointerSetState(entityDB.StatePending),
		},
	}
	declines := []entityDB.ParticipationDecline{
		{
			ParticipantNickname: "RealPlayer",
			TournamentPlatform:  "Startgg",
			TournamentSlug:      "slug",
			SetId:               100,
			Side:                1,
			DeliveryMethod:      "Discord",
			DeliveryRef:         "discord:0",
			DeclinerPlatform:    realActor.Platform,
			DeclinerPlatformID:  realActor.PlatformID,
			DeclinerNickname:    realActor.Nickname,
			ReceivedAt:          now,
		},
		{
			ParticipantNickname: "OtherPlayer",
			TournamentPlatform:  "Startgg",
			TournamentSlug:      "slug",
			SetId:               200,
			Side:                2,
			DeliveryMethod:      "Discord",
			DeliveryRef:         "discord:0",
			DeclinerPlatform:    otherActor.Platform,
			DeclinerPlatformID:  otherActor.PlatformID,
			DeclinerNickname:    otherActor.Nickname,
			ReceivedAt:          now.Add(time.Minute),
		},
	}
	debugDeclines := []entityDB.DebugParticipationDecline{
		{
			ParticipantNickname: "DebugPlayer",
			TournamentPlatform:  "Startgg",
			TournamentSlug:      "slug",
			SetId:               100,
			Side:                1,
			DeliveryMethod:      "Discord",
			DeliveryRef:         "discord:0",
			DeclinerPlatform:    debugActor.Platform,
			DeclinerPlatformID:  debugActor.PlatformID,
			DeclinerNickname:    debugActor.Nickname,
			ReceivedAt:          now.Add(2 * time.Minute),
		},
		{
			ParticipantNickname: "DebugPlayer2",
			TournamentPlatform:  "Startgg",
			TournamentSlug:      "slug",
			SetId:               100,
			Side:                2,
			DeliveryMethod:      "Discord",
			DeliveryRef:         "discord:0",
			DeclinerPlatform:    debugActor.Platform,
			DeclinerPlatformID:  debugActor.PlatformID,
			DeclinerNickname:    debugActor.Nickname,
			ReceivedAt:          now.Add(3 * time.Minute),
		},
		{
			ParticipantNickname: "DebugPlayer3",
			TournamentPlatform:  "Startgg",
			TournamentSlug:      "slug",
			SetId:               300,
			Side:                1,
			DeliveryMethod:      "Telegram",
			DeliveryRef:         "telegram:1",
			DeclinerPlatform:    debugOnly.Platform,
			DeclinerPlatformID:  debugOnly.PlatformID,
			DeclinerNickname:    debugOnly.Nickname,
			ReceivedAt:          now.Add(4 * time.Minute),
		},
	}

	merged := mergeSentSetDeclines(sets, declines, debugDeclines)
	if len(merged) != 3 {
		t.Fatalf("expected 3 rows, got %#v", merged)
	}

	bySet := make(map[int64]entityDB.SentSet, len(merged))
	for _, set := range merged {
		bySet[set.SetId] = set
	}

	real := bySet[100]
	if real.DeclineActorP1 == nil || real.DeclineActorP1.PlatformID != realActor.PlatformID {
		t.Fatalf("expected real actor to win, got %#v", real.DeclineActorP1)
	}
	if real.DeclinedAtP1 == nil || !real.DeclinedAtP1.Equal(now) {
		t.Fatalf("expected real decline time, got %#v", real.DeclinedAtP1)
	}

	debugRow := bySet[300]
	if debugRow.DeclineActorP1 == nil || debugRow.DeclineActorP1.PlatformID != debugOnly.PlatformID {
		t.Fatalf("expected synthetic debug actor, got %#v", debugRow.DeclineActorP1)
	}
	if real.DeclineActorP2 == nil || real.DeclineActorP2.PlatformID != debugActor.PlatformID {
		t.Fatalf("expected debug actor to fill empty side, got %#v", real.DeclineActorP2)
	}

	syntheticReal := bySet[200]
	if syntheticReal.DeclineActorP2 == nil || syntheticReal.DeclineActorP2.PlatformID != otherActor.PlatformID {
		t.Fatalf("expected synthetic real actor, got %#v", syntheticReal.DeclineActorP2)
	}
}
