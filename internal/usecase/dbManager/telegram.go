package dbManager

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

const TelegramPlatformName = "Telegram"

type PlayerCard struct {
	ParticipantID int
	Nickname      string
	GameName      string
	GameID        string
	Rating        int
	TeamID        *int
	TeamTag       string
	TeamName      string
}

type TelegramRegistrationInput struct {
	TelegramUserID  int64
	TelegramLogin   string
	TelegramName    string
	LanguageCode    string
	Nickname        string
	GameName        string
	GameID          string
	TeamID          *int
	TournamentSlug  string
	TournamentTitle string
}

func GameNameVariants(game string) []string {
	lower := strings.ToLower(strings.TrimSpace(game))
	if lower == "" || lower == "-" || lower == "n/d" {
		return []string{"N/D"}
	}
	switch {
	case strings.Contains(lower, "tekken"):
		return []string{"Tekken8", "Tekken 8", "Tekken7", "Tekken 7", "tekken"}
	case strings.Contains(lower, "sf6"), strings.Contains(lower, "street"):
		return []string{"SF6", "Street Fighter 6", "sf6", "street fighter 6"}
	default:
		trimmed := strings.TrimSpace(game)
		if trimmed == "" {
			return []string{"N/D"}
		}
		return []string{trimmed}
	}
}

func NormalizeGameName(game string) string {
	return GameNameVariants(game)[0]
}

func ptrString(value string) *string {
	return &value
}

type statsGetter interface {
	GetParticipantStatsByGame(
		ctx context.Context,
		request entityDB.ParticipantStatGetRequestByGame,
	) (entityDB.ParticipantStatGetResponse, error)
}

func findStatsForGame(
	ctx context.Context,
	reader statsGetter,
	participantID int,
	game string,
) (*entityDB.ParticipantStatGetResponse, error) {
	for _, variant := range GameNameVariants(game) {
		stat, err := reader.GetParticipantStatsByGame(ctx, entityDB.ParticipantStatGetRequestByGame{
			ParticipantId: participantID,
			GameName:      variant,
		})
		if err == nil {
			return &stat, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, sql.ErrNoRows
}

func (db *Database) buildPlayerCard(ctx context.Context, participantID int, game string) (*PlayerCard, error) {
	participant, err := db.Participant.GetParticipantById(ctx, entityDB.ParticipantGetRequestById{Id: participantID})
	if err != nil {
		return nil, err
	}

	stat, err := findStatsForGame(ctx, db.Stats, participantID, game)
	if err != nil {
		return nil, err
	}

	card := &PlayerCard{
		ParticipantID: participantID,
		Nickname:      participant.Nickname,
		GameName:      stat.GameName,
		GameID:        stat.GameId,
		Rating:        stat.Rating,
		TeamID:        stat.TeamId,
	}

	if stat.TeamId != nil {
		if team, teamErr := db.Teams.GetTeamById(ctx, entityDB.TeamGetRequestById{Id: *stat.TeamId}); teamErr == nil {
			card.TeamTag = team.Tag
			card.TeamName = team.Name
		}
	}

	return card, nil
}

func (db *Database) FindTelegramLinkedPlayer(ctx context.Context, telegramUserID int64, game string) (*PlayerCard, error) {
	account, err := db.Accounts.GetParticipantAccountByPlatform(ctx, entityDB.ParticipantAccountGetRequestByPlatform{
		PlatformName: TelegramPlatformName,
		PlatformId:   strconv.FormatInt(telegramUserID, 10),
	})
	if err != nil {
		return nil, err
	}
	return db.buildPlayerCard(ctx, account.ParticipantId, game)
}

func (db *Database) FindPlayerByNickname(ctx context.Context, nickname string, game string) (*PlayerCard, error) {
	participant, err := db.Participant.GetParticipantByNicknameInsensitive(ctx, entityDB.ParticipantGetRequestByNickname{Nickname: nickname})
	if err != nil {
		return nil, err
	}
	return db.buildPlayerCard(ctx, participant.Id, game)
}

type accountLinkChecker interface {
	GetParticipantAccountByPlatform(
		context.Context,
		entityDB.ParticipantAccountGetRequestByPlatform,
	) (entityDB.ParticipantAccountGetResponse, error)
	GetParticipantAccountByParticipantAndPlatform(
		context.Context,
		int,
		string,
	) (entityDB.ParticipantAccountGetResponse, error)
}

func (db *Database) ensureTelegramNotLinked(ctx context.Context, accounts accountLinkChecker, telegramUserID int64, participantID int) error {
	userID := strconv.FormatInt(telegramUserID, 10)

	existing, err := accounts.GetParticipantAccountByPlatform(ctx, entityDB.ParticipantAccountGetRequestByPlatform{
		PlatformName: TelegramPlatformName,
		PlatformId:   userID,
	})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	} else if existing.ParticipantId != participantID {
		return fmt.Errorf("telegram account %d is already linked to participant %d", telegramUserID, existing.ParticipantId)
	}

	participantAccount, err := accounts.GetParticipantAccountByParticipantAndPlatform(ctx, participantID, TelegramPlatformName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if participantAccount.PlatformId != "" && participantAccount.PlatformId != userID {
		return fmt.Errorf("participant %d is already linked to another telegram account", participantID)
	}

	return nil
}

func (db *Database) LinkTelegramAccount(ctx context.Context, participantID int, input TelegramRegistrationInput) error {
	if err := db.ensureTelegramNotLinked(ctx, &db.Accounts, input.TelegramUserID, participantID); err != nil {
		return err
	}

	userID := strconv.FormatInt(input.TelegramUserID, 10)
	if err := db.Accounts.LinkParticipantAccount(ctx, entityDB.ParticipantAccountEditRequest{
		ParticipantId: participantID,
		PlatformName:  TelegramPlatformName,
		PlatformId:    userID,
		PlatformLogin: input.TelegramLogin,
		ContactData:   ptrString(userID),
		IsFound:       true,
	}); err != nil {
		return err
	}

	if locale := normalizeLocale(input.LanguageCode); locale != "" {
		if _, err := db.Participant.EditParticipantLocale(ctx, entityDB.ParticipantEditLocaleRequest{
			Id:     participantID,
			Locale: locale,
		}); err != nil {
			return err
		}
	}

	return nil
}

func normalizeLocale(languageCode string) string {
	switch strings.ToLower(strings.TrimSpace(languageCode)) {
	case "ru":
		return "ru"
	case "en":
		return "en"
	default:
		return ""
	}
}

func (db *Database) RegisterTelegramPlayer(ctx context.Context, input TelegramRegistrationInput) (*PlayerCard, error) {
	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("db | telegram registration: begin tx: %w", err)
	}
	defer tx.Rollback()

	participantTx := db.Participant.WithTx(tx)
	statsTx := db.Stats.WithTx(tx)
	accountsTx := db.Accounts.WithTx(tx)

	locale := normalizeLocale(input.LanguageCode)
	if locale == "" {
		locale = "N/D"
	}

	var participantID int
	participant, err := participantTx.GetParticipantByNicknameInsensitive(ctx, entityDB.ParticipantGetRequestByNickname{
		Nickname: input.Nickname,
	})
	switch {
	case err == nil:
		participantID = participant.Id
	case errors.Is(err, sql.ErrNoRows):
		created, addErr := participantTx.AddParticipant(ctx, entityDB.ParticipantAddRequest{
			Nickname: input.Nickname,
			Region:   "N/D",
			Locale:   locale,
		})
		if addErr != nil {
			return nil, fmt.Errorf("db | telegram registration: add participant: %w", addErr)
		}
		participantID = created.Id
	default:
		return nil, fmt.Errorf("db | telegram registration: find participant: %w", err)
	}

	existingStats, statsErr := findStatsForGame(ctx, statsTx, participantID, input.GameName)
	if statsErr != nil && !errors.Is(statsErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("db | telegram registration: find stats: %w", statsErr)
	}

	gameName := NormalizeGameName(input.GameName)
	rating := 0
	if existingStats != nil {
		gameName = existingStats.GameName
		rating = existingStats.Rating
	}

	if _, err := statsTx.EditParticipantStats(ctx, entityDB.ParticipantStatEditRequest{
		ParticipantId: participantID,
		GameName:      gameName,
		GameId:        input.GameID,
		Rating:        rating,
		TeamId:        input.TeamID,
	}); err != nil {
		return nil, fmt.Errorf("db | telegram registration: save stats: %w", err)
	}

	if err := db.ensureTelegramNotLinked(ctx, accountsTx, input.TelegramUserID, participantID); err != nil {
		return nil, err
	}

	userID := strconv.FormatInt(input.TelegramUserID, 10)
	if err := accountsTx.LinkParticipantAccount(ctx, entityDB.ParticipantAccountEditRequest{
		ParticipantId: participantID,
		PlatformName:  TelegramPlatformName,
		PlatformId:    userID,
		PlatformLogin: input.TelegramLogin,
		ContactData:   ptrString(userID),
		IsFound:       true,
	}); err != nil {
		return nil, fmt.Errorf("db | telegram registration: link account: %w", err)
	}

	if locale != "N/D" {
		if _, err := participantTx.EditParticipantLocale(ctx, entityDB.ParticipantEditLocaleRequest{
			Id:     participantID,
			Locale: locale,
		}); err != nil {
			return nil, fmt.Errorf("db | telegram registration: save locale: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("db | telegram registration: commit: %w", err)
	}

	return db.buildPlayerCard(ctx, participantID, input.GameName)
}

func (db *Database) UpdateTelegramLocale(ctx context.Context, telegramUserID int64, languageCode string) error {
	locale := normalizeLocale(languageCode)
	if locale == "" {
		return nil
	}

	account, err := db.Accounts.GetParticipantAccountByPlatform(ctx, entityDB.ParticipantAccountGetRequestByPlatform{
		PlatformName: TelegramPlatformName,
		PlatformId:   strconv.FormatInt(telegramUserID, 10),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if account.ParticipantId == 0 {
		return nil
	}

	_, err = db.Participant.EditParticipantLocale(ctx, entityDB.ParticipantEditLocaleRequest{
		Id:     account.ParticipantId,
		Locale: locale,
	})
	return err
}
