package sender

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sort"
	"sync"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityMetrics "github.com/dreamervulpi/tourney-helper/internal/entity/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
)

type DeclineTokenMeta struct {
	ParticipantID       int
	ParticipantNickname string
	SetID               int64
	Side                int
	DeliveryMethod      string
	DeliveryRef         string
	SetState            *int
	Debug               bool
}

type DeclineService struct {
	mu       sync.Mutex
	db       *dbManager.Database
	platform string
	slug     string
	debug    bool

	declines map[string]entityDB.ParticipationDecline
	tokens   map[string]DeclineTokenMeta
	onChange func(count int)
}

func NewDeclineService(db *dbManager.Database) *DeclineService {
	return &DeclineService{
		db:       db,
		declines: make(map[string]entityDB.ParticipationDecline),
		tokens:   make(map[string]DeclineTokenMeta),
	}
}

func (s *DeclineService) SetOnChange(callback func(count int)) {
	s.mu.Lock()
	s.onChange = callback
	s.mu.Unlock()
}

func (s *DeclineService) StartSession(ctx context.Context, platform, slug string, debug bool) error {
	s.mu.Lock()
	s.platform = platform
	s.slug = slug
	s.debug = debug
	s.declines = make(map[string]entityDB.ParticipationDecline)
	s.tokens = make(map[string]DeclineTokenMeta)
	s.mu.Unlock()

	if !debug && s.db != nil {
		list, err := s.db.GetDeclines(ctx, platform, slug)
		if err != nil {
			return err
		}
		s.mu.Lock()
		for _, decline := range list {
			s.declines[participantKey(decline.ParticipantId)] = decline
		}
		s.mu.Unlock()
	}

	s.notify()
	return nil
}

func (s *DeclineService) StopSession() {
	s.mu.Lock()
	s.declines = make(map[string]entityDB.ParticipationDecline)
	s.tokens = make(map[string]DeclineTokenMeta)
	s.platform = ""
	s.slug = ""
	s.debug = false
	s.mu.Unlock()
	s.notify()
}

func (s *DeclineService) IsDeclined(participantID int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.debug || participantID <= 0 {
		return false
	}
	_, ok := s.declines[participantKey(participantID)]
	return ok
}

func (s *DeclineService) IssueToken(meta DeclineTokenMeta) string {
	token := randomDeclineToken()
	s.mu.Lock()
	s.tokens[token] = meta
	s.mu.Unlock()
	return token
}

func (s *DeclineService) RecordToken(ctx context.Context, token string, actor entityDB.DeclineActor) (entityDB.ParticipationDecline, bool, error) {
	s.mu.Lock()
	meta, ok := s.tokens[token]
	platform := s.platform
	slug := s.slug
	debug := s.debug || meta.Debug
	s.mu.Unlock()
	if !ok {
		return entityDB.ParticipationDecline{}, false, fmt.Errorf("decline token not found")
	}

	if debug {
		now := time.Now()
		decline := entityDB.ParticipationDecline{
			ParticipantId:       meta.ParticipantID,
			ParticipantNickname: meta.ParticipantNickname,
			TournamentPlatform:  platform,
			TournamentSlug:      slug,
			SetId:               meta.SetID,
			Side:                meta.Side,
			DeliveryMethod:      meta.DeliveryMethod,
			DeliveryRef:         meta.DeliveryRef,
			SetState:            meta.SetState,
			DeclinerPlatform:    actor.Platform,
			DeclinerPlatformID:  actor.PlatformID,
			DeclinerNickname:    actor.Nickname,
			ReceivedAt:          now,
			CreatedAt:           now,
		}

		if s.db != nil {
			persisted, err := s.db.UpsertDebugDecline(ctx, entityDB.DebugParticipationDeclineAddRequest{
				ParticipantNickname: meta.ParticipantNickname,
				TournamentPlatform:  platform,
				TournamentSlug:      slug,
				SetId:               meta.SetID,
				Side:                meta.Side,
				DeliveryMethod:      meta.DeliveryMethod,
				DeliveryRef:         meta.DeliveryRef,
				SetState:            meta.SetState,
				DeclinerPlatform:    actor.Platform,
				DeclinerPlatformID:  actor.PlatformID,
				DeclinerNickname:    actor.Nickname,
			})
			if err != nil {
				return entityDB.ParticipationDecline{}, true, err
			}
			decline.ParticipantId = 0
			decline.ParticipantNickname = persisted.ParticipantNickname
			decline.SetId = persisted.SetId
			decline.Side = persisted.Side
			decline.DeliveryMethod = persisted.DeliveryMethod
			decline.DeliveryRef = persisted.DeliveryRef
			decline.SetState = persisted.SetState
			decline.DeclinerPlatform = persisted.DeclinerPlatform
			decline.DeclinerPlatformID = persisted.DeclinerPlatformID
			decline.DeclinerNickname = persisted.DeclinerNickname
			decline.ReceivedAt = persisted.ReceivedAt
			decline.CreatedAt = persisted.CreatedAt
		}

		s.mu.Lock()
		key := debugDeclineKey(token)
		if existing, exists := s.declines[key]; exists {
			decline.CreatedAt = existing.CreatedAt
			decline.ParticipantNickname = existing.ParticipantNickname
			decline.SetId = existing.SetId
			decline.Side = existing.Side
			decline.DeliveryMethod = existing.DeliveryMethod
			decline.DeliveryRef = existing.DeliveryRef
			decline.SetState = existing.SetState
		}
		s.declines[key] = decline
		s.mu.Unlock()
		s.notify()
		return decline, true, nil
	}

	if s.db == nil {
		return entityDB.ParticipationDecline{}, false, fmt.Errorf("decline database is not initialized")
	}

	decline, err := s.db.UpsertDecline(ctx, entityDB.ParticipationDeclineAddRequest{
		ParticipantId:       meta.ParticipantID,
		ParticipantNickname: meta.ParticipantNickname,
		TournamentPlatform:  platform,
		TournamentSlug:      slug,
		SetId:               meta.SetID,
		Side:                meta.Side,
		DeliveryMethod:      meta.DeliveryMethod,
		DeliveryRef:         meta.DeliveryRef,
		SetState:            meta.SetState,
		DeclinerPlatform:    actor.Platform,
		DeclinerPlatformID:  actor.PlatformID,
		DeclinerNickname:    actor.Nickname,
	})
	if err != nil {
		return entityDB.ParticipationDecline{}, false, err
	}

	s.mu.Lock()
	s.declines[participantKey(decline.ParticipantId)] = decline
	s.mu.Unlock()
	s.notify()
	return decline, false, nil
}

func (s *DeclineService) Materialize(ctx context.Context) error {
	s.mu.Lock()
	debug := s.debug
	platform := s.platform
	slug := s.slug
	s.mu.Unlock()
	if debug || s.db == nil {
		return nil
	}
	return s.db.MaterializeDeclines(ctx, platform, slug)
}

func (s *DeclineService) Snapshot() ([]entityMetrics.DeclineSnapshot, int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]entityMetrics.DeclineSnapshot, 0, len(s.declines))
	for _, decline := range s.declines {
		list = append(list, entityMetrics.DeclineSnapshot{
			SetID:               decline.SetId,
			ParticipantNickname: decline.ParticipantNickname,
			TournamentPlatform:  decline.TournamentPlatform,
			TournamentSlug:      decline.TournamentSlug,
			DeliveryMethod:      decline.DeliveryMethod,
			DeliveryRef:         decline.DeliveryRef,
			Side:                decline.Side,
			DeclinerPlatform:    decline.DeclinerPlatform,
			DeclinerPlatformID:  decline.DeclinerPlatformID,
			DeclinerNickname:    decline.DeclinerNickname,
			ReceivedAt:          decline.ReceivedAt,
			IsDebug:             decline.ParticipantId <= 0,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].ReceivedAt.After(list[j].ReceivedAt)
	})
	return list, len(list)
}

func (s *DeclineService) notify() {
	s.mu.Lock()
	count := len(s.declines)
	callback := s.onChange
	s.mu.Unlock()
	if callback != nil {
		callback(count)
	}
}

func participantKey(id int) string {
	return fmt.Sprintf("participant:%d", id)
}

func debugDeclineKey(token string) string {
	return "debug:" + token
}

func randomDeclineToken() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}
