package discord

import (
	"fmt"
	"sao/data"
	"sao/player"
	"sao/types"
	"sao/world/party"
	"strconv"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/google/uuid"
)

func ModalSubmitHandler(event *events.ModalSubmitInteractionCreate) {
	if !strings.HasPrefix(event.Data.CustomID, "shop/buy/") {
		return
	}

	segments := strings.Split(event.Data.CustomID, "/")
	if len(segments) < 4 {
		return
	}

	storeID, err := uuid.Parse(segments[2])
	if err != nil {
		return
	}
	store, ok := data.Shops[storeID]
	if !ok {
		return
	}

	itemIdx, err := strconv.Atoi(segments[3])
	if err != nil || itemIdx < 0 || itemIdx >= len(store.Stock) {
		return
	}

	var rawAmount string
	for comp := range event.Data.AllComponents() {
		if input, ok := comp.(discord.TextInputComponent); ok && input.CustomID == "shop/buy/amount" {
			rawAmount = input.Value
			break
		}
	}

	amount, err := strconv.Atoi(strings.TrimSpace(rawAmount))
	if err != nil || amount <= 0 {
		_ = event.CreateMessage(discord.NewMessageCreate().WithContent("Nieprawidłowa ilość"))
		return
	}

	stockItem := store.Stock[itemIdx]
	player := World.GetPlayer(event.User().ID.String())
	if player == nil {
		_ = event.CreateMessage(noCharMessage)
		return
	}

	totalCost := stockItem.Count * amount
	if player.Inventory.Gold < totalCost {
		_ = event.CreateMessage(discord.NewMessageCreate().WithContent("Za mało pieniędzy"))
		return
	}

	player.Inventory.Gold -= totalCost

	for range amount {
		item := data.Items[stockItem.Item]
		item.Count = 1
		player.Inventory.AddItem(&item)
	}

	_ = event.CreateMessage(discord.NewMessageCreate().WithContent("Zakupiono"))
}

func HandleChoice(event *events.ComponentInteractionCreate, id string) {
	value, exists := World.Choices[id]
	if !exists {
		return
	}

	selected := strings.Join(event.StringSelectMenuInteractionData().Values, ",")
	msg, after := value(selected)
	delete(World.Choices, id)

	_ = event.UpdateMessage(RenderMessageUpdate(msg))

	if after != nil {
		go after()
	}
}

func HandleSkillUpgrade(event *events.ComponentInteractionCreate) {
	data := strings.Split(event.ComponentInteraction.Data.CustomID(), "|")

	lvl := 0

	fmt.Sscanf(data[1], "%d", &lvl)

	upgrade := 0

	fmt.Sscanf(data[2], "%d", &upgrade)

	err := World.GetPlayer(event.User().ID.String()).UpgradeSkill(lvl, upgrade)

	if err == nil {
		event.UpdateMessage(
			discord.
				NewMessageUpdate().
				WithContent("Odblokowano ulepszenie").
				ClearComponents().
				ClearEmbeds(),
		)

		return
	}

	msgContent := ""

	switch err.Error() {
	case "INVALID_UPGRADE":
		msgContent = "Nie prawidłowe ulepszenie"
	case "SKILL_NOT_FOUND":
		msgContent = "Nie znaleziono umiejętności"
	case "UPGRADE_ALREADY_UNLOCKED":
		msgContent = "Ulepszenie zostało już odblokowane"
	case "NO_ACTIONS_AVAILABLE":
		msgContent = "Wszystkie akcje zostały już wykorzystane"
	}

	event.CreateMessage(discord.MessageCreate{Content: msgContent})
	return
}

func HandleSkillUnlock(event *events.ComponentInteractionCreate) {
	data := strings.Split(event.ComponentInteraction.Data.CustomID(), "|")

	pathParsed, err := strconv.Atoi(data[1])

	if err != nil {
		event.CreateMessage(discord.MessageCreate{Content: "Nieznany błąd (odblokowanie umiejętności)"})
		return
	}

	path := types.SkillPath(pathParsed)

	lvl := 0

	fmt.Sscanf(data[2], "%d", &lvl)

	pl := World.GetPlayer(event.User().ID.String())

	choice := 0
	fmt.Sscanf(data[3], "%d", &choice)

	err = pl.UnlockSkill(path, lvl, choice)

	if err == nil {
		event.UpdateMessage(discord.
			NewMessageUpdate().
			WithContent("Odblokowano umiejętność").
			ClearComponents().
			ClearEmbeds(),
		)

		return
	}

	msgContent := ""

	switch err.Error() {
	case "PLAYER_LVL_TOO_LOW":
		msgContent = "Nie masz wystarczającego poziomu"
	case "SKILL_ALREADY_UNLOCKED":
		msgContent = "Umiejętność jest już odblokowana"
	case "SKILL_NOT_FOUND":
		msgContent = "Nie znaleziono umiejętności"
	case "INVALID_CHOICE":
		msgContent = "Nie znaleziono umiejętności"
	case "NO_ACTIONS_AVAILABLE":
		msgContent = "Wszystkie akcje zostały już wykorzystane"
	}

	event.CreateMessage(discord.NewMessageCreate().WithContent(msgContent))
	return
}

func ComponentHandler(event *events.ComponentInteractionCreate) {
	customId := event.ComponentInteraction.Data.CustomID()

	if customId == "utils|wait" {
		event.CreateMessage(
			MessageContent("Wyślę ci prywatną wiadomość gdy twoja postać będzie miała 100% HP", true),
		)

		World.GetPlayer(event.User().ID.String()).Meta.WaitToHeal = true

		return
	}

	if after, ok := strings.CutPrefix(customId, "chc/"); ok {
		HandleChoice(event, after)
		return
	}

	if strings.HasPrefix(customId, "craft/") {
		pl := World.GetPlayer(event.User().ID.String())
		if pl == nil {
			return
		}
		if msg, ok := World.HandleCraftAction(pl, customId); ok {
			_ = event.UpdateMessage(RenderMessageUpdate(msg))
		}
		return
	}

	if strings.HasPrefix(customId, "fury/") {
		pl := World.GetPlayer(event.User().ID.String())
		if pl == nil {
			return
		}
		if msg, ok := World.HandleFuryAction(pl, customId); ok {
			_ = event.UpdateMessage(RenderMessageUpdate(msg))
		}
		return
	}

	if strings.HasPrefix(customId, "sup") {
		HandleSkillUpgrade(event)
		return
	}

	if strings.HasPrefix(customId, "su") {
		HandleSkillUnlock(event)
		return
	}

	if strings.HasPrefix(customId, "party") {
		if strings.HasPrefix(customId, "party/res") {
			pl := World.GetPlayer(event.User().ID.String())
			partyUuid := uuid.MustParse(strings.Split(customId, "|")[1])

			if pl.Meta.Party != nil {
				event.CreateMessage(alreadyInParty)
				return
			}

			World.Parties[partyUuid].Players = append(World.Parties[partyUuid].Players, &party.PartyEntry{
				PlayerUuid: pl.GetUUID(),
				Role:       party.None,
			})

			for _, player := range World.Parties[partyUuid].Players {
				World.Players[player.PlayerUuid].Meta.Party.MembersCount = len(World.Parties[partyUuid].Players)
			}

			pl.Meta.Party = &player.PartialParty{
				UUID:         partyUuid,
				Role:         party.None,
				MembersCount: len(World.Parties[partyUuid].Players),
			}

			event.CreateMessage(MessageContent("Dołączono do party", true))
			return
		}

		if customId == "party/rej" {
			event.UpdateMessage(discord.
				NewMessageUpdate().
				ClearComponents().
				WithContent("Odrzucono zaproszenie"),
			)
		}
	}

	if strings.HasPrefix(customId, "f") {
		action := strings.Split(customId, "/")[1]
		userIdTurn := strings.Split(customId, "/")[2]

		player := World.GetPlayer(event.User().ID.String())

		if player == nil {
			event.CreateMessage(noCharMessage)
			return
		}

		if player.Meta.FightInstance == nil {
			event.CreateMessage(fightNotYoursMessage)
			return
		}

		fight, ok := World.Fights[*player.Meta.FightInstance]

		if !ok {
			event.CreateMessage(MessageContent("Walka nie istnieje...", true))
		}

		if fight.IsFinished() {
			event.CreateMessage(fightAlreadyEndedMessage)
			return
		}

		if player.Meta.Account.DiscordId != userIdTurn {
			event.CreateMessage(notYourTurnMessage)
			return
		}

		switch action {
		case "attack":
			playerEnemies := fight.GetEnemiesFor(player.GetUUID())

			if len(playerEnemies) == 0 {
				event.CreateMessage(MessageContent("Brak przeciwników", true))
				return
			}

			if len(playerEnemies) == 1 {
				fight.PlayerActions <- types.Action{
					Event:  types.ACTION_ATTACK,
					Source: player.GetUUID(),
					Target: playerEnemies[0].GetUUID(),
				}

				event.CreateMessage(MessageContent("Zaatakowano", true))
				return
			}

			selectMenuUuid := uuid.New().String()

			options := make([]discord.StringSelectMenuOption, 0)

			for _, enemy := range playerEnemies {
				options = append(options, discord.NewStringSelectMenuOption(enemy.GetName(), enemy.GetUUID().String()))
			}

			World.Choices[selectMenuUuid] = func(selectedRaw string) (types.Message, func()) {
				targetUUID := uuid.MustParse(strings.Split(selectedRaw, ",")[0])

				return types.Message{Content: "Zaatakowano!"}, func() {
					fight.PlayerActions <- types.Action{
						Event:  types.ACTION_ATTACK,
						Source: player.GetUUID(),
						Target: targetUUID,
					}
				}
			}

			selectMenu := discord.NewStringSelectMenu("chc/"+selectMenuUuid, "Wybierz wrogów").AddOptions(options...).WithMaxValues(1)

			event.UpdateMessage(discord.
				NewMessageUpdate().
				WithContent("Wybierz cel").
				ClearEmbeds().
				ClearComponents().
				AddActionRow(selectMenu),
			)

			return
		case "defend":
			event.UpdateMessage(messageUpdateClearComponents)

			fight.PlayerActions <- types.Action{Event: types.ACTION_DEFEND, Source: player.GetUUID()}

			event.Acknowledge()
			return
		case "skill":
			options := make([]discord.StringSelectMenuOption, 0)

			for _, skill := range player.Inventory.LevelSkills {
				if player.CanUseSkill(skill.Skill) {
					if !skill.Skill.CanUse(player, fight) {
						continue
					}
					options = append(options, discord.NewStringSelectMenuOption(skill.Skill.GetName(), fmt.Sprintf("l|%d", skill.Skill.GetLevel())))
				}
			}

			for _, cs := range player.Inventory.CustomSkills {
				if player.CanUseSkill(cs.Skill) {
					options = append(options, discord.NewStringSelectMenuOption("✨ "+cs.Skill.GetName(), "c|"+cs.Skill.UUID.String()))
				}
			}
			if player.Meta.Fury != nil {
				for _, fs := range player.Meta.Fury.GetSkills() {
					if fs.GetTrigger().Type == types.TRIGGER_ACTIVE && player.CanUseSkill(fs) {
						options = append(options, discord.NewStringSelectMenuOption("🔥 "+fs.GetName(), "c|"+fs.GetUUID().String()))
					}
				}
			}

			selectMenuUuid := uuid.New().String()

			World.Choices[selectMenuUuid] = func(selected string) (types.Message, func()) {
				parts := strings.Split(selected, "|")
				isForLevel := parts[0] == "l"
				var lvl int
				var customUUID uuid.UUID
				var skillTrigger types.Trigger

				if isForLevel {
					value, err := strconv.Atoi(parts[1])
					if err != nil {
						return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
					}
					skillObj, skillExists := player.Inventory.LevelSkills[value]
					if !skillExists {
						return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
					}
					lvl = value
					skillTrigger = skillObj.Skill.GetUpgradableTrigger(skillObj.Upgrades)
				} else {
					parsedID, err := uuid.Parse(parts[1])
					if err != nil {
						return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
					}
					cs, exists := player.Inventory.CustomSkills[parsedID]
					if !exists {
						return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
					}
					customUUID = parsedID
					skillTrigger = cs.Skill.GetTrigger()
				}

				if skillTrigger.Target == nil || skillTrigger.Target.Target == types.TARGET_SELF {
					skipTurn := skillTrigger.Flags&types.FLAG_INSTANT_SKILL == 0

					return types.Message{Content: "Użyto umiejętności!"}, func() {
						fight.PlayerActions <- types.Action{
							Event:       types.ACTION_SKILL,
							Source:      player.GetUUID(),
							ConsumeTurn: &skipTurn,
							Meta:        types.ActionSkillMeta{IsForLevel: isForLevel, Lvl: lvl, SkillUuid: customUUID},
						}
					}
				}

				var targets []types.Entity
				placeholder := "Wybierz cele"
				emptyMsg := "Brak celów"
				setSelfTarget := false

				switch skillTrigger.Target.Target {
				case types.TARGET_ENEMY:
					targets = fight.GetEnemiesFor(player.GetUUID())
					placeholder = "Wybierz wrogów"
					emptyMsg = "Brak przeciwników"
					setSelfTarget = true
				case types.TARGET_ALLY:
					targets = fight.GetAlliesFor(player.GetUUID())
					placeholder = "Wybierz sojuszników"
					emptyMsg = "Brak sojuszników"
					setSelfTarget = true
				default:
					if skillTrigger.Target.Target&types.TARGET_SELF != 0 {
						targets = append(targets, player)
					}
					if skillTrigger.Target.Target&types.TARGET_ENEMY != 0 {
						targets = append(targets, fight.GetEnemiesFor(player.GetUUID())...)
					}
					if skillTrigger.Target.Target&types.TARGET_ALLY != 0 {
						targets = append(targets, fight.GetAlliesFor(player.GetUUID())...)
					}
				}

				if len(targets) == 0 {
					return types.Message{Content: emptyMsg}, nil
				}

				selectMenuUuidDeep := uuid.New().String()
				selectOpts := make([]types.SelectOption, 0, len(targets))
				for _, target := range targets {
					selectOpts = append(selectOpts, types.SelectOption{
						Label: target.GetName(),
						Value: target.GetUUID().String(),
					})
				}

				World.Choices[selectMenuUuidDeep] = func(selectedTargets string) (types.Message, func()) {
					rawList := strings.Split(selectedTargets, ",")
					parsedUuids := make([]uuid.UUID, len(rawList))
					for idx, rawUuid := range rawList {
						parsedUuids[idx] = uuid.MustParse(rawUuid)
					}

					skipTurn := skillTrigger.Flags&types.FLAG_INSTANT_SKILL == 0
					action := types.Action{
						Event:       types.ACTION_SKILL,
						Source:      player.GetUUID(),
						ConsumeTurn: &skipTurn,
						Meta:        types.ActionSkillMeta{IsForLevel: isForLevel, Lvl: lvl, SkillUuid: customUUID, Targets: parsedUuids},
					}
					if setSelfTarget {
						action.Target = player.GetUUID()
					}

					return types.Message{Content: "Użyto umiejętności!"}, func() {
						fight.PlayerActions <- action
					}
				}

				maxTargets := skillTrigger.Target.MaxTargets
				if maxTargets < 0 {
					maxTargets = len(selectOpts)
				}

				return types.Message{
					Selects: []types.SelectMenu{{
						CustomId:    "chc/" + selectMenuUuidDeep,
						Placeholder: placeholder,
						Options:     selectOpts,
						MaxValues:   maxTargets,
					}},
				}, nil
			}

			event.UpdateMessage(discord.
				NewMessageUpdate().
				ClearComponents().
				AddActionRow(discord.
					NewStringSelectMenu("chc/"+selectMenuUuid, "Wybierz umiejętność").
					WithMaxValues(1).
					AddOptions(options...),
				),
			)
		case "item":
			options := make([]discord.StringSelectMenuOption, 0)

			for _, item := range player.Inventory.Items {
				if item.Hidden {
					continue
				}

				if !item.Consume && item.Count <= 0 {
					continue
				}

				options = append(options, discord.NewStringSelectMenuOption(item.Name, item.UUID.String()))
			}

			event.UpdateMessage(
				discord.
					NewMessageUpdate().
					ClearComponents().
					AddActionRow(
						discord.
							NewStringSelectMenu(
								"f/item/usage",
								"Wybierz przedmiot",
							).
							WithMaxValues(1).
							AddOptions(options...),
					),
			)
		case "item/usage":
			rawItemUuid := event.ComponentInteraction.StringSelectMenuInteractionData().Values[0]

			itemUuid := uuid.MustParse(rawItemUuid)

			for _, item := range player.Inventory.Items {
				if item.UUID == itemUuid {
					if item.Consume {
						fight.PlayerActions <- types.Action{
							Event:  types.ACTION_ITEM,
							Source: player.GetUUID(),
							Meta:   types.ActionItemMeta{Item: item.UUID, Targets: []uuid.UUID{}},
						}

						event.CreateMessage(discord.
							NewMessageCreate().
							WithContent("Użyto przedmiotu").
							WithEphemeral(true),
						)

						return
					}

					event.CreateMessage(discord.
						NewMessageCreate().
						WithContent("Nie można użyć tego przedmiotu").
						WithEphemeral(true),
					)

					return
				}
			}
		case "escape":
			event.UpdateMessage(messageUpdateClearComponents)

			fight.PlayerActions <- types.Action{
				Event:  types.ACTION_RUN,
				Source: player.GetUUID(),
				Target: player.GetUUID(),
			}
		}
	}

	if strings.HasPrefix(customId, "shop") {
		segments := strings.Split(customId, "/")

		switch segments[1] {
		case "show":
			page, _ := strconv.Atoi(segments[2])
			pageStart := (page - 1) * 5
			pageEnd := page * 5
			store := data.Shops[uuid.MustParse(segments[3])]

			message := discord.NewMessageCreate()

			embed := discord.NewEmbed()

			embed = embed.WithTitle("Sklep: " + store.Name)

			var pageStock []*types.WithCount[uuid.UUID]

			if pageEnd > len(store.Stock) {
				pageStock = store.Stock[pageStart:]
			} else {
				pageStock = store.Stock[pageStart:pageEnd]
			}

			productButtons := make([]discord.InteractiveComponent, 0)

			for itemIdx, stock := range pageStock {
				itemName := data.Items[stock.Item].Name

				productButton := discord.NewPrimaryButton(itemName, "shop/buy/"+segments[3]+"/"+fmt.Sprint(itemIdx))

				embed = embed.AddField(itemName, fmt.Sprintf("Cena: %d", stock.Count), true)
				productButtons = append(productButtons, productButton)
			}

			embed = embed.WithFooterTextf("Strona %d/%d", page, (len(store.Stock)/5)+1)

			message = message.AddEmbeds(embed)
			message = message.AddActionRow(productButtons...)

			prevPageButton := discord.NewPrimaryButton("Poprzednia strona", "shop/show/"+fmt.Sprint(page-1)+"/"+segments[3])

			if page-1 < 1 {
				prevPageButton = prevPageButton.AsDisabled()
			}

			nextPageButton := discord.NewPrimaryButton("Następna strona", "shop/show/"+fmt.Sprint(page+1)+"/"+segments[3])

			if pageEnd-1 > len(store.Stock) {
				nextPageButton = nextPageButton.AsDisabled()
			}

			message = message.AddActionRow(prevPageButton, nextPageButton)

			if err := event.CreateMessage(message); err != nil {
				panic(err)
			}
		case "buy":
			itemIdx, _ := strconv.Atoi(segments[3])

			modalCustomID := "shop/buy/" + segments[2] + "/" + strconv.Itoa(itemIdx)
			inputCustomID := "shop/buy/amount"

			_ = event.Modal(
				discord.NewModalCreate(modalCustomID, "Kupno", discord.NewLabel("Ilość",
					discord.NewShortTextInput(inputCustomID).
						WithRequired(true).
						WithMinLength(1))),
			)
		}
	}
}
