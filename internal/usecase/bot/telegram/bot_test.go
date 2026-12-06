package telegram

import "testing"

func TestTelegramCommand(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/getId", "/getid"},
		{"/getId@test_bot", "/getid"},
		{"/getid -100123", "/getid"},
		{"/START", "/start"},
		{"hello", ""},
		{"", ""},
	}

	for _, tt := range tests {
		if got := telegramCommand(tt.input); got != tt.want {
			t.Fatalf("telegramCommand(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
