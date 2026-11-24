package service

import (
	"context"
	"fmt"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
)

type ElectronicQueueRenderer interface {
	RenderWithState(state entity.ElectronicQueueState, themeName string, lang string) (string, error)
	ListThemes() ([]string, error)
	GetThemeCSS(name string) (string, error)
}

type ElectronicQueueService struct {
	renderer ElectronicQueueRenderer
	provider entity.ElectronicQueueProvider
}

func NewElectronicQueueService(renderer ElectronicQueueRenderer, provider entity.ElectronicQueueProvider) *ElectronicQueueService {
	return &ElectronicQueueService{
		renderer: renderer,
		provider: provider,
	}
}

func (s *ElectronicQueueService) Render(state entity.ElectronicQueueState, lang string) (string, error) {
	html, err := s.renderer.RenderWithState(state, state.Theme, lang)
	if err != nil {
		return "", fmt.Errorf("render electronic queue: %w", err)
	}
	return html, nil
}

func (s *ElectronicQueueService) List(ctx context.Context, mode string) ([]entity.ElectronicQueueEntry, error) {
	if s.provider == nil {
		return []entity.ElectronicQueueEntry{}, nil
	}
	items, err := s.provider.ListElectronicQueue(ctx, mode)
	if err != nil {
		return nil, fmt.Errorf("list electronic queue: %w", err)
	}
	if items == nil {
		items = []entity.ElectronicQueueEntry{}
	}
	return items, nil
}

func (s *ElectronicQueueService) LobbyData(ctx context.Context) (entity.ElectronicQueueLobbyData, error) {
	if s.provider == nil {
		return entity.ElectronicQueueLobbyData{}, nil
	}
	data, err := s.provider.ListElectronicQueueLobbyData(ctx)
	if err != nil {
		return entity.ElectronicQueueLobbyData{}, fmt.Errorf("list electronic queue lobby: %w", err)
	}
	return data, nil
}

func (s *ElectronicQueueService) ReorderLobbyPlayers(ctx context.Context, ids []int) error {
	if s.provider == nil {
		return nil
	}
	if err := s.provider.ReorderElectronicQueueLobbyPlayers(ctx, ids); err != nil {
		return fmt.Errorf("reorder electronic queue lobby: %w", err)
	}
	return nil
}

func (s *ElectronicQueueService) ReorderEntries(ctx context.Context, mode string, ids []int) error {
	if s.provider == nil {
		return nil
	}
	if err := s.provider.ReorderElectronicQueueEntries(ctx, mode, ids); err != nil {
		return fmt.Errorf("reorder electronic queue entries: %w", err)
	}
	return nil
}

func (s *ElectronicQueueService) TrialDefinitions(ctx context.Context) ([]entity.ElectronicQueueTrialDefinition, error) {
	if s.provider == nil {
		return []entity.ElectronicQueueTrialDefinition{}, nil
	}
	items, err := s.provider.ListElectronicQueueTrialDefinitions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list electronic queue trial definitions: %w", err)
	}
	if items == nil {
		items = []entity.ElectronicQueueTrialDefinition{}
	}
	return items, nil
}

func (s *ElectronicQueueService) ListThemes() ([]string, error) {
	return s.renderer.ListThemes()
}

func (s *ElectronicQueueService) GetThemeCSS(name string) (string, error) {
	return s.renderer.GetThemeCSS(name)
}
