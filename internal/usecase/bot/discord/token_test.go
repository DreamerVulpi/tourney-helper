package discord

import "testing"

func TestNormalizeBotToken(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "raw token", in: "MTA123", want: "Bot MTA123"},
		{name: "already prefixed", in: "Bot MTA123", want: "Bot MTA123"},
		{name: "lowercase prefix", in: "bot MTA123", want: "Bot MTA123"},
		{name: "missing space", in: "BotMTA123", want: "Bot MTA123"},
		{name: "trim spaces", in: "  MTA123  ", want: "Bot MTA123"},
		{name: "bearer passes through", in: "Bearer MTA123", want: "Bearer MTA123"},
		{name: "empty", in: "   ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeBotToken(tt.in); got != tt.want {
				t.Fatalf("NormalizeBotToken(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
