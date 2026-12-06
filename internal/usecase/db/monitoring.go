package db

import (
	"context"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type Monitoring struct {
	Repo entity.MonitoringRepo
}

func (m *Monitoring) AddMonitoring(ctx context.Context, items []entity.Monitoring) error {
	return m.Repo.AddBatch(ctx, items)
}

func (m *Monitoring) GetMonitoring(ctx context.Context) (entity.MonitoringGetListResponse, error) {
	list, err := m.Repo.GetList(ctx)
	if err != nil {
		return entity.MonitoringGetListResponse{}, err
	}
	return entity.MonitoringGetListResponse{List: list}, nil
}
