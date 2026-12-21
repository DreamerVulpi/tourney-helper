package validator

import (
	"net/url"
	"regexp"
	"strings"
)

type ChallongePlatform struct{}

func NewChallongePlatform() *ChallongePlatform {
	return &ChallongePlatform{}
}

func (p *ChallongePlatform) Name() string {
	return "challonge"
}

var challongeHosts = []string{
	"challonge.com",
	"www.challonge.com",
}

var challongeLocales = map[string]bool{
	"ru": true, "en": true, "es": true, "fr": true, "de": true,
	"ja": true, "ko": true, "zh": true, "pt": true, "it": true,
}

var challongeSlugRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func (p *ChallongePlatform) Match(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(u.Hostname())
	for _, h := range challongeHosts {
		if host == h {
			return true
		}
	}

	return false
}

func (p *ChallongePlatform) Validate(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if !p.Match(rawURL) {
		return false
	}

	parts := make([]string, 0)
	for _, part := range strings.Split(u.Path, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) > 0 && challongeLocales[strings.ToLower(parts[0])] {
		parts = parts[1:]
	}
	if len(parts) != 1 {
		return false
	}

	return challongeSlugRe.MatchString(parts[0])
}
