package platformRules

import (
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
)

type TelegramRules struct{}

func (TelegramRules) Limits() entity.Limits {
	return entity.Limits{
		RequestPerSecond:  25,
		RequestPerMinute:  1500,
		MessagesPerMinute: 1500,
	}
}
