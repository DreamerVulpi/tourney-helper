package platformRules

import (
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
)

type ChallongeRules struct{}

func (ChallongeRules) Limits() entity.Limits {
	return entity.Limits{
		RequestPerSecond: 5,
		RequestPerMinute: 60,
	}
}
