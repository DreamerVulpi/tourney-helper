package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	entityPlatformRules "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	infraTelegram "github.com/dreamervulpi/tourney-helper/internal/infrastructure/telegram"
	usecaseMetrics "github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	usecaseRateLimiter "github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

type fakeTelegramServer struct {
	mu            sync.Mutex
	lastChat      map[int64]time.Time
	perChatDelay  time.Duration
	globalLimit   int
	globalWindow  time.Time
	globalCount   int
	failFirstWith int
	requests      int
}

func (s *fakeTelegramServer) handler(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		ChatID any    `json:"chat_id"`
		Text   string `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)

	chatID := int64(0)
	switch v := payload.ChatID.(type) {
	case float64:
		chatID = int64(v)
	case string:
		// For this test all chat ids are numeric.
	}

	now := time.Now()

	s.mu.Lock()
	s.requests++

	if s.failFirstWith == 429 {
		s.failFirstWith = 0
		s.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          false,
			"error_code":  429,
			"description": "Too Many Requests",
		})
		return
	}

	if s.lastChat == nil {
		s.lastChat = make(map[int64]time.Time)
	}
	if s.perChatDelay > 0 {
		if last, ok := s.lastChat[chatID]; ok && now.Sub(last) < s.perChatDelay {
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":          false,
				"error_code":  429,
				"description": "Too Many Requests",
				"parameters":  map[string]any{"retry_after": 1},
			})
			return
		}
	}
	s.lastChat[chatID] = now

	if s.globalLimit > 0 {
		if s.globalWindow.IsZero() || now.Sub(s.globalWindow) >= time.Second {
			s.globalWindow = now
			s.globalCount = 0
		}
		s.globalCount++
		if s.globalCount > s.globalLimit {
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":          false,
				"error_code":  429,
				"description": "Too Many Requests",
				"parameters":  map[string]any{"retry_after": 1},
			})
			return
		}
	}
	s.mu.Unlock()

	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true,
		"result": map[string]any{
			"message_id": 1,
			"chat":       map[string]any{"id": chatID, "type": "private"},
		},
	})
}

func newTestTelegramSender(t *testing.T, server *httptest.Server) (*TelegramSender, *Gate) {
	t.Helper()

	client := infraTelegram.NewClient("TEST")
	client.SetBaseURL(server.URL)

	collector := usecaseMetrics.NewCollector()
	limiter := usecaseRateLimiter.New(platformTelegramRules{}, collector)
	gate := NewGate()
	gate.ChatInterval = 20 * time.Millisecond

	runtime := usecaseSender.NewRuntimeConfig(config.NotificationSystem{
		Rules: config.RulesMatches{
			StandardFormat: "FT2",
			FinalsFormat:   "FT3",
			Stage:          "Random",
			Rounds:         3,
			Duration:       60,
		},
	})

	return &TelegramSender{
		client:  client,
		Runtime: runtime,
		Metrics: collector,
		Limiter: limiter,
		Gate:    gate,
	}, gate
}

type platformTelegramRules struct{}

func (platformTelegramRules) Limits() entityPlatformRules.Limits {
	return entityPlatformRules.Limits{
		RequestPerSecond:  100,
		RequestPerMinute:  10000,
		MessagesPerMinute: 10000,
	}
}

func testSet(targetID string) entitySender.SetData {
	return entitySender.SetData{
		TournamentName: "Test Cup",
		ContactPlayer1: entitySender.Participant{MessengerID: targetID, GameNickname: "P1", Locale: "en"},
		ContactPlayer2: entitySender.Participant{MessengerID: "other", GameNickname: "P2", Locale: "en"},
	}
}

func TestTelegramIntegration_SpacesSameChat(t *testing.T) {
	fake := &fakeTelegramServer{perChatDelay: 15 * time.Millisecond}
	server := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer server.Close()

	sender, _ := newTestTelegramSender(t, server)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := sender.SendMessage(ctx, "100", nil, testSet("100")); err != nil {
			t.Fatalf("send #%d: %v", i+1, err)
		}
	}
}

func TestTelegramIntegration_DifferentChats(t *testing.T) {
	fake := &fakeTelegramServer{globalLimit: 10}
	server := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer server.Close()

	sender, _ := newTestTelegramSender(t, server)
	ctx := context.Background()

	for _, chatID := range []string{"1", "2", "3", "4", "5"} {
		if _, err := sender.SendMessage(ctx, chatID, nil, testSet(chatID)); err != nil {
			t.Fatalf("send to %s: %v", chatID, err)
		}
	}
}

func TestTelegramIntegration_429WithoutRetryAfterSetsDefaultBackoff(t *testing.T) {
	fake := &fakeTelegramServer{failFirstWith: 429}
	server := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer server.Close()

	sender, gate := newTestTelegramSender(t, server)
	ctx := context.Background()

	_, err := sender.SendMessage(ctx, "100", nil, testSet("100"))
	if err == nil {
		t.Fatal("expected 429 error")
	}
	if remaining := gate.BackoffRemaining(); remaining < 25*time.Second {
		t.Fatalf("expected default backoff (~30s), got %v", remaining)
	}
}

func TestTelegramIntegration_ControlMessageUsesGate(t *testing.T) {
	fake := &fakeTelegramServer{perChatDelay: 15 * time.Millisecond}
	server := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer server.Close()

	client := infraTelegram.NewClient("TEST")
	client.SetBaseURL(server.URL)

	gate := NewGate()
	gate.ChatInterval = 20 * time.Millisecond

	handler := &Handler{
		Client:  client,
		Gate:    gate,
		Metrics: usecaseMetrics.NewCollector(),
	}

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := handler.sendControlMessage(ctx, "200", "hello", nil); err != nil {
			t.Fatalf("control message #%d: %v", i+1, err)
		}
	}
}
