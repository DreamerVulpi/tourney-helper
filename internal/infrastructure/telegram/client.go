package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	entityTelegram "github.com/dreamervulpi/tourney-helper/internal/entity/telegram"
)

const defaultBaseURL = "https://api.telegram.org"

// APIError is returned when Telegram responds with ok=false.
type APIError struct {
	Code        int
	Description string
	RetryAfter  int
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.RetryAfter > 0 {
		return fmt.Sprintf("telegram api error %d: %s (retry after %ds)", e.Code, e.Description, e.RetryAfter)
	}
	return fmt.Sprintf("telegram api error %d: %s", e.Code, e.Description)
}

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:      token,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) SetBaseURL(url string) {
	if url != "" {
		c.baseURL = url
	}
}

func (c *Client) endpoint(method string) string {
	return fmt.Sprintf("%s/bot%s/%s", c.baseURL, c.token, method)
}

func (c *Client) call(ctx context.Context, method string, payload any, target any) error {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("telegram | marshal payload: %w", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(method), body)
	if err != nil {
		return fmt.Errorf("telegram | create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("telegram | do request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("telegram | read response: %w", err)
	}

	var envelope entityTelegram.APIResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("telegram | decode response: %w (http %d)", err, resp.StatusCode)
	}

	if !envelope.OK {
		apiErr := &APIError{
			Code:        envelope.ErrorCode,
			Description: envelope.Description,
		}
		if apiErr.Code == 0 {
			apiErr.Code = resp.StatusCode
		}
		if envelope.Parameters != nil {
			apiErr.RetryAfter = envelope.Parameters.RetryAfter
		}
		return apiErr
	}

	if target == nil {
		return nil
	}

	resultRaw, err := json.Marshal(envelope.Result)
	if err != nil {
		return fmt.Errorf("telegram | re-marshal result: %w", err)
	}
	if err := json.Unmarshal(resultRaw, target); err != nil {
		return fmt.Errorf("telegram | decode result: %w", err)
	}

	return nil
}

func (c *Client) GetMe(ctx context.Context) (*entityTelegram.User, error) {
	var user entityTelegram.User
	if err := c.call(ctx, "getMe", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// ChatID can be a numeric id or an @username.
func chatIDValue(chatID string) any {
	if id, err := strconv.ParseInt(chatID, 10, 64); err == nil {
		return id
	}
	return chatID
}

func (c *Client) SendMessage(
	ctx context.Context,
	chatID string,
	text string,
	keyboard *entityTelegram.InlineKeyboardMarkup,
) (*entityTelegram.Message, error) {
	return c.sendMessage(ctx, chatID, text, keyboard, "")
}

// SendMessageMarkdown sends a message with Telegram MarkdownV2 formatting enabled.
func (c *Client) SendMessageMarkdown(
	ctx context.Context,
	chatID string,
	text string,
	keyboard *entityTelegram.InlineKeyboardMarkup,
) (*entityTelegram.Message, error) {
	return c.sendMessage(ctx, chatID, text, keyboard, "MarkdownV2")
}

// SendPhotoMarkdown sends a photo with a MarkdownV2 caption and optional inline keyboard.
func (c *Client) SendPhotoMarkdown(
	ctx context.Context,
	chatID string,
	photo string,
	caption string,
	keyboard *entityTelegram.InlineKeyboardMarkup,
) (*entityTelegram.Message, error) {
	payload := map[string]any{
		"chat_id":    chatIDValue(chatID),
		"photo":      photo,
		"caption":    caption,
		"parse_mode": "MarkdownV2",
	}
	if keyboard != nil {
		payload["reply_markup"] = keyboard
	}

	var message entityTelegram.Message
	if err := c.call(ctx, "sendPhoto", payload, &message); err != nil {
		return nil, err
	}
	return &message, nil
}

func (c *Client) sendMessage(
	ctx context.Context,
	chatID string,
	text string,
	keyboard *entityTelegram.InlineKeyboardMarkup,
	parseMode string,
) (*entityTelegram.Message, error) {
	payload := map[string]any{
		"chat_id":                  chatIDValue(chatID),
		"text":                     text,
		"disable_web_page_preview": true,
	}
	if parseMode != "" {
		payload["parse_mode"] = parseMode
	}
	if keyboard != nil {
		payload["reply_markup"] = keyboard
	}

	var message entityTelegram.Message
	if err := c.call(ctx, "sendMessage", payload, &message); err != nil {
		return nil, err
	}
	return &message, nil
}

func (c *Client) DeleteWebhook(ctx context.Context) error {
	payload := map[string]any{
		"drop_pending_updates": false,
	}
	return c.call(ctx, "deleteWebhook", payload, nil)
}

func (c *Client) GetUpdates(ctx context.Context, offset int64, timeoutSeconds int) ([]entityTelegram.Update, error) {
	payload := map[string]any{
		"offset":          offset,
		"timeout":         timeoutSeconds,
		"allowed_updates": []string{"message", "callback_query"},
	}

	var updates []entityTelegram.Update
	if err := c.call(ctx, "getUpdates", payload, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

func (c *Client) AnswerCallbackQuery(ctx context.Context, callbackID string, text string) error {
	payload := map[string]any{
		"callback_query_id": callbackID,
	}
	if text != "" {
		payload["text"] = text
	}

	return c.call(ctx, "answerCallbackQuery", payload, nil)
}

func (c *Client) GetChat(ctx context.Context, chatID string) (*entityTelegram.Chat, error) {
	payload := map[string]any{
		"chat_id": chatIDValue(chatID),
	}

	var chat entityTelegram.Chat
	if err := c.call(ctx, "getChat", payload, &chat); err != nil {
		return nil, err
	}
	return &chat, nil
}
