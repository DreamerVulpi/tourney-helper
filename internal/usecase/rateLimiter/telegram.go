package rateLimiter

import "github.com/dreamervulpi/tourney-helper/internal/usecase/platformRules"

func NewTelegramLimiter(reader MetricsReader) *RateLimiter {
	return &RateLimiter{
		rules:  platformRules.TelegramRules{},
		reader: reader,
	}
}
