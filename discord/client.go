package discord

import (
	"bytes"
	"context"
	"fmt"
	"sao/battle/mobs"
	"sao/data"
	"sao/player"
	"sao/player/inventory"
	"sao/types"
	"sao/utils"
	"sao/world"
	"sao/world/party"
	"slices"
	"strings"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/snowflake/v2"
)

var World *world.World
var Client *bot.Client

func StartClient() {
	client, err := disgo.New(data.Config.Token,
		bot.WithEventListenerFunc(func(e *events.Ready) {
			println("Discord connection is here!")
			e.Client().SetPresence(context.Background(), gateway.WithWatchingActivity("SAO"))
		}),
		bot.WithEventListenerFunc(func(e *events.MessageCreate) {
			if e.Message.Content == "sao:dump" && e.Message.Author.ID.String() == data.Config.Owner {
				rawBackup := World.CreateBackup()

				e.Client().Rest.AddReaction(e.Message.ChannelID, e.Message.ID, data.Config.Emote)

				chanel, err := e.Client().Rest.CreateDMChannel(snowflake.MustParse(data.Config.Owner))

				if err != nil {
					return
				}

				_, err = e.Client().Rest.CreateMessage(
					chanel.ID(),
					discord.MessageCreate{Files: []*discord.File{{Name: "backup.json", Reader: bytes.NewReader(rawBackup)}}})

				if err != nil {
					return
				}
			}

			if e.Message.Content == "sao:reload" && e.Message.Author.ID.String() == data.Config.Owner {
				mobs.Mobs = mobs.GetMobs()
				data.FloorMap = data.GetFloors()
				data.PlayerDefaults = data.GetPlayerDefaults()
				data.Shops = data.GetShops()
				data.WorldConfig = data.GetWorldConfig()
				data.Items = data.GetItems()

				e.Client().Rest.AddReaction(e.Message.ChannelID, e.Message.ID, data.Config.Emote)
			}
		}),
		bot.WithEventListenerFunc(commandListener),
		bot.WithEventListenerFunc(AutocompleteHandler),
		bot.WithEventListenerFunc(ComponentHandler),
		bot.WithEventListenerFunc(ModalSubmitHandler),
		bot.WithGatewayConfigOpts(gateway.WithIntents(gateway.IntentGuildMessages, gateway.IntentMessageContent, gateway.IntentDirectMessages)),
	)

	if err != nil {
		panic(err)
	}

	Client = client

	if _, err = (*Client).Rest.SetGlobalCommands((*Client).ApplicationID, DISCORD_COMMANDS); err != nil {
		fmt.Println("error while registering commands")
	}

	if err = (*Client).OpenGateway(context.Background()); err != nil {
		panic(err)
	}

	go worldMessageListener()
}

func commandListener(event *events.ApplicationCommandInteractionCreate) {
	interactionData := event.SlashCommandInteractionData()

	user := event.User()

	var playerChar *player.Player

	for _, pl := range World.Players {
		if pl.Meta.Account.DiscordId == user.ID.String() {
			playerChar = pl
		}
	}

	if interactionData.CommandName() != "create" && interactionData.CommandName() != "pomoc" && interactionData.CommandName() != "mapa" && interactionData.CommandName() != "link" && playerChar == nil {
		event.CreateMessage(noCharMessage)
		return
	}

	switch interactionData.CommandName() {
	case "link":
		if code, ok := interactionData.OptString("kod"); ok && code != "" {
			pl, err := World.RedeemLinkToken(code, types.PlatformDiscord, user.ID.String())
			if err != nil {
				event.CreateMessage(MessageContent("Błąd: "+err.Error(), true))
				return
			}
			event.CreateMessage(MessageContent("Połączono konto z postacią "+pl.GetName()+"!", true))
			return
		}
		if playerChar == nil {
			event.CreateMessage(MessageContent("Nie masz jeszcze postaci. Użyj `/create` lub podaj kod: `/link kod:<kod>`.", true))
			return
		}
		code := World.CreateLinkToken(playerChar.GetUUID())
		event.CreateMessage(MessageContent(fmt.Sprintf("Twój kod linkowania: `%s`\nWpisz `/link %s` na Telegramie (ważny 10 min).", code, code), true))
		return
	case "pomoc":
		event.CreateMessage(helpMessage)
		return
	case "craft":
		event.CreateMessage(RenderMessageCreate(World.BuildCraftMessage(playerChar, "")))
		return
	case "furia":
		event.CreateMessage(RenderMessageCreate(World.BuildFuryMessage(playerChar, "")))
		return
	case "mapa":
		floorNames := make([]string, 0, len(data.FloorMap))
		for name := range data.FloorMap {
			floorNames = append(floorNames, name)
		}
		slices.Sort(floorNames)

		embed := discord.NewEmbed().
			WithTitle("Mapa świata").
			WithDescription("Użyj `/travel`, aby przenieść się do wybranej lokacji.")

		for _, floorName := range floorNames {
			floor := data.FloorMap[floorName]
			unlocked := floor.Unlocked
			if playerChar != nil {
				unlocked = playerChar.Meta.HasFloorUnlocked(floor)
			}
			if !unlocked {
				embed = embed.AddField(floor.Name, "🔒 Piętro zablokowane", false)
				continue
			}

			var lines strings.Builder
			for _, loc := range floor.Locations {
				if !loc.Unlocked {
					continue
				}

				prefix := "•"
				if playerChar != nil && playerChar.Meta.Location != nil &&
					playerChar.Meta.Location.Floor == floor.Name &&
					playerChar.Meta.Location.Name == loc.Name {
					prefix = "📍"
				}

				locType := "Strefa walki"
				if loc.CityPart {
					locType = "Miasto"
				}

				lines.WriteString(fmt.Sprintf("%s **%s** (%s)\n", prefix, loc.Name, locType))
			}

			value := lines.String()
			if value == "" {
				value = "Brak odblokowanych lokacji"
			}

			embed = embed.AddField(floor.Name, value, false)
		}

		event.CreateMessage(discord.NewMessageCreate().AddEmbeds(embed).WithEphemeral(true))
		return
	case "travel":
		locFloor := interactionData.String("piętro")
		locName := interactionData.String("lokacja")

		loc := data.FloorMap.FindLocation(
			func(l types.Location) bool {
				return l.Floor == locFloor && l.Name == locName
			},
		)

		floor, floorExists := data.FloorMap[locFloor]
		if !floorExists || !playerChar.Meta.HasFloorUnlocked(floor) {
			event.CreateMessage(MessageContent("Nie odblokowano jeszcze tego piętra", true))
			return
		}

		if loc == nil || loc.Unlocked == false {
			event.CreateMessage(MessageContent("Nie znaleziono takiego miejsca", true))
			return
		}

		if playerChar.Meta.FightInstance != nil {
			event.CreateMessage(MessageContent("Jesteś w walce, najpierw ją skończ...", true))
			return
		}

		playerChar.Meta.Location = loc
		event.CreateMessage(MessageContent("Wszystko okej! Witamy w nowej lokacji", true))

	case "create":
		charName := interactionData.String("nazwa")

		if World.GetPlayer(user.ID.String()) != nil {
			event.CreateMessage(MessageContent("Masz już postać", true))
			return
		}

		newPlayer := player.NewPlayer(charName, user.ID.String())

		World.Players[newPlayer.GetUUID()] = &newPlayer

		err := event.CreateMessage(MessageContent("Zarejestrowano postać "+charName, false))

		if err != nil {
			fmt.Println("error while sending message")
			return
		}

		return
	case "info":
		if mentionedUser, exists := interactionData.OptUser("gracz"); exists {
			user = mentionedUser

			playerChar = nil
			playerChar = World.GetPlayer(user.ID.String())

			if playerChar == nil {
				event.CreateMessage(MessageContent("Użytkownik nie ma postaci", true))
				return
			}
		}

		if playerChar == nil {
			event.CreateMessage(noCharMessage)
			return
		}

		inFightText := "Tak"

		if playerChar.Meta.FightInstance == nil {
			inFightText = "Nie"
		}

		inPartyText := "Tak"

		if playerChar.Meta.Party == nil {
			inPartyText = "Nie"
		}

		lvlText := fmt.Sprint(playerChar.XP.Level)

		if playerChar.XP.Level >= (playerChar.GetUnlockedFloorCount()*5)-1 {
			lvlText += " MAX"
		} else {
			lvlText += fmt.Sprintf(" %d/%d", playerChar.XP.Exp, (playerChar.XP.Level*100)+100)
		}

		derivedStatsText := ""

		for _, stat := range playerChar.GetDerivedStats() {
			statValue := utils.PercentOf(playerChar.GetStat(stat.Base), stat.Percent)

			derivedStatsText += fmt.Sprintf("- %d %s (%d%% %s => %s)\n", statValue, types.StatToString[stat.Derived], stat.Percent, types.StatToString[stat.Base], types.StatToString[stat.Derived])
		}

		if derivedStatsText == "" {
			derivedStatsText = "Brak"
		}

		messageBuilder := discord.NewMessageCreate().
			AddEmbeds(
				discord.NewEmbed().
					AddField("Nazwa", playerChar.GetName(), true).
					AddField("Gracz", playerChar.FormatMention(types.PlatformDiscord), true).
					AddField("HP", fmt.Sprintf("%d/%d", playerChar.Stats.HP, playerChar.GetStat(types.STAT_HP)), true).
					AddField("Mana", fmt.Sprintf("%d/%d", playerChar.GetCurrentMana(), playerChar.GetStat(types.STAT_MANA)), true).
					AddField("Atak", fmt.Sprintf("%d", playerChar.GetStat(types.STAT_AD)), true).
					AddField("AP", fmt.Sprintf("%d", playerChar.GetStat(types.STAT_AP)), true).
					AddField("DEF/RES", fmt.Sprintf("%d/%d", playerChar.GetStat(types.STAT_DEF), playerChar.GetStat(types.STAT_MR)), true).
					AddField("Lvl", lvlText, true).
					AddField("SPD/AGL", fmt.Sprintf("%d/%d", playerChar.GetStat(types.STAT_SPD), playerChar.GetStat(types.STAT_AGL)), true).
					AddField("W walce?", inFightText, true).
					AddField("W party?", inPartyText, true).
					AddField("Gdzie?", fmt.Sprintf("%s - %s", playerChar.Meta.Location.Floor, playerChar.Meta.Location.Name), true).
					AddField("Dynamiczne statystyki", derivedStatsText, true),
			)

		if playerChar.Stats.HP > 0 && playerChar.Stats.HP < playerChar.GetStat(types.STAT_HP) {
			messageBuilder = messageBuilder.AddActionRow(discord.NewPrimaryButton("Czekaj do 100% HP", "utils|wait"))
		}

		event.CreateMessage(messageBuilder)
	case "skill":
		switch *interactionData.SubCommandName {
		case "pokaż":
			if mentionedUser, exists := interactionData.OptUser("gracz"); exists {
				user = mentionedUser

				playerChar = nil
				playerChar = World.GetPlayer(user.ID.String())

				if playerChar == nil {
					event.CreateMessage(MessageContent("Użytkownik nie ma postaci", true))
					return
				}
			}

			embed := discord.NewEmbed()

			if len(playerChar.Inventory.LevelSkills) == 0 {
				embed = embed.AddField("Umiejętności za lvl", "Brak", false)
			}

			tempArray := make([]LevelField, len(playerChar.Inventory.LevelSkills))

			notInLine := false

			for key, skillInfo := range playerChar.Inventory.LevelSkills {

				skillDescription := fmt.Sprintf("`%s`\n%s",
					inventory.FormatSkillMetaHeader(skillInfo.Skill, skillInfo.Upgrades),
					skillInfo.Skill.GetUpgradableDescription(skillInfo.Upgrades),
				)

				skillName := skillInfo.Skill.GetName()

				if types.HasFlag(skillInfo.Skill.GetTrigger().Flags, types.FLAG_INSTANT_SKILL) {
					skillName = fmt.Sprintf("**%s**", skillName)
				}

				if types.HasFlag(skillInfo.Skill.GetTrigger().Flags, types.FLAG_IGNORE_CC) {
					skillName = fmt.Sprintf("__%s__", skillName)
				}

				if skillCd := skillInfo.Skill.GetCooldown(skillInfo.Upgrades); skillCd != 0 {
					skillName = fmt.Sprintf("%s CD:%d", skillName, skillCd)
				}

				tempArray = append(tempArray, LevelField{Level: key, Field: discord.EmbedField{
					Name:   skillName,
					Value:  skillDescription,
					Inline: &notInLine,
				}})
			}

			slices.SortFunc(tempArray, func(i, j LevelField) int {
				return i.Level - j.Level
			})

			for _, field := range tempArray {
				embed = embed.AddField(field.Field.Name, field.Field.Value, false)
			}

			for _, cs := range playerChar.Inventory.CustomSkills {
				embed = embed.AddField(
					fmt.Sprintf("✨ %s (CD:%d, Mana:%d)", cs.Skill.Name, cs.Skill.CD, cs.Skill.Cost),
					cs.Skill.Description,
					false,
				)
			}

			event.CreateMessage(MessageEmbed(embed))

			return
		case "odblokuj":
			lvl := interactionData.Int("lvl")

			if _, exists := playerChar.Inventory.LevelSkills[lvl]; exists {
				event.CreateMessage(
					discord.
						NewMessageCreate().
						WithContent("Odblokowano już umiejętność na tym poziomie").
						WithEphemeral(true),
				)
				return
			}

			if lvl%10 == 0 {
				path := playerChar.GetSkillPath()
				embed := discord.NewEmbed()

				buttons := make([]discord.InteractiveComponent, 0)

				for idx, skill := range inventory.AVAILABLE_SKILLS[path][lvl] {
					embed = embed.AddField(
						fmt.Sprintf("[%d] %s", idx+1, skill.GetName()),
						fmt.Sprintf("`%s`\n%s", inventory.FormatSkillMetaHeader(skill, 0), skill.GetDescription()),
						false,
					)

					buttons = append(buttons, discord.NewPrimaryButton(
						fmt.Sprintf("[%d] %s", idx+1, skill.GetName()), fmt.Sprintf("su|%d|%d|%d", path, lvl, idx)),
					)
				}

				event.CreateMessage(discord.MessageCreate{
					Embeds:     []discord.Embed{embed},
					Components: []discord.LayoutComponent{discord.NewActionRow(buttons...)},
				})

				return
			}

			embed := discord.NewEmbed()

			buttons := make([]discord.InteractiveComponent, 0)

			for _, skillTree := range inventory.AVAILABLE_SKILLS {
				skills, exists := skillTree[lvl]

				if !exists {
					continue
				}

				for idx, skill := range skills {
					var upgradeMsg strings.Builder

					for _, upgrade := range skill.GetUpgrades() {
						upgradeMsg.WriteString(fmt.Sprintf("\n- %s", upgrade.Description))
					}

					embed = embed.AddField(
						skill.GetName(),
						fmt.Sprintf("`%s`\n%s\nUlepszenia:%s", inventory.FormatSkillMetaHeader(skill, 0), skill.GetDescription(), upgradeMsg.String()),
						false,
					)

					buttons = append(buttons, discord.NewPrimaryButton(
						skill.GetName(), fmt.Sprintf("su|%d|%d|%d", skill.GetPath(), skill.GetLevel(), idx)),
					)
				}
			}

			if len(buttons) == 0 {
				event.CreateMessage(MessageContent("Nie znaleziono umiejętności dla tego poziomu", true))
				return
			}

			containers := make([]discord.LayoutComponent, 0)
			containers = append(containers, discord.NewActionRow())

			tempButtons := make([]discord.InteractiveComponent, len(buttons))
			copy(tempButtons, buttons)

			for len(tempButtons) > 0 {
				if len(containers[len(containers)-1].(discord.ActionRowComponent).Components) == 5 {
					containers = append(containers, discord.NewActionRow())
				}

				containers[len(containers)-1] = containers[len(containers)-1].(discord.ActionRowComponent).AddComponents(tempButtons[0])
				tempButtons = tempButtons[1:]
			}

			if len(containers[len(containers)-1].(discord.ActionRowComponent).Components) == 0 {
				containers = containers[:len(containers)-1]
			}

			if len(containers) > 5 {
				event.CreateMessage(MessageContent("Za dużo umiejętności na tym poziomie.", true))
				return
			}

			event.CreateMessage(discord.MessageCreate{
				Embeds: []discord.Embed{embed}, Components: containers,
			})

			return
		case "ulepsz":
			lvl := interactionData.Int("lvl")

			skillInfo, exists := playerChar.Inventory.LevelSkills[lvl]

			if !exists {
				event.CreateMessage(MessageContent("Nie masz takiej umiejętności", true))
				return
			}

			upgrades := skillInfo.Skill.GetUpgrades()

			if len(upgrades) == 0 {
				event.CreateMessage(MessageContent("Ta umiejętność nie ma ulepszeń", true))
				return
			}

			if playerChar.GetAvailableSkillActions() <= 0 {
				event.CreateMessage(MessageContent("Posiadasz za mało punktów akcji", true))
				return
			}

			availableUpgrades := make([]types.PlayerSkillUpgrade, 0)

			for idx, upgrade := range upgrades {
				if inventory.HasUpgrade(skillInfo.Upgrades, idx+1) {
					continue
				}

				availableUpgrades = append(availableUpgrades, upgrade)
			}

			if len(availableUpgrades) == 0 {
				event.CreateMessage(MessageContent("Nie masz dostępnych ulepszeń", true))
				return
			}

			buttons := make([]discord.InteractiveComponent, 0)
			embed := discord.NewEmbed()

			for idx, upgrade := range availableUpgrades {
				embed = embed.AddField(fmt.Sprintf("Ulepszenie %v", idx+1), upgrade.Description, false)

				buttons = append(buttons, discord.NewPrimaryButton(
					fmt.Sprintf("Ulepsz %v", idx+1), fmt.Sprintf("sup|%d|%d", lvl, idx),
				))
			}

			event.CreateMessage(
				discord.NewMessageCreate().AddEmbeds(embed).AddActionRow(buttons...),
			)

		case "import":
			code := interactionData.String("kod")
			cs, err := inventory.DecodeCustomSkill(code)
			if err != nil {
				event.CreateMessage(MessageContent("Błąd importu: "+err.Error(), true))
				return
			}

			budget := inventory.CustomSkillBudgetForLevel(playerChar.XP.Level)
			used, err := inventory.PriceAndValidate(cs, budget)
			if err != nil {
				event.CreateMessage(MessageContent("Błąd walidacji: "+err.Error(), true))
				return
			}

			playerChar.Inventory.CustomSkills[cs.UUID] = &inventory.CustomSkillInfo{
				CD:    0,
				Skill: cs,
			}

			event.CreateMessage(MessageContent(fmt.Sprintf("Zaimportowano umiejętność **%s** (%d/%d pkt)!", cs.Name, used, budget), true))
			return
		}
	case "plecak":
		switch *interactionData.SubCommandName {
		case "pokaż":
			embed := discord.NewEmbed()

			if len(playerChar.Inventory.Items) == 0 {
				embed = embed.AddField("Przedmioty", fmt.Sprintf("%d/10", 0), false)
			} else {
				count := 0

				for _, item := range playerChar.Inventory.Items {
					if !item.Hidden {
						count++
					}
				}

				embed = embed.AddField("Przedmioty", fmt.Sprintf("%d/10", count), false)
			}

			for _, item := range playerChar.Inventory.Items {
				if item.Hidden {
					continue
				}

				embed = embed.AddField(item.Name, item.Description, false)
			}

			event.CreateMessage(MessageEmbed(
				embed.AddField("Złoto", fmt.Sprintf("%d", playerChar.Inventory.Gold), false)),
			)

			return
		}
	case "szukaj":
		dChannel, error := (*Client).Rest.GetChannel(event.Channel().ID())

		if error != nil {
			event.CreateMessage(MessageContent("Nie można znaleźć kanału", true))
			return
		}

		var threadId string

		if threadChannel, ok := dChannel.(discord.GuildThread); ok {
			_, error := (*Client).Rest.GetChannel(*threadChannel.ParentID())

			if error != nil {
				event.CreateMessage(MessageContent("Nie można znaleźć kanału", true))
				return
			}

			threadId = dChannel.ID().String()
		} else {
			threadId = dChannel.ID().String()
		}

		// Protection against edge cases biting me in the ass later
		if playerChar.Meta.Location == nil {
			pLoc := data.FloorMap.FindLocation(func(l types.Location) bool {
				return l.Name == data.PlayerDefaults.Location[1] && l.Floor == data.PlayerDefaults.Location[0]
			})

			playerChar.Meta.Location = pLoc
		}

		if playerChar.Meta.Location.CityPart {
			event.CreateMessage(discord.
				NewMessageCreate().
				WithContent("Nie ma czego tu szukać...").
				WithEphemeral(true),
			)
			return
		}

		msg, after := World.PlayerSearch(playerChar.GetUUID(), threadId, types.PlatformDiscord)
		if msg == nil {
			event.CreateMessage(MessageContent("Nie można teraz szukać...", true))
			return
		}

		_ = event.CreateMessage(RenderMessageCreate(*msg).WithEphemeral(true))

		if after != nil {
			go after()
		}

		return
	case "party":
		if playerChar.Meta.Party == nil && *interactionData.SubCommandName != "zapros" {
			event.CreateMessage(
				discord.
					NewMessageCreate().
					WithContent("Nie jesteś w party").
					WithEphemeral(true),
			)
			return
		}

		switch *interactionData.SubCommandName {
		case "pokaż":
			partyObj := World.Parties[playerChar.Meta.Party.UUID]
			partyLeader := World.Players[partyObj.Leader]
			partyMembersText := ""

			for _, member := range partyObj.Players {
				memberObj := World.Players[member.PlayerUuid]

				partyMembersText += fmt.Sprintf("%s - %s\n", memberObj.FormatMention(types.PlatformDiscord), memberObj.GetName())
			}

			if partyMembersText[len(partyMembersText)-1] == '\n' {
				partyMembersText = partyMembersText[:len(partyMembersText)-1]
			}

			event.CreateMessage(
				MessageEmbed(
					discord.NewEmbed().
						AddField("Członkowie", partyMembersText, false).
						AddField("Lider", fmt.Sprintf("%s - %s\n", partyLeader.FormatMention(types.PlatformDiscord), partyLeader.GetName()), false),
				),
			)

			return
		case "zapros":
			if playerChar.Meta.Party == nil {
				World.RegisterParty(party.Party{
					Leader: playerChar.GetUUID(),
					Players: []*party.PartyEntry{
						{
							PlayerUuid: playerChar.GetUUID(),
							Role:       party.None,
						},
					},
				})
			}

			if len(World.Parties[playerChar.Meta.Party.UUID].Players) >= 6 {
				event.CreateMessage(MessageContent("Party jest pełne", true))
				return
			}

			part := World.Parties[playerChar.Meta.Party.UUID]

			if playerChar.GetUUID() != part.Leader {
				event.CreateMessage(MessageContent("Nie jesteś liderem", true))
				return
			}

			mentionedUser := interactionData.User("gracz")

			pl := World.GetPlayer(mentionedUser.ID.String())

			if pl.Meta.Party != nil {
				event.CreateMessage(MessageContent("Gracz jest już w party", true))
				return
			}

			ch, error := event.Client().Rest.CreateDMChannel(mentionedUser.ID)

			if error != nil {
				event.CreateMessage(MessageContent("Nie można wysłać wiadomości do gracza", true))
				return
			}

			chID := ch.ID()

			_, error = event.Client().Rest.CreateMessage(chID, discord.NewMessageCreate().
				WithContent(fmt.Sprintf("%s (%s) zaprasza cię do party", playerChar.FormatMention(types.PlatformDiscord), playerChar.GetName())).
				AddActionRow(
					discord.NewPrimaryButton("Akceptuj", "party/res|"+(playerChar.Meta.Party.UUID).String()),
					discord.NewDangerButton("Odrzuć", "party/rej|"+(playerChar.Meta.Party.UUID).String()),
				),
			)

			if error != nil {
				event.CreateMessage(MessageContent("Nie można wysłać wiadomości do gracza", true))
				return
			}

			event.CreateMessage(MessageContent("Wysłano zaproszenie do party", true))
			return
		case "wyrzuć":
			part := World.Parties[playerChar.Meta.Party.UUID]

			if playerChar.GetUUID() != part.Leader {
				event.CreateMessage(MessageContent("Nie jesteś liderem", true))
				return
			}

			mentionedUser := interactionData.User("gracz")

			if mentionedUser.ID == user.ID {
				event.CreateMessage(MessageContent("Nie możesz wyrzucić samego siebie", true))
				return
			}

			pl := World.GetPlayer(mentionedUser.ID.String())

			if pl.Meta.Party == nil {
				event.CreateMessage(MessageContent("Gracz nie jest w party", true))
				return
			}

			if pl.Meta.Party.UUID != playerChar.Meta.Party.UUID {
				event.CreateMessage(MessageContent("Gracz nie jest w twoim party", true))
				return
			}

			for i, partyMember := range World.Parties[playerChar.Meta.Party.UUID].Players {
				if partyMember.PlayerUuid == pl.GetUUID() {
					pl.Meta.Party = nil

					World.Parties[playerChar.Meta.Party.UUID].Players = slices.Delete(World.Parties[playerChar.Meta.Party.UUID].Players, i, i+1)
				} else {
					World.Players[partyMember.PlayerUuid].Meta.Party.MembersCount--
				}
			}

			return
		case "opuść":
			part := World.Parties[playerChar.Meta.Party.UUID]

			if playerChar.GetUUID() == part.Leader {
				event.CreateMessage(MessageContent("Jesteś liderem...", true))
				return
			}

			//TODO fix this XDDD
			for i, partyMember := range World.Parties[playerChar.Meta.Party.UUID].Players {
				if partyMember.PlayerUuid == playerChar.GetUUID() {
					World.Parties[playerChar.Meta.Party.UUID].Players = slices.Delete(World.Parties[playerChar.Meta.Party.UUID].Players, i, i+1)
				} else {
					World.Players[partyMember.PlayerUuid].Meta.Party.MembersCount--
				}
			}

			playerChar.Meta.Party = nil

			event.CreateMessage(MessageContent("Opuściłeś party", true))
			return
		case "zmień":
			part := World.Parties[playerChar.Meta.Party.UUID]

			if playerChar.GetUUID() != part.Leader {
				event.CreateMessage(MessageContent("Nie jesteś liderem", true))
				return
			}

			mentionedUser := interactionData.User("gracz")

			if mentionedUser.ID == user.ID {
				event.CreateMessage(
					discord.
						NewMessageCreate().
						WithContent("Nie możesz zmienić roli samego siebie").
						WithEphemeral(true),
				)
				return
			}

			pl := World.GetPlayer(mentionedUser.ID.String())

			if pl.Meta.Party == nil {
				event.CreateMessage(MessageContent("Gracz nie jest w party", true))
				return
			}

			if pl.Meta.Party.UUID != playerChar.Meta.Party.UUID {
				event.CreateMessage(MessageContent("Gracz nie jest w twoim party", true))
				return
			}

			role := interactionData.String("rola")

			for i, partyMember := range World.Parties[playerChar.Meta.Party.UUID].Players {
				if partyMember.PlayerUuid == pl.GetUUID() {
					switch role {
					case "Lider":
						World.Parties[playerChar.Meta.Party.UUID].Leader = pl.GetUUID()
					case "DPS":
						World.Parties[playerChar.Meta.Party.UUID].Players[i].Role = party.DPS
					case "Support":
						World.Parties[playerChar.Meta.Party.UUID].Players[i].Role = party.Support
					case "Tank":
						World.Parties[playerChar.Meta.Party.UUID].Players[i].Role = party.Tank
					}
					break
				}
			}

			event.CreateMessage(MessageContent("Zmieniono rolę", true))
			return
		case "rozwiąż":
			part := World.Parties[playerChar.Meta.Party.UUID]

			if playerChar.GetUUID() != part.Leader {
				event.CreateMessage(MessageContent("Nie jesteś liderem", true))
				return
			}

			uuid := playerChar.Meta.Party.UUID

			for _, partyMember := range World.Parties[uuid].Players {
				World.Players[partyMember.PlayerUuid].Meta.Party = nil
			}

			delete(World.Parties, uuid)

			event.CreateMessage(MessageContent("Rozwiązano party", true))
			return
		}
	case "sklep":
		switch *interactionData.SubCommandName {
		case "pokaż":
			loc := playerChar.Meta.Location

			storesInLocation := make([]*types.NPCStore, 0)

			for _, store := range data.Shops {
				if loc != nil && store.Location != nil && loc.Floor == store.Location.Floor && loc.Name == store.Location.Name {
					storesInLocation = append(storesInLocation, store)
				}
			}

			if len(storesInLocation) == 0 {
				event.CreateMessage(MessageContent("Nie ma sklepów w tej lokalizacji", true))
				return
			}

			if len(storesInLocation) > 25 {
				event.CreateMessage(MessageContent("Znaleziono więcej niż 25 sklepów w danej lokacji", true))
				return
			}

			messageBuilder := discord.NewMessageCreate()

			for i := range (len(storesInLocation) / 5) + 1 {
				var stores []*types.NPCStore

				if len(storesInLocation) <= i*5+5 {
					stores = storesInLocation[i*5:]
				} else {
					stores = storesInLocation[i*5 : i*5+5]
				}

				buttonArray := make([]discord.InteractiveComponent, 0)

				for _, store := range stores {
					buttonArray = append(buttonArray, discord.NewPrimaryButton(store.Name, "shop/show/1/"+store.Uuid.String()))
				}

				if len(buttonArray) == 0 {
					continue
				}

				messageBuilder = messageBuilder.AddActionRow(buttonArray...)
			}

			event.CreateMessage(messageBuilder)
		}
	}
}
