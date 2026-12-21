package challonge_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	entityChallonge "github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	infraChallonge "github.com/dreamervulpi/tourney-helper/internal/infrastructure/challonge"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*infraChallonge.Client, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	client := infraChallonge.NewClient(server.Client(), "TOKEN")
	client.SetBaseURL(server.URL)
	return client, server.Close
}

func TestGetTournament_V21SnakeCase(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tournaments/test-cup.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization-Type") != "v2" {
			t.Fatalf("unexpected auth type: %s", r.Header.Get("Authorization-Type"))
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Fatalf("unexpected accept header: %s", r.Header.Get("Accept"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   "30201",
				"type": "tournament",
				"attributes": map[string]any{
					"name":            "Test Cup",
					"url":             "test-cup",
					"tournament_type": "single elimination",
				},
			},
		})
	})
	defer closeServer()

	tournament, err := client.GetTournament(context.Background(), "test-cup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tournament.Name != "Test Cup" {
		t.Fatalf("unexpected tournament: %+v", tournament)
	}
}

func TestGetMatches_V21PaginationAndState(t *testing.T) {
	var pages []string
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tournaments/test-cup/matches.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("state") != "open" {
			t.Fatalf("unexpected state: %s", r.URL.Query().Get("state"))
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page != "1" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []any{
				map[string]any{
					"id":   "186702200",
					"type": "match",
					"attributes": map[string]any{
						"state":                "open",
						"round":                1,
						"identifier":           "A",
						"suggested_play_order": 1,
						"scores":               "0 - 0",
						"score_in_sets":        [][]int{{0, 0}},
						"points_by_participant": []any{
							map[string]any{"participant_id": 112579135, "scores": []int{0}},
							map[string]any{"participant_id": 112579132, "scores": []int{0}},
						},
						"winner_id": nil,
					},
					"relationships": map[string]any{
						"player1": map[string]any{"data": map[string]any{"id": "112579135", "type": "participant"}},
						"player2": map[string]any{"data": map[string]any{"id": "112579132", "type": "participant"}},
					},
				},
			},
		})
	})
	defer closeServer()

	matches, err := client.GetMatches(context.Background(), "test-cup", []entityChallonge.State{entityChallonge.Open})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}
	match := matches[0]
	if match.ID != "186702200" || match.State != entityChallonge.Open {
		t.Fatalf("unexpected match: %+v", match)
	}
	if len(match.PointsByParticipant) != 2 || match.PointsByParticipant[0].ParticipantID != 112579135 {
		t.Fatalf("unexpected points: %+v", match.PointsByParticipant)
	}
	if match.Relationships.Player1 == nil || match.Relationships.Player1.Data == nil ||
		match.Relationships.Player1.Data.ID != "112579135" {
		t.Fatalf("unexpected relationships: %+v", match.Relationships)
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("unexpected pages: %v", pages)
	}
}

func TestListParticipants_V21Pagination(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tournaments/test-cup/participants.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("per_page") != strconv.Itoa(25) {
			t.Fatalf("unexpected per_page: %s", r.URL.Query().Get("per_page"))
		}
		if r.URL.Query().Get("page") != "1" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []any{
				map[string]any{
					"id":   "76",
					"type": "participant",
					"attributes": map[string]any{
						"name":          "Player One",
						"seed":          1,
						"group_id":      0,
						"tournament_id": 21,
						"username":      "player_one",
						"final_rank":    1,
						"misc":          "",
						"states":        map[string]any{"active": true},
					},
				},
			},
		})
	})
	defer closeServer()

	participants, err := client.ListParticipants(context.Background(), "test-cup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(participants) != 1 {
		t.Fatalf("expected 1 participant, got %d", len(participants))
	}
	p := participants[0]
	if p.ID != "76" || p.Name != "Player One" || p.Username != "player_one" || p.TournamentID != 21 {
		t.Fatalf("unexpected participant: %+v", p)
	}
}

func TestGetMatches_ErrorArray(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode([]any{
			map[string]any{"detail": "Unauthorized", "status": 401},
		})
	})
	defer closeServer()

	_, err := client.GetTournament(context.Background(), "test-cup")
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("expected Unauthorized error, got %v", err)
	}
}

func TestExtractSlug(t *testing.T) {
	cases := map[string]string{
		"https://challonge.com/test-cup":            "test-cup",
		"https://challonge.com/en/test-cup/":        "test-cup",
		"https://www.challonge.com/ru/test-cup?x=1": "test-cup",
		"test-cup": "test-cup",
	}
	for input, want := range cases {
		if got := infraChallonge.ExtractSlug(input); got != want {
			t.Fatalf("ExtractSlug(%q): got %q, want %q", input, got, want)
		}
	}
}

func TestGetTournament_ErrorObject(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": map[string]any{
				"detail": "Tournament with ID or URL 8ixktdvp does not exist",
				"status": 404,
			},
		})
	})
	defer closeServer()

	_, err := client.GetTournament(context.Background(), "8ixktdvp")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "8ixktdvp does not exist") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "only owned tournaments") {
		t.Fatalf("expected ownership hint, got: %v", err)
	}
}

type fakeLimiter struct {
	waits    int
	releases int
}

func (f *fakeLimiter) Wait(context.Context, entityRateLimiter.Operation) error {
	f.waits++
	return nil
}

func (f *fakeLimiter) Release(entityRateLimiter.Operation) {
	f.releases++
}

func TestClient_RateLimitError(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": map[string]any{"detail": "Too Many Requests", "status": 429},
		})
	})
	defer closeServer()

	_, err := client.GetTournament(context.Background(), "test-cup")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *infraChallonge.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}
	if !apiErr.IsRateLimit() || apiErr.Status != http.StatusTooManyRequests {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}
	if apiErr.RetryAfterDuration() != 3*time.Second {
		t.Fatalf("unexpected retry after: %v", apiErr.RetryAfterDuration())
	}
}

func TestClient_UsesLimiter(t *testing.T) {
	client, closeServer := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   "30201",
				"type": "tournament",
				"attributes": map[string]any{
					"name":            "Test Cup",
					"tournament_type": "single elimination",
				},
			},
		})
	})
	defer closeServer()

	limiter := &fakeLimiter{}
	client.Limiter = limiter

	if _, err := client.GetTournament(context.Background(), "test-cup"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if limiter.waits != 1 || limiter.releases != 1 {
		t.Fatalf("expected 1 wait/release, got %d/%d", limiter.waits, limiter.releases)
	}
}
