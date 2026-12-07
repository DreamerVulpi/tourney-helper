package telegram_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	entityTelegram "github.com/dreamervulpi/tourney-helper/internal/entity/telegram"
	infraTelegram "github.com/dreamervulpi/tourney-helper/internal/infrastructure/telegram"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*infraTelegram.Client, func()) {
	t.Helper()

	server := httptest.NewServer(handler)
	client := infraTelegram.NewClient("TEST_TOKEN")
	client.SetBaseURL(server.URL)

	return client, server.Close
}

func TestClient_GetMe(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTEST_TOKEN/getMe" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": map[string]any{
				"id":         42,
				"is_bot":     true,
				"first_name": "Bot",
				"username":   "test_bot",
			},
		})
	})
	defer closeServer()

	user, err := client.GetMe(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != 42 || user.Username != "test_bot" || !user.IsBot {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestClient_SendMessage_WithButton(t *testing.T) {
	var got map[string]any

	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTEST_TOKEN/sendMessage" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode body: %v", err)
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": map[string]any{
				"message_id": 1,
				"text":       "hello",
				"chat":       map[string]any{"id": 100, "type": "private"},
			},
		})
	})
	defer closeServer()

	keyboard := &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{
			{{Text: "Open", URL: "https://t.me/test_bot?start=abc"}},
		},
	}

	msg, err := client.SendMessage(context.Background(), "-100123", "hello", keyboard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.MessageID != 1 {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if got["chat_id"] != float64(-100123) {
		t.Fatalf("expected numeric chat_id, got %#v", got["chat_id"])
	}
	if got["text"] != "hello" {
		t.Fatalf("unexpected text: %#v", got["text"])
	}
	if _, ok := got["reply_markup"]; !ok {
		t.Fatal("expected reply_markup in payload")
	}
}

func TestClient_SendMessageMarkdown_UsesMarkdownV2(t *testing.T) {
	var got map[string]any

	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTEST_TOKEN/sendMessage" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": map[string]any{
				"message_id": 1,
				"chat":       map[string]any{"id": 100, "type": "private"},
			},
		})
	})
	defer closeServer()

	if _, err := client.SendMessageMarkdown(context.Background(), "100", "*hello*", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got["parse_mode"] != "MarkdownV2" {
		t.Fatalf("expected MarkdownV2 parse mode, got %#v", got["parse_mode"])
	}
}

func TestClient_SendPhotoMarkdown_UsesMarkdownV2(t *testing.T) {
	var got map[string]any

	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTEST_TOKEN/sendPhoto" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": map[string]any{
				"message_id": 1,
				"chat":       map[string]any{"id": 100, "type": "private"},
			},
		})
	})
	defer closeServer()

	if _, err := client.SendPhotoMarkdown(context.Background(), "100", "https://example.com/logo.png", "*caption*", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got["parse_mode"] != "MarkdownV2" {
		t.Fatalf("expected MarkdownV2 parse mode, got %#v", got["parse_mode"])
	}
}

func TestClient_APIError_WithRetryAfter(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          false,
			"error_code":  429,
			"description": "Too Many Requests: retry after 5",
			"parameters": map[string]any{
				"retry_after": 5,
			},
		})
	})
	defer closeServer()

	_, err := client.SendMessage(context.Background(), "123", "hello", nil)
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*infraTelegram.APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.Code != 429 || apiErr.RetryAfter != 5 {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}
}
