package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sao/battle"
	"sao/battle/mobs"
	"sao/data"
	"sao/player"
	"sao/types"
	"sao/utils"
	"sao/world/party"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ChoiceCallback func(value string) (types.Message, func())

type LinkToken struct {
	PlayerUUID uuid.UUID
	ExpiresAt  time.Time
}

type World struct {
	Players        map[uuid.UUID]*player.Player
	Fights         map[uuid.UUID]*battle.Fight
	Parties        map[uuid.UUID]*party.Party
	Choices        map[string]ChoiceCallback
	LinkTokens     map[string]LinkToken
	MessageChannel chan types.OutbundMessage
}

func CreateWorld() World {
	return World{
		make(map[uuid.UUID]*player.Player),
		make(map[uuid.UUID]*battle.Fight),
		make(map[uuid.UUID]*party.Party),
		make(map[string]ChoiceCallback),
		make(map[string]LinkToken),
		make(chan types.OutbundMessage, 50),
	}
}

func (w *World) CreateLinkToken(pUuid uuid.UUID) string {
	code := strings.ToUpper(uuid.NewString()[:6])
	w.LinkTokens[code] = LinkToken{
		PlayerUUID: pUuid,
		ExpiresAt:  time.Now().Add(10 * time.Minute),
	}
	return code
}

func (w *World) RedeemLinkToken(code string, platform types.UserPlatform, uid string) (*player.Player, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	tok, ok := w.LinkTokens[code]
	if !ok {
		return nil, errors.New("nieprawidłowy kod linkowania")
	}
	delete(w.LinkTokens, code)

	if time.Now().After(tok.ExpiresAt) {
		return nil, errors.New("kod linkowania wygasł")
	}

	if existing := w.GetPlayerByPlatform(platform, uid); existing != nil {
		return nil, errors.New("to konto jest już powiązane z inną postacią")
	}

	pl, ok := w.Players[tok.PlayerUUID]
	if !ok {
		return nil, errors.New("nie znaleziono postaci")
	}

	switch platform {
	case types.PlatformDiscord:
		pl.Meta.Account.DiscordId = uid
	case types.PlatformTelegram:
		pl.Meta.Account.TelegramId = uid
	}
	pl.Meta.Account.LastPlatform = platform

	return pl, nil
}

func (w *World) PlayerFight(pUuid uuid.UUID, location *types.Location, threadId string, mobId string, mobCount int, platform types.UserPlatform) {
	playerObj := w.Players[pUuid]

	entityMap := make(battle.EntityMap)

	if playerObj.Meta.Party != nil {
		for _, member := range w.Parties[playerObj.Meta.Party.UUID].Players {
			mUuid := member.PlayerUuid

			entityMap[mUuid] = &battle.EntityEntry{Entity: w.Players[mUuid]}
		}
	} else {
		entityMap[pUuid] = &battle.EntityEntry{Entity: playerObj}
	}

	for range mobCount {
		entity := mobs.Spawn(mobId)

		entityMap[entity.GetUUID()] = &battle.EntityEntry{Entity: entity, Side: 1}
	}

	fight := battle.Fight{
		Entities:       entityMap,
		MessageChannel: w.MessageChannel,
		Location:       location,
		Meta:           &battle.FightMeta{ThreadId: threadId, Platform: platform},
	}

	fight.Init()

	fightUUID := w.RegisterFight(&fight)

	var mentionString strings.Builder

	for _, entity := range fight.Entities {
		if entity.Entity.GetFlags()&types.ENTITY_AUTO == 0 {
			mentionString.WriteString(fmt.Sprintf("%v, ", entity.Entity.(*player.Player).FormatMention(platform)))
		}
	}

	w.MessageChannel <- types.OutbundMessage{
		Platform: platform,
		Message: types.Message{
			Content: mentionString.String()[:len(mentionString.String())-2],
		},
		DM:        false,
		ChannelId: fight.GetChannelId(),
	}

	playerObj.Meta.FightInstance = &fightUUID

	go w.ListenForFight(fightUUID)
}

func rollGatherDrop(p *player.Player) string {
	if utils.RandomNumber(1, 100) > 30 {
		return ""
	}
	pool := []string{"Fragment Furii", "Fragment Furii", "Fragment Furii", "Esencja Ataku", "Rdzeń Obrony", "Rosa Wsparcia", "Odłamek Kontroli"}
	picked := utils.RandomElement(pool)
	item, ok := data.FindItemByName(picked)
	if !ok {
		return ""
	}
	copyItem := item
	copyItem.Count = 1
	p.Inventory.AddItem(&copyItem)
	return fmt.Sprintf("\n🔎 Znalazłeś przy okazji: **%s**!", copyItem.Name)
}

func (w *World) PlayerSearch(pUuid uuid.UUID, threadId string, platform types.UserPlatform) (*types.Message, func()) {
	player := w.Players[pUuid]
	location := player.Meta.Location

	if player.Meta.FightInstance != nil || location == nil || len(location.Enemies) == 0 {
		return nil, nil
	}

	gatherNote := rollGatherDrop(player)

	if len(location.Enemies) == 1 {
		enemy := location.Enemies[0]

		if enemy.MinNum == enemy.MaxNum {
			return &types.Message{Content: "Szukanie..." + gatherNote}, func() {
				w.PlayerFight(pUuid, location, threadId, enemy.Enemy, enemy.MinNum, platform)
			}
		}

		selectMenuUuid := uuid.New().String()
		options := make([]types.SelectOption, 0, enemy.MaxNum-enemy.MinNum+1)

		for i := enemy.MinNum; i <= enemy.MaxNum; i++ {
			val := strconv.Itoa(i)
			options = append(options, types.SelectOption{Label: val, Value: val})
		}

		w.Choices[selectMenuUuid] = func(choiceRaw string) (types.Message, func()) {
			choice, _ := strconv.Atoi(choiceRaw)

			return types.Message{Content: "Wybrano " + choiceRaw + " przeciwników!"}, func() {
				w.PlayerFight(pUuid, location, threadId, enemy.Enemy, choice, platform)
			}
		}

		return &types.Message{
			Content: strings.TrimSpace(gatherNote),
			Selects: []types.SelectMenu{{
				CustomId:    "chc/" + selectMenuUuid,
				Placeholder: "Wybierz ilość przeciwników",
				Options:     options,
				MaxValues:   1,
			}},
		}, nil
	}

	selectMenuUuid := uuid.New().String()
	options := make([]types.SelectOption, 0, len(location.Enemies))

	for idx, enemy := range location.Enemies {
		options = append(options, types.SelectOption{
			Label: enemy.Enemy,
			Value: strconv.Itoa(idx),
		})
	}

	w.Choices[selectMenuUuid] = func(choiceRaw string) (types.Message, func()) {
		choice, _ := strconv.Atoi(choiceRaw)
		enemy := location.Enemies[choice]

		if enemy.MinNum == enemy.MaxNum {
			return types.Message{Content: "Wybrano przeciwnika - " + mobs.Mobs[enemy.Enemy].Name}, func() {
				w.PlayerFight(pUuid, location, threadId, enemy.Enemy, enemy.MinNum, platform)
			}
		}

		selectMenuUuidDeep := uuid.New().String()
		enemyCount := enemy.MaxNum - enemy.MinNum
		options := make([]types.SelectOption, enemyCount+1)

		for i := range enemyCount + 1 {
			val := strconv.Itoa(i + enemy.MinNum)
			options[i] = types.SelectOption{
				Label: val,
				Value: val,
			}
		}

		w.Choices[selectMenuUuidDeep] = func(raw string) (types.Message, func()) {
			count, _ := strconv.Atoi(raw)

			return types.Message{Content: "Wybrano " + raw + " przeciwników!"}, func() {
				w.PlayerFight(pUuid, location, threadId, enemy.Enemy, count, platform)
			}
		}

		return types.Message{
			Content: "Wybierz ilość przeciwników!",
			Selects: []types.SelectMenu{{
				CustomId:    "chc/" + selectMenuUuidDeep,
				Placeholder: "Wybierz ilość przeciwników",
				Options:     options,
				MaxValues:   1,
			}},
		}, nil
	}

	return &types.Message{
		Selects: []types.SelectMenu{{
			CustomId:    "chc/" + selectMenuUuid,
			Placeholder: "Wybierz typ przeciwnika",
			Options:     options,
			MaxValues:   1,
		}},
	}, nil
}

func (w *World) RevivePlayer(p *player.Player) {
	p.Stats.HP = p.GetStat(types.STAT_HP)
	p.Stats.CurrentMana = p.GetStat(types.STAT_MANA)

	fmt.Printf("%s zostaje wskrzeszony...\n", p.GetName())
}

func (w *World) TickPlayer(p *player.Player) {
	if p.Meta.FightInstance != nil {
		return
	}

	if !data.WorldConfig.Hardcore && p.GetCurrentHP() <= 0 {
		w.RevivePlayer(p)

		return
	}

	if p.GetCurrentMana() < p.GetStat(types.STAT_MANA) {
		p.Stats.CurrentMana += 1
	}

	if p.GetCurrentHP() < p.GetStat(types.STAT_HP) {
		p.Heal(p.GetStat(types.STAT_HP) / 25)

		if p.Meta.WaitToHeal && p.GetCurrentHP() >= p.GetStat(types.STAT_HP) {
			p.Meta.WaitToHeal = false

			targetID := p.Meta.Account.DiscordId
			if p.Meta.Account.LastPlatform == types.PlatformTelegram {
				targetID = p.Meta.Account.TelegramId
			}

			if targetID != "" {
				w.MessageChannel <- types.OutbundMessage{
					Platform:  p.Meta.Account.LastPlatform,
					ChannelId: targetID,
					DM:        true,
					Message:   types.Message{Content: "Twoja postać ma już 100% HP, baw się dobrze!"},
				}
			}
		}
	}
}

func (w *World) StartClock() {
	counter := 0

	for range time.Tick(1 * time.Minute) {
		for _, player := range w.Players {
			w.TickPlayer(player)
		}

		counter++

		if counter >= 15 {
			counter = 0

			w.CreateBackup()
		}
	}
}

func (w *World) RegisterFight(fight *battle.Fight) uuid.UUID {
	uuid := uuid.New()

	w.Fights[uuid] = fight

	return uuid
}

func (w *World) ListenForFight(fightUuid uuid.UUID) {
	fight, ok := w.Fights[fightUuid]

	if !ok {
		return
	}

	go fight.Run()

	channelId := fight.GetChannelId()

	for {
		eventData, ok := <-fight.ExternalChannel

		if !ok {
			w.DeregisterFight(fightUuid)
			break
		}

		switch eventData.GetEvent() {
		case battle.MSG_FIGHT_END:

			if eventData.GetData().(bool) {
				turnLines := fight.DrainTurnLog()
				fields := make([]types.Field, 0, 1)
				if len(turnLines) > 0 {
					fields = append(fields, types.Field{Title: "Przebieg", Description: strings.Join(turnLines, "\n")})
				}
				w.MessageChannel <- types.OutbundMessage{
					Platform:       fight.Meta.Platform,
					UpdateKey:      fight.UpdateKey(),
					FinalizeUpdate: true,
					Message: types.Message{
						Embeds: []types.Embed{
							{
								Title:       "Koniec walki!",
								Description: "Wszyscy gracze uciekli z walki!",
								Fields:      fields,
								Footer:      "ID walki: " + fight.ShortID(),
							},
						},
					},
					ChannelId: channelId,
				}

				w.DeregisterFight(fightUuid)

				return
			}

			wonSideIDX := fight.SidesLeft()[0]
			wonEntities := fight.FromSide(wonSideIDX)

			allAuto := true

			for _, entity := range wonEntities {
				if entity.GetFlags()&types.ENTITY_AUTO != types.ENTITY_AUTO {
					allAuto = false
					break
				}
			}

			if allAuto {
				w.DeregisterFight(fightUuid)

				var wonSideText strings.Builder

				for _, entity := range wonEntities {
					wonSideText.WriteString(fmt.Sprintf("%v\n", entity.GetName()))
				}

				turnLines := fight.DrainTurnLog()
				fields := make([]types.Field, 0, 2)
				if len(turnLines) > 0 {
					fields = append(fields, types.Field{Title: "Ostatnia runda", Description: strings.Join(turnLines, "\n")})
				}
				fields = append(fields, types.Field{Title: "Stan walki", Description: fight.FormatStatusSummary()})

				w.MessageChannel <- types.OutbundMessage{
					Platform:       fight.Meta.Platform,
					ChannelId:      channelId,
					UpdateKey:      fight.UpdateKey(),
					FinalizeUpdate: true,
					Message: types.Message{
						Embeds: []types.Embed{
							{
								Title:       "Koniec walki!",
								Description: fmt.Sprintf("%s", "Wygrali:\n"+wonSideText.String()[:len(wonSideText.String())-1]),
								Fields:      fields,
								Footer:      "ID walki: " + fight.ShortID(),
							},
						},
					},
				}

				break
			}

			enemies := make([]types.Entity, 0)

			xpMap := make(map[uuid.UUID]int)
			goldMap := make(map[uuid.UUID]int)

			for _, entity := range fight.Entities {
				if entity.Side == wonSideIDX {
					continue
				}

				enemies = append(enemies, entity.Entity)
			}

			overallXp := 0
			overallGold := 0
			droppedItems := make(map[string]int)
			unlockFloors := make([]string, 0)

			for _, entity := range fight.Entities {
				if entity.Side == wonSideIDX {
					continue
				}

				if mob, ok := entity.Entity.(*mobs.MobEntity); ok && mob.UnlocksFloor != "" {
					unlockFloors = append(unlockFloors, mob.UnlocksFloor)
				}

				lootList := entity.Entity.GetLoot()

				for _, loot := range lootList {
					switch loot.Type {
					case types.LOOT_EXP:
						overallXp += loot.Count
					case types.LOOT_GOLD:
						overallGold += loot.Count
					case types.LOOT_ITEM:
						if loot.ItemName != "" && (loot.Chance <= 0 || utils.RandomNumber(1, 100) <= loot.Chance) {
							count := max(1, loot.Count)
							droppedItems[loot.ItemName] += count
						}
					}
				}
			}

			var partyInfo *player.PartialParty

			for _, entity := range wonEntities {
				if entity.GetFlags()&types.ENTITY_AUTO != 0 {
					continue
				}

				partyInfo = entity.(*player.Player).Meta.Party
				break
			}

			newlyUnlocked := make([]string, 0)

			if partyInfo != nil {
				partyData := w.Parties[partyInfo.UUID]

				for _, member := range partyData.Players {
					player := w.Players[member.PlayerUuid]

					for _, floorName := range unlockFloors {
						if player.Meta.UnlockFloor(floorName) && !slices.Contains(newlyUnlocked, floorName) {
							newlyUnlocked = append(newlyUnlocked, floorName)
						}
					}

					gainedXP := overallXp / len(partyData.Players)
					player.AddEXP(gainedXP)
					if player.Meta.Fury != nil {
						player.Meta.Fury.AddXP(utils.PercentOf(gainedXP, 20))
					}

					if _, ok := xpMap[member.PlayerUuid]; !ok {
						xpMap[member.PlayerUuid] = overallXp / len(partyData.Players)
					} else {
						xpMap[member.PlayerUuid] += overallXp / len(partyData.Players)
					}

					player.AddGold(overallGold / len(partyData.Players))

					if _, ok := goldMap[member.PlayerUuid]; !ok {
						goldMap[member.PlayerUuid] = overallGold / len(partyData.Players)
					} else {
						goldMap[member.PlayerUuid] += overallGold / len(partyData.Players)
					}
				}
			} else {
				for _, entity := range wonEntities {
					entityUuid := entity.GetUUID()

					if entity.GetFlags()&types.ENTITY_AUTO != 0 {
						continue
					}

					player := w.Players[entityUuid]

					for _, floorName := range unlockFloors {
						if player.Meta.UnlockFloor(floorName) && !slices.Contains(newlyUnlocked, floorName) {
							newlyUnlocked = append(newlyUnlocked, floorName)
						}
					}

					player.AddEXP(overallXp)
					if player.Meta.Fury != nil {
						player.Meta.Fury.AddXP(utils.PercentOf(overallXp, 20))
					}

					if _, ok := xpMap[entityUuid]; !ok {
						xpMap[entityUuid] = overallXp
					} else {
						xpMap[entityUuid] += overallXp
					}

					player.AddGold(overallGold)

					if _, ok := goldMap[entityUuid]; !ok {
						goldMap[entityUuid] = overallGold
					} else {
						goldMap[entityUuid] += overallGold
					}
				}
			}

			wonSideText := ""

			for _, entity := range wonEntities {
				wonSideText += fmt.Sprintf("%v", entity.GetName())

				if entity.GetFlags()&types.ENTITY_AUTO == 0 {
					wonSideText += fmt.Sprintf(" (%v)", entity.(*player.Player).FormatMention(fight.Meta.Platform))
				}

				wonSideText += fmt.Sprintf(" (%v/%v HP)\n", entity.GetCurrentHP(), entity.GetStat(types.STAT_HP))
			}

			wonSideText = wonSideText[:len(wonSideText)-1]

			var lootSummaryText strings.Builder

			for _, entity := range wonEntities {
				if entity.GetFlags()&types.ENTITY_AUTO != 0 {
					continue
				}

				xpGotten, exists := xpMap[entity.GetUUID()]

				if !exists {
					xpGotten = 0
				}

				goldGotten, exists := goldMap[entity.GetUUID()]

				if !exists {
					goldGotten = 0
				}

				lootSummaryText.WriteString(fmt.Sprintf("%v - XP: %d, Złoto: %d\n", entity.GetName(), xpGotten, goldGotten))
			}

			for itemName, count := range droppedItems {
				baseItem, ok := data.FindItemByName(itemName)
				if !ok {
					continue
				}
				for _, entity := range wonEntities {
					if entity.GetFlags()&types.ENTITY_AUTO != 0 {
						continue
					}
					p := w.Players[entity.GetUUID()]
					if p != nil {
						copyItem := baseItem
						copyItem.Count = count
						p.Inventory.AddItem(&copyItem)
					}
				}
				lootSummaryText.WriteString(fmt.Sprintf("🎁 Zdobyto: **%s x%d**\n", itemName, count))
			}

			for _, floorName := range newlyUnlocked {
				lootSummaryText.WriteString(fmt.Sprintf("🔓 Odblokowano nowe piętro: **%s**!\n", floorName))
			}

			turnLines := fight.DrainTurnLog()
			endFields := make([]types.Field, 0, 2)
			if len(turnLines) > 0 {
				endFields = append(endFields, types.Field{Title: "Ostatnia runda", Description: strings.Join(turnLines, "\n")})
			}
			endFields = append(endFields, types.Field{Title: "Podsumowanie", Description: lootSummaryText.String()[:len(lootSummaryText.String())-1]})

			w.MessageChannel <- types.OutbundMessage{
				Platform:       fight.Meta.Platform,
				ChannelId:      channelId,
				UpdateKey:      fight.UpdateKey(),
				FinalizeUpdate: true,
				Message: types.Message{
					Embeds: []types.Embed{
						{
							Title:       "Koniec walki!",
							Description: fmt.Sprintf("%s", "Wygrali:\n"+wonSideText),
							Fields:      endFields,
							Footer:      "ID walki: " + fight.ShortID(),
						},
					},
				},
			}
		case battle.MSG_FIGHT_START:
			oneSide := fight.FromSide(0)
			otherSide := fight.FromSide(1)

			var oneSideText strings.Builder

			for _, entity := range oneSide {
				oneSideText.WriteString(fmt.Sprintf("%v", entity.GetName()))
				if entity.GetFlags()&types.ENTITY_AUTO == 0 {
					oneSideText.WriteString(fmt.Sprintf(" (%v)", entity.(*player.Player).FormatMention(fight.Meta.Platform)))
				}

				oneSideText.WriteString("\n")
			}

			var otherSideText strings.Builder

			for _, entity := range otherSide {
				otherSideText.WriteString(fmt.Sprintf("%v", entity.GetName()))

				if entity.GetFlags()&types.ENTITY_AUTO == 0 {
					otherSideText.WriteString(fmt.Sprintf(" (%v)", entity.(*player.Player).FormatMention(fight.Meta.Platform)))
				}

				otherSideText.WriteString("\n")
			}

			w.MessageChannel <- types.OutbundMessage{
				Platform:  fight.Meta.Platform,
				ChannelId: channelId,
				Message: types.Message{
					Content: "Walka się rozpoczyna!",
					Embeds: []types.Embed{
						{
							Title: "Walka",
							Fields: []types.Field{
								{
									Title:       "Po jednej!",
									Description: oneSideText.String()[:len(oneSideText.String())-1],
								},
								{
									Title:       "Po drugiej!",
									Description: otherSideText.String()[:len(otherSideText.String())-1],
								},
							},
						},
					},
				},
			}

		case battle.MSG_ACTION_NEEDED:
			entityUuid := eventData.GetData().(uuid.UUID)

			player := w.Players[entityUuid]

			canUseActionWhileCC := false

			for _, item := range player.Inventory.Items {
				for _, effect := range item.Effects {
					effectTrigger := effect.GetTrigger()

					if effectTrigger.Flags&types.FLAG_IGNORE_CC != 0 {
						canUseActionWhileCC = true
						break
					}
				}
			}

			if !canUseActionWhileCC {
				for _, skill := range player.Inventory.LevelSkills {
					effectTrigger := skill.Skill.GetUpgradableTrigger(skill.Upgrades)

					if effectTrigger.Flags&types.FLAG_IGNORE_CC != 0 {
						canUseActionWhileCC = true
						break
					}
				}
			}

			if player.GetEffectByType(types.EFFECT_TAUNTED) != nil {
				if !canUseActionWhileCC {
					effect := player.GetEffectByType(types.EFFECT_TAUNTED)

					fight.PlayerActions <- types.Action{
						Event:  types.ACTION_ATTACK,
						Source: player.GetUUID(),
						Target: effect.Meta.(uuid.UUID),
					}

					w.MessageChannel <- types.OutbundMessage{
						Platform:  fight.Meta.Platform,
						ChannelId: channelId,
						Message: types.Message{
							Content: fmt.Sprintf("%v jest zmuszony do ataku! Pomijamy turę!", player.FormatMention(fight.Meta.Platform)),
						},
					}

					continue
				}
			}

			targetUserID := player.Meta.Account.IDFor(fight.Meta.Platform)

			attackButton := types.Button{Label: "Atak",
				CustomID: fmt.Sprintf("f/attack/%s", targetUserID),
				Style:    types.ButtonPrimary,
				Disabled: !player.CanAttack(),
			}

			defendButton := types.Button{
				Label:    "Obrona",
				CustomID: fmt.Sprintf("f/defend/%s", targetUserID),
				Style:    types.ButtonPrimary,
				Disabled: !player.CanDefend(),
			}

			filteredSkillsCount := 0

			for _, skill := range player.Inventory.LevelSkills {
				if player.CanUseSkill(skill.Skill) && skill.Skill.CanUse(player, fight) {
					filteredSkillsCount++
				}
			}
			for _, cs := range player.Inventory.CustomSkills {
				if player.CanUseSkill(cs.Skill) {
					filteredSkillsCount++
				}
			}
			if player.Meta.Fury != nil {
				for _, fs := range player.Meta.Fury.GetSkills() {
					if fs.GetTrigger().Type == types.TRIGGER_ACTIVE && player.CanUseSkill(fs) {
						filteredSkillsCount++
					}
				}
			}
			skillButton := types.Button{
				Label:    "Skill",
				CustomID: fmt.Sprintf("f/skill/%s", targetUserID),
				Style:    types.ButtonPrimary,
				Disabled: filteredSkillsCount == 0,
			}

			filteredItemsCount := 0

			for _, item := range player.Inventory.Items {
				if item.Consume && item.Count > 0 && !item.Hidden {
					filteredItemsCount++
				}
			}
			itemButton := types.Button{
				Label:    "Przedmiot",
				CustomID: fmt.Sprintf("f/item/%s", targetUserID),
				Style:    types.ButtonPrimary,
				Disabled: filteredItemsCount == 0,
			}

			escapeButton := types.Button{
				Label:    "Ucieczka",
				CustomID: fmt.Sprintf("f/escape/%s", targetUserID),
				Style:    types.ButtonDanger,
			}

			turnLines := fight.DrainTurnLog()
			turnFields := make([]types.Field, 0, 2)
			if len(turnLines) > 0 {
				turnFields = append(turnFields, types.Field{Title: "Przebieg", Description: strings.Join(turnLines, "\n")})
			}
			turnFields = append(turnFields, types.Field{Title: "Stan walki", Description: fight.FormatStatusSummary()})

			w.MessageChannel <- types.OutbundMessage{
				Platform:  fight.Meta.Platform,
				UpdateKey: fight.UpdateKey(),
				Message: types.Message{
					Embeds: []types.Embed{{
						Title:       "Czas na turę!",
						Description: fmt.Sprintf("Kolej %s!", player.FormatMention(fight.Meta.Platform)),
						Author:      player.Name,
						Fields:      turnFields,
						Footer:      "ID walki: " + fight.ShortID(),
					}},
					Buttons: []types.Button{attackButton, defendButton, skillButton, itemButton, escapeButton},
				},
				ChannelId: channelId,
			}

		case battle.MSG_SUMMON_EXPIRED:
			entityUuid := eventData.GetData().(uuid.UUID)

			temp := fight.Entities[entityUuid].Entity

			delete(fight.Entities, entityUuid)

			w.MessageChannel <- types.OutbundMessage{
				Platform:  fight.Meta.Platform,
				ChannelId: channelId,
				Message: types.Message{
					Embeds: []types.Embed{
						{
							Title:       "Przyzwany stwór uciekł!",
							Description: fmt.Sprintf("%s uciekł z pola walki!", temp.GetName()),
						},
					},
				},
			}

		case battle.MSG_SUMMON_DIED:
			entityUuid := eventData.GetData().(uuid.UUID)

			temp := fight.Entities[entityUuid].Entity

			delete(fight.Entities, entityUuid)

			w.MessageChannel <- types.OutbundMessage{
				Platform:  fight.Meta.Platform,
				ChannelId: channelId,
				Message: types.Message{
					Embeds: []types.Embed{
						{
							Title:       "Przyzwany stwór umarł!",
							Description: fmt.Sprintf("Niech Jack ma %s w opiece!", temp.GetName()),
						},
					},
				},
			}

		case battle.MSG_ENTITY_DIED:
			entityUuid := eventData.GetData().(uuid.UUID)

			temp := fight.Entities[entityUuid].Entity

			w.MessageChannel <- types.OutbundMessage{
				Platform:  fight.Meta.Platform,
				ChannelId: channelId,
				Message: types.Message{
					Embeds: []types.Embed{
						types.Embed{
							Title:       "Ktoś pożegnał się z życiem...",
							Description: fmt.Sprintf("Niech Jack ma %s w opiece!", temp.GetName()),
						},
					},
				},
			}

		default:
			panic("Unhandled event")
		}

		if len(fight.ExternalChannel) == 0 && fight.IsFinished() {
			w.DeregisterFight(fightUuid)
			break
		}
	}
}

func (w *World) DeregisterFight(uuid uuid.UUID) {
	tmp := w.Fights[uuid]

	for _, entity := range tmp.Entities {
		if entity.Entity.GetFlags()&types.ENTITY_AUTO == 0 {
			entity.Entity.(*player.Player).Meta.FightInstance = nil
		}
	}

	delete(w.Fights, uuid)
}

func (w *World) GetPlayer(uid string) *player.Player {
	return w.GetPlayerByPlatform(types.PlatformDiscord, uid)
}

func (w *World) GetPlayerByPlatform(platform types.UserPlatform, uid string) *player.Player {
	for _, pl := range w.Players {
		switch platform {
		case types.PlatformDiscord:
			if pl.Meta.Account.DiscordId == uid {
				return pl
			}
		case types.PlatformTelegram:
			if pl.Meta.Account.TelegramId == uid {
				return pl
			}
		}
	}

	return nil
}

func (w *World) Serialize() map[string]any {
	playerData := make(map[uuid.UUID]map[string]any)

	for _, player := range w.Players {
		playerData[player.GetUUID()] = player.Serialize()
	}

	partyData := make(map[uuid.UUID]map[string]any)

	for key, party := range w.Parties {
		partyData[key] = party.Serialize()
	}

	return map[string]any{
		"players": playerData,
		"parties": partyData,
	}
}

func (w *World) DumpBackup() []byte {
	jsonFile, err := json.Marshal(w.Serialize())

	if err != nil {
		panic(err)
	}

	return jsonFile
}

func (w *World) CreateBackup() []byte {
	_, err := os.Stat(data.Config.BackupLocation)

	if os.IsNotExist(err) {
		os.Mkdir(data.Config.BackupLocation, os.ModePerm)
	}

	newBackupPath := fmt.Sprintf("%s/%v.json", data.Config.BackupLocation, time.Now().Format("2006-01-02_15-04-05"))

	backupFile, err := os.Create(newBackupPath)

	if err != nil {
		panic(err)
	}

	defer backupFile.Close()

	rawData := w.DumpBackup()

	backupFile.Write(rawData)

	fmt.Printf("Backup zrobiony!")

	return rawData
}

func (w *World) LoadBackup() error {
	content, err := w.FindNewestBackup()

	if err != nil {
		return err
	}

	if len(content) == 0 {
		return nil
	}

	err = w.LoadBackupData(content)

	if err != nil {
		return err
	}

	return nil
}

func (w *World) FindNewestBackup() ([]byte, error) {
	_, err := os.Stat(data.Config.BackupLocation)

	if os.IsNotExist(err) {
		return []byte{}, nil
	}

	allBackups, err := os.ReadDir(data.Config.BackupLocation)

	if err != nil {
		return []byte{}, err
	}

	filteredBackups := make([]os.DirEntry, 0)

	for _, backup := range allBackups {
		if strings.HasSuffix(backup.Name(), "json") {
			filteredBackups = append(filteredBackups, backup)
		}
	}

	sort.Slice(filteredBackups, func(i, j int) bool {
		leftName := allBackups[i].Name()
		rightName := allBackups[j].Name()

		leftTime, err := time.Parse("2006-01-02_15-04-05", leftName[:len(leftName)-5])

		if err != nil {
			panic(err)
		}

		rightTime, err := time.Parse("2006-01-02_15-04-05", rightName[:len(rightName)-5])

		if err != nil {
			panic(err)
		}

		return leftTime.After(rightTime)
	})

	if len(filteredBackups) == 0 {
		fmt.Println("No backups found")

		return []byte{}, nil
	} else {
		fmt.Println("Loading backup", filteredBackups[0].Name())
	}

	backupContent, err := os.ReadFile("./" + data.Config.BackupLocation + "/" + filteredBackups[0].Name())

	if err != nil {
		return []byte{}, err
	}

	return backupContent, nil
}

func (w *World) LoadBackupData(data []byte) error {
	backupData := make(map[string]any)

	err := json.Unmarshal(data, &backupData)

	if err != nil {
		return err
	}

	w.Players = make(map[uuid.UUID]*player.Player)

	for _, playerData := range backupData["players"].(map[string]any) {
		player := player.Deserialize(playerData.(map[string]any))

		w.Players[player.GetUUID()] = player
	}

	w.Parties = make(map[uuid.UUID]*party.Party)

	for key, partyData := range backupData["parties"].(map[string]any) {
		deserializedParty := party.Deserialize(partyData.(map[string]any))

		for _, member := range deserializedParty.Players {
			w.Players[member.PlayerUuid].Meta.Party = &player.PartialParty{
				UUID:         uuid.MustParse(key),
				Role:         member.Role,
				MembersCount: len(deserializedParty.Players),
			}
		}

		w.Parties[uuid.MustParse(key)] = deserializedParty
	}

	return nil
}

func (w *World) RegisterParty(party party.Party) {
	partyUuid := uuid.New()

	for _, member := range party.Players {
		w.Players[member.PlayerUuid].Meta.Party = &player.PartialParty{
			UUID: partyUuid, Role: member.Role, MembersCount: len(party.Players),
		}
	}

	w.Parties[partyUuid] = &party
}
