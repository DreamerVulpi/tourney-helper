package rateLimiter

import "github.com/dreamervulpi/tourney-helper/internal/usecase/platformRules"

func NewChallongeLimiter(reader MetricsReader) *RateLimiter {
	return &RateLimiter{
		rules:  platformRules.ChallongeRules{},
		reader: reader,
	}
}
