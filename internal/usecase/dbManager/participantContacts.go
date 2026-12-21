package dbManager

import (
	"context"
	"strings"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	usecaseDB "github.com/dreamervulpi/tourney-helper/internal/usecase/db"
)

var messengerPlatforms = map[string]struct{}{
	"discord":  {},
	"telegram": {},
}

var tournamentPlatforms = map[string]struct{}{
	"startgg":   {},
	"challonge": {},
}

func contactPlatformKey(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(".", "", "-", "", "_", "", " ", "")
	return replacer.Replace(normalized)
}

func isParticipantGroupPlatform(value string) bool {
	key := contactPlatformKey(value)
	if _, ok := messengerPlatforms[key]; ok {
		return true
	}
	if _, ok := tournamentPlatforms[key]; ok {
		return true
	}
	return false
}

func desiredParticipantContacts(p entitySender.Participant) []entitySender.ParticipantContact {
	contacts := make(map[string]entitySender.ParticipantContact)

	if strings.TrimSpace(p.MessengerName) != "" && strings.TrimSpace(p.MessengerLogin) != "" {
		contact := entitySender.ParticipantContact{
			Platform:    p.MessengerName,
			Login:       p.MessengerLogin,
			PlatformID:  p.MessengerID,
			ContactData: p.ContactData,
		}
		contacts[contactPlatformKey(contact.Platform)] = contact
	}
	if strings.TrimSpace(p.TournamentPlatformName) != "" && strings.TrimSpace(p.TournamentPlatformLogin) != "" {
		contact := entitySender.ParticipantContact{
			Platform:    p.TournamentPlatformName,
			Login:       p.TournamentPlatformLogin,
			PlatformID:  p.TournamentPlatformID,
			ContactData: p.ContactData,
		}
		contacts[contactPlatformKey(contact.Platform)] = contact
	}
	for _, contact := range p.Contacts {
		if strings.TrimSpace(contact.Platform) == "" || strings.TrimSpace(contact.Login) == "" {
			continue
		}
		contacts[contactPlatformKey(contact.Platform)] = contact
	}

	result := make([]entitySender.ParticipantContact, 0, len(contacts))
	for _, contact := range contacts {
		result = append(result, contact)
	}
	return result
}

func syncParticipantContacts(
	ctx context.Context,
	accountsUC *usecaseDB.ParticipantAccounts,
	participantId int,
	contacts []entitySender.ParticipantContact,
	replace bool,
	email string,
	phone string,
) error {
	desired := make(map[string]entitySender.ParticipantContact, len(contacts))
	for _, contact := range contacts {
		if !isParticipantGroupPlatform(contact.Platform) {
			continue
		}
		desired[contactPlatformKey(contact.Platform)] = contact
	}

	if replace {
		existing, err := accountsUC.GetParticipantAccountsByParticipantId(ctx, entityDB.ParticipantAccountsGetRequestById{
			ParticipantId: participantId,
		})
		if err != nil {
			return err
		}
		for _, account := range existing {
			platformKey := contactPlatformKey(account.PlatformName)
			shouldDelete := false
			if isParticipantGroupPlatform(account.PlatformName) {
				if _, ok := desired[platformKey]; !ok {
					shouldDelete = true
				}
			} else if platformKey == "email" && strings.TrimSpace(email) == "" {
				shouldDelete = true
			} else if platformKey == "phone" && strings.TrimSpace(phone) == "" {
				shouldDelete = true
			} else if platformKey == "toornament" {
				shouldDelete = true
			}
			if !shouldDelete {
				continue
			}
			if _, err := accountsUC.DeleteParticipantAccountByPlatform(ctx, entityDB.ParticipantAccountDeleteRequestByPlatform{
				ParticipantId: participantId,
				PlatformName:  account.PlatformName,
				PlatformId:    account.PlatformId,
			}); err != nil {
				return err
			}
		}
	}

	for _, contact := range desired {
		if _, err := accountsUC.AddParticipantAccount(ctx, entityDB.ParticipantAccountAddRequest{
			ParticipantId: participantId,
			PlatformName:  contact.Platform,
			PlatformId:    contact.PlatformID,
			ContactData:   contact.ContactData,
			PlatformLogin: contact.Login,
			IsFound:       true,
		}); err != nil {
			return err
		}
	}

	return nil
}
