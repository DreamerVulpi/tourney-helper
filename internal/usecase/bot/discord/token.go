package discord

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const discordAPIV10 = "https://discord.com/api/v10"

func NormalizeBotToken(raw string) string {
	token := strings.TrimSpace(raw)
	if token == "" {
		return ""
	}

	lower := strings.ToLower(token)
	if strings.HasPrefix(lower, "bot ") {
		return "Bot " + strings.TrimSpace(token[4:])
	}
	if strings.HasPrefix(lower, "bearer ") {
		return token
	}
	if strings.HasPrefix(lower, "bot") && len(token) > 3 && token[3] != ' ' {
		return "Bot " + strings.TrimSpace(token[3:])
	}
	return "Bot " + token
}

func ValidateBotToken(ctx context.Context, rawToken, expectedApplicationID string) (string, error) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawToken)), "bearer ") {
		return "", fmt.Errorf("discord | expected Bot Token, got OAuth Bearer token")
	}

	token := NormalizeBotToken(rawToken)
	if token == "" {
		return "", fmt.Errorf("discord | bot token is empty")
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discordAPIV10+"/users/@me", nil)
	if err != nil {
		return "", fmt.Errorf("discord | build bot token request: %w", err)
	}
	req.Header.Set("Authorization", token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("discord | validate bot token: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusUnauthorized {
		return "", fmt.Errorf("discord | bot token is invalid or belongs to another application")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("discord | bot token validation failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var me struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &me); err != nil {
		return "", fmt.Errorf("discord | decode bot token response: %w", err)
	}
	if expectedApplicationID != "" && me.ID != expectedApplicationID {
		return "", fmt.Errorf("discord | bot token and Client ID belong to different Discord applications (bot=%s, client=%s)", me.ID, expectedApplicationID)
	}

	return token, nil
}
