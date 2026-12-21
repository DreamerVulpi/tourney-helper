package application

import (
	"fmt"
	"sort"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

type sentSetDeclineKey struct {
	SetID       int64
	Platform    string
	DeliveryRef string
}

type sentSetDeclineOverlay struct {
	DeliveryMethod string
	TournamentSlug string
	State          *entityDB.SetState
	AtP1           *time.Time
	ActorP1        *entityDB.DeclineActor
	AtP2           *time.Time
	ActorP2        *entityDB.DeclineActor
}

func (a *App) GetSentSets() (entityDB.SentSetGetListResponse, error) {
	result, err := a.Db.SentSets.GetSentSets(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.SentSetGetListResponse{}, err
	}

	declines, err := a.Db.GetDeclinesAll(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.SentSetGetListResponse{}, err
	}
	debugDeclines, err := a.Db.GetDebugDeclinesAll(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.SentSetGetListResponse{}, err
	}

	result.List = mergeSentSetDeclines(result.List, declines, debugDeclines)
	return result, nil
}

func mergeSentSetDeclines(
	sets []entityDB.SentSet,
	declines []entityDB.ParticipationDecline,
	debugDeclines []entityDB.DebugParticipationDecline,
) []entityDB.SentSet {
	overlays := make(map[sentSetDeclineKey]*sentSetDeclineOverlay)
	for _, decline := range declines {
		key := sentSetDeclineKey{
			SetID:       decline.SetId,
			Platform:    decline.TournamentPlatform,
			DeliveryRef: decline.DeliveryRef,
		}
		overlay := ensureSentSetOverlay(overlays, key, decline.DeliveryMethod, decline.TournamentSlug, decline.SetState)
		at := decline.ReceivedAt
		actor := &entityDB.DeclineActor{
			Platform:   decline.DeclinerPlatform,
			PlatformID: decline.DeclinerPlatformID,
			Nickname:   decline.DeclinerNickname,
		}
		applySentSetDecline(overlay, decline.Side, &at, actor, true)
	}
	for _, decline := range debugDeclines {
		key := sentSetDeclineKey{
			SetID:       decline.SetId,
			Platform:    decline.TournamentPlatform,
			DeliveryRef: decline.DeliveryRef,
		}
		overlay := ensureSentSetOverlay(overlays, key, decline.DeliveryMethod, decline.TournamentSlug, decline.SetState)
		at := decline.ReceivedAt
		actor := &entityDB.DeclineActor{
			Platform:   decline.DeclinerPlatform,
			PlatformID: decline.DeclinerPlatformID,
			Nickname:   decline.DeclinerNickname,
		}
		applySentSetDecline(overlay, decline.Side, &at, actor, false)
	}

	existing := make(map[sentSetDeclineKey]struct{}, len(sets))
	merged := make([]entityDB.SentSet, 0, len(sets)+len(overlays))
	for _, set := range sets {
		key := sentSetDeclineKey{
			SetID:       set.SetId,
			Platform:    set.TournamentPlatform,
			DeliveryRef: set.DeliveryRef,
		}
		existing[key] = struct{}{}
		applySentSetOverlay(&set, overlays[key])
		merged = append(merged, set)
	}

	for key, overlay := range overlays {
		if _, ok := existing[key]; ok {
			continue
		}
		state := overlay.State
		if state == nil {
			state = entityDB.PointerSetState(entityDB.StatePending)
		}
		set := entityDB.SentSet{
			SetId:              key.SetID,
			TournamentPlatform: key.Platform,
			DeliveryMethod:     overlay.DeliveryMethod,
			DeliveryRef:        key.DeliveryRef,
			TournamentSlug:     overlay.TournamentSlug,
			State:              state,
			DeclinedAtP1:       overlay.AtP1,
			DeclineActorP1:     overlay.ActorP1,
			DeclinedAtP2:       overlay.AtP2,
			DeclineActorP2:     overlay.ActorP2,
		}
		merged = append(merged, set)
	}

	sort.Slice(merged, func(i, j int) bool {
		if merged[i].SetId != merged[j].SetId {
			return merged[i].SetId > merged[j].SetId
		}
		if merged[i].TournamentPlatform != merged[j].TournamentPlatform {
			return merged[i].TournamentPlatform < merged[j].TournamentPlatform
		}
		if merged[i].DeliveryMethod != merged[j].DeliveryMethod {
			return merged[i].DeliveryMethod < merged[j].DeliveryMethod
		}
		return merged[i].DeliveryRef < merged[j].DeliveryRef
	})

	return merged
}

func ensureSentSetOverlay(
	overlays map[sentSetDeclineKey]*sentSetDeclineOverlay,
	key sentSetDeclineKey,
	deliveryMethod string,
	tournamentSlug string,
	setState *int,
) *sentSetDeclineOverlay {
	overlay, ok := overlays[key]
	if !ok {
		overlay = &sentSetDeclineOverlay{}
		overlays[key] = overlay
	}
	if overlay.DeliveryMethod == "" {
		overlay.DeliveryMethod = deliveryMethod
	}
	if overlay.TournamentSlug == "" {
		overlay.TournamentSlug = tournamentSlug
	}
	if overlay.State == nil && setState != nil {
		state := entityDB.ConvertToSetState(*setState)
		overlay.State = &state
	}
	return overlay
}

func applySentSetDecline(
	overlay *sentSetDeclineOverlay,
	side int,
	at *time.Time,
	actor *entityDB.DeclineActor,
	overwrite bool,
) {
	if overlay == nil || at == nil {
		return
	}
	switch side {
	case 1:
		if overlay.AtP1 != nil && (!overwrite || !at.After(*overlay.AtP1)) {
			return
		}
		overlay.AtP1 = at
		overlay.ActorP1 = actor
	case 2:
		if overlay.AtP2 != nil && (!overwrite || !at.After(*overlay.AtP2)) {
			return
		}
		overlay.AtP2 = at
		overlay.ActorP2 = actor
	}
}

func applySentSetOverlay(set *entityDB.SentSet, overlay *sentSetDeclineOverlay) {
	if set == nil || overlay == nil {
		return
	}
	if overlay.AtP1 != nil {
		set.DeclinedAtP1 = overlay.AtP1
	}
	if overlay.ActorP1 != nil {
		set.DeclineActorP1 = overlay.ActorP1
	}
	if overlay.AtP2 != nil {
		set.DeclinedAtP2 = overlay.AtP2
	}
	if overlay.ActorP2 != nil {
		set.DeclineActorP2 = overlay.ActorP2
	}
}

func (a *App) DeleteSentSetByKey(request entityDB.SentSetDeleteByKeyRequest) (entityDB.SentSetDeleteResponse, error) {
	var deleted int64
	sentErr := error(nil)
	if _, err := a.Db.SentSets.DeleteSentSetByKey(a.ctx, request); err != nil {
		sentErr = err
	} else {
		deleted++
	}

	if count, err := a.Db.DeleteDeclinesBySetKey(a.ctx, request.SetId, request.TournamentPlatform, request.DeliveryRef); err != nil {
		logger.Log(entityLogger.Error, err.Error())
	} else {
		deleted += count
	}
	if count, err := a.Db.DeleteDebugDeclinesBySetKey(a.ctx, request.SetId, request.TournamentPlatform, request.DeliveryRef); err != nil {
		logger.Log(entityLogger.Error, err.Error())
	} else {
		deleted += count
	}

	if deleted == 0 {
		if sentErr != nil {
			return entityDB.SentSetDeleteResponse{}, sentErr
		}
		return entityDB.SentSetDeleteResponse{}, fmt.Errorf("sentset doesn't exist")
	}
	return entityDB.SentSetDeleteResponse{}, nil
}
