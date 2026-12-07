package challonge

import (
	"context"
	"fmt"
	"net/url"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	infraChallonge "github.com/dreamervulpi/tourney-helper/internal/infrastructure/challonge"
)

type BracketProvider struct{}

func NewBracketProvider() *BracketProvider {
	return &BracketProvider{}
}

func (p *BracketProvider) GetBracket(_ context.Context, id string) (*entity.Bracket, error) {
	slug := infraChallonge.ExtractSlug(id)
	if slug == "" {
		return nil, fmt.Errorf("challonge bracket: empty tournament slug")
	}

	return &entity.Bracket{
		Label:    slug,
		EmbedURL: fmt.Sprintf("https://challonge.com/%s/module", url.PathEscape(slug)),
	}, nil
}
