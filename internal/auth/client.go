package auth

import (
	"context"

	"github.com/dreamervulpi/tourney-helper/internal/infrastructure/challonge"
	"github.com/dreamervulpi/tourney-helper/internal/infrastructure/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
)

func GetClientStartgg(stAuth *AuthClient, collector *metrics.Collector) (*startgg.Client, error) {
	ctx := context.Background()
	if err := stAuth.Init(ctx); err != nil {
		return nil, err
	}

	client := startgg.NewClient(stAuth.HTTPClient)
	client.Metrics = collector
	return client, nil
}

func GetClientChallonge(chAuth *AuthClient, collector *metrics.Collector, limiter *rateLimiter.RateLimiter) (*challonge.Client, error) {
	ctx := context.Background()
	if err := chAuth.Init(ctx); err != nil {
		return nil, err
	}

	client := challonge.NewClient(chAuth.HTTPClient, chAuth.Token.AccessToken)
	client.Metrics = collector
	client.Limiter = limiter
	return client, nil
}
