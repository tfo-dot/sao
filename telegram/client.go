package telegram

import (
	"context"
	"fmt"
	"sao/data"
	"sao/player"
	"sao/player/inventory"
	"sao/types"
	"slices"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

func StartClient(ctx context.Context, token string) {
	b, err := bot.New(token, bot.WithDefaultHandler(defaultHandler))
	if err != nil {
		panic(err)
	}

	println("Telegram connection is here!")

	go worldMessageListener(ctx, b)
	b.Start(ctx)
}

func defaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery != nil {
		handleCallback(ctx, b, update.CallbackQuery)
		return
	}
	if update.Message != nil && strings.HasPrefix(update.Message.Text, "/") {
		handleCommand(ctx, b, update.Message)
	}
}

func sendReply(ctx context.Context, b *bot.Bot, chatID int64, msg types.Message) {
	text, markup := RenderMessage(msg)
	params := &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	}
	if markup != nil {
		params.ReplyMarkup = markup
	}
	if _, err := b.SendMessage(ctx, params); err != nil {
		fmt.Println("telegram: send error:", err)
	}
}

func editReply(ctx context.Context, b *bot.Bot, chatID int64, messageID int, msg types.Message) {
	text, markup := RenderMessage(msg)
	params := &bot.EditMessageTextParams{
		ChatID:    chatID,
		MessageID: messageID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	}
	if markup != nil {
		params.ReplyMarkup = markup
	} else {
		params.ReplyMarkup = &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{}}
	}
	if _, err := b.EditMessageText(ctx, params); err != nil {
		fmt.Println("telegram: edit error:", err)
	}
}

func handleCommand(ctx context.Context, b *bot.Bot, m *models.Message) {
	if m.From == nil {
		return
	}

	raw := strings.TrimSpace(m.Text)
	parts := strings.Fields(raw)
	cmd := strings.TrimPrefix(parts[0], "/")
	if idx := strings.Index(cmd, "@"); idx != -1 {
		cmd = cmd[:idx]
	}
	args := strings.TrimSpace(strings.TrimPrefix(raw, parts[0]))

	tgUID := strconv.FormatInt(m.From.ID, 10)
	chatID := m.Chat.ID
	chatIDStr := strconv.FormatInt(chatID, 10)

	playerChar := World.GetPlayerByPlatform(types.PlatformTelegram, tgUID)
	if playerChar != nil {
		playerChar.Meta.Account.LastPlatform = types.PlatformTelegram
	}

	if cmd != "start" && cmd != "pomoc" && cmd != "help" && cmd != "create" && cmd != "mapa" && cmd != "link" && playerChar == nil {
		sendReply(ctx, b, chatID, types.Message{Content: "Nie znaleziono postaci... Użyj /create &lt;nazwa&gt; lub /link &lt;kod&gt;."})
		return
	}

	switch cmd {
	case "start", "pomoc", "help":
		sendReply(ctx, b, chatID, types.Message{
			Embeds: []types.Embed{{
				Title:       "SAO — Pomoc",
				Description: "Komendy dostępne na Telegramie:",
				Fields: []types.Field{
					{Title: "Start", Description: "/create &lt;nazwa&gt; — utwórz postać\n/link [kod] — połącz konto Discord i Telegram\n/info — statystyki i lokacja"},
					{Title: "Świat i walka", Description: "/mapa — dostępne piętra i lokacje\n/travel — podróż do wybranej lokacji\n/szukaj — szukaj przeciwników\n/sklep — sklepy w aktualnej lokacji"},
					{Title: "Postać", Description: "/skill — przegląd, odblokowanie i ulepszanie umiejętności\n/import &lt;kod&gt; — importuj własną umiejętność z kreatora\n/plecak — ekwipunek i złoto"},
					{Title: "Statystyki", Description: "`AD` — obrażenia fizyczne | `AP` — moc umiejętności\n`DEF` — pancerz | `MR` — odporność na magię\n`SPD` — szybkość (tury) | `AGL` — zwinność i uniki\n`HP` / `MP` — zdrowie / mana"},
				},
			}},
		})

	case "create":
		if args == "" {
			sendReply(ctx, b, chatID, types.Message{Content: "Podaj nazwę postaci: /create &lt;nazwa&gt;"})
			return
		}
		if playerChar != nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Masz już postać."})
			return
		}
		newPl := player.NewPlayerForPlatform(args, tgUID, types.PlatformTelegram)
		World.Players[newPl.GetUUID()] = &newPl
		sendReply(ctx, b, chatID, types.Message{Content: "Zarejestrowano postać " + args})

	case "link":
		if args == "" {
			if playerChar == nil {
				sendReply(ctx, b, chatID, types.Message{Content: "Użyj /link &lt;kod&gt; z kodem wygenerowanym na Discordzie."})
				return
			}
			code := World.CreateLinkToken(playerChar.GetUUID())
			sendReply(ctx, b, chatID, types.Message{
				Content: fmt.Sprintf("Twój kod linkowania: <code>%s</code>\nWpisz <code>/link kod:%s</code> na Discordzie (ważny 10 min).", code, code),
			})
			return
		}
		pl, err := World.RedeemLinkToken(args, types.PlatformTelegram, tgUID)
		if err != nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Błąd: " + err.Error()})
			return
		}
		sendReply(ctx, b, chatID, types.Message{Content: "Połączono konto z postacią " + pl.GetName() + "!"})

	case "info":
		inFight := "Nie"
		if playerChar.Meta.FightInstance != nil {
			inFight = "Tak"
		}
		locText := "Nieznana"
		if playerChar.Meta.Location != nil {
			locText = fmt.Sprintf("%s (%s)", playerChar.Meta.Location.Name, playerChar.Meta.Location.Floor)
		}
		msg := types.Message{
			Embeds: []types.Embed{{
				Title: playerChar.GetName(),
				Fields: []types.Field{
					{Title: "Poziom", Description: fmt.Sprintf("%d (%d/%d XP)", playerChar.XP.Level, playerChar.XP.Exp, (playerChar.XP.Level*100)+100)},
					{Title: "HP / Mana", Description: fmt.Sprintf("%d/%d HP | %d/%d Mana", playerChar.Stats.HP, playerChar.GetStat(types.STAT_HP), playerChar.Stats.CurrentMana, playerChar.GetStat(types.STAT_MANA))},
					{Title: "AD / AP / DEF / MR", Description: fmt.Sprintf("%d / %d / %d / %d", playerChar.GetStat(types.STAT_AD), playerChar.GetStat(types.STAT_AP), playerChar.GetStat(types.STAT_DEF), playerChar.GetStat(types.STAT_MR))},
					{Title: "Lokacja", Description: locText},
					{Title: "W walce?", Description: inFight},
				},
			}},
		}
		if playerChar.Stats.HP > 0 && playerChar.Stats.HP < playerChar.GetStat(types.STAT_HP) {
			msg.Buttons = []types.Button{{Label: "Czekaj do 100% HP", CustomID: "utils|wait", Style: types.ButtonPrimary}}
		}
		sendReply(ctx, b, chatID, msg)

	case "mapa":
		floorNames := make([]string, 0, len(data.FloorMap))
		for name := range data.FloorMap {
			floorNames = append(floorNames, name)
		}
		slices.Sort(floorNames)

		fields := make([]types.Field, 0, len(floorNames))
		for _, floorName := range floorNames {
			floor := data.FloorMap[floorName]
			unlocked := floor.Unlocked
			if playerChar != nil {
				unlocked = playerChar.Meta.HasFloorUnlocked(floor)
			}
			if !unlocked {
				fields = append(fields, types.Field{Title: floor.Name, Description: "🔒 Piętro zablokowane"})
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
				lines.WriteString(fmt.Sprintf("%s %s (%s)\n", prefix, loc.Name, locType))
			}
			fields = append(fields, types.Field{Title: floor.Name, Description: strings.TrimSpace(lines.String())})
		}

		sendReply(ctx, b, chatID, types.Message{
			Embeds: []types.Embed{{
				Title:       "Mapa świata",
				Description: "Użyj /travel, aby przenieść się do wybranej lokacji.",
				Fields:      fields,
			}},
		})

	case "travel":
		if playerChar.Meta.FightInstance != nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Jesteś w walce, najpierw ją skończ..."})
			return
		}

		floorNames := make([]string, 0, len(data.FloorMap))
		for name, floor := range data.FloorMap {
			if playerChar.Meta.HasFloorUnlocked(floor) {
				floorNames = append(floorNames, name)
			}
		}
		slices.Sort(floorNames)

		menuID := uuid.NewString()[:8]
		opts := make([]types.SelectOption, 0, len(floorNames))
		for _, fName := range floorNames {
			opts = append(opts, types.SelectOption{Label: fName, Value: fName})
		}

		World.Choices[menuID] = func(selectedFloor string) (types.Message, func()) {
			floor, ok := data.FloorMap[selectedFloor]
			if !ok || !playerChar.Meta.HasFloorUnlocked(floor) {
				return types.Message{Content: "Nie odblokowano jeszcze tego piętra"}, nil
			}

			locMenuID := uuid.NewString()[:8]
			locOpts := make([]types.SelectOption, 0, len(floor.Locations))
			for _, loc := range floor.Locations {
				if loc.Unlocked {
					locOpts = append(locOpts, types.SelectOption{Label: loc.Name, Value: loc.Name})
				}
			}

			World.Choices[locMenuID] = func(selectedLoc string) (types.Message, func()) {
				target := floor.FindLocation(selectedLoc)
				if target == nil || !target.Unlocked {
					return types.Message{Content: "Nie znaleziono takiego miejsca"}, nil
				}
				playerChar.Meta.Location = target
				return types.Message{Content: fmt.Sprintf("Przeniesiono do: %s (%s)", target.Name, target.Floor)}, nil
			}

			return types.Message{
				Content: fmt.Sprintf("Piętro: %s — wybierz lokację:", floor.Name),
				Selects: []types.SelectMenu{{
					CustomId: "chc/" + locMenuID,
					Options:  locOpts,
				}},
			}, nil
		}

		sendReply(ctx, b, chatID, types.Message{
			Content: "Wybierz piętro:",
			Selects: []types.SelectMenu{{
				CustomId: "chc/" + menuID,
				Options:  opts,
			}},
		})

	case "szukaj":
		if playerChar.Meta.Location == nil {
			playerChar.Meta.Location = data.FloorMap.FindLocation(func(l types.Location) bool {
				return l.Name == data.PlayerDefaults.Location[1] && l.Floor == data.PlayerDefaults.Location[0]
			})
		}
		if playerChar.Meta.Location.CityPart {
			sendReply(ctx, b, chatID, types.Message{Content: "Nie ma czego tu szukać..."})
			return
		}
		msg, after := World.PlayerSearch(playerChar.GetUUID(), chatIDStr, types.PlatformTelegram)
		if msg == nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Nie można teraz szukać..."})
			return
		}
		sendReply(ctx, b, chatID, *msg)
		if after != nil {
			go after()
		}

	case "sklep":
		loc := playerChar.Meta.Location
		buttons := make([]types.Button, 0)
		for _, store := range data.Shops {
			if loc != nil && store.Location != nil && loc.Floor == store.Location.Floor && loc.Name == store.Location.Name {
				buttons = append(buttons, types.Button{
					Label:    store.Name,
					CustomID: "shop/show/1/" + store.Uuid.String(),
					Style:    types.ButtonPrimary,
				})
			}
		}
		if len(buttons) == 0 {
			sendReply(ctx, b, chatID, types.Message{Content: "Nie ma sklepów w tej lokalizacji"})
			return
		}
		sendReply(ctx, b, chatID, types.Message{
			Content: "Dostępne sklepy:",
			Buttons: buttons,
		})

	case "import":
		if args == "" {
			sendReply(ctx, b, chatID, types.Message{Content: "Podaj kod umiejętności: /import &lt;kod&gt;"})
			return
		}
		cs, err := inventory.DecodeCustomSkill(args)
		if err != nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Błąd importu: " + err.Error()})
			return
		}
		budget := inventory.CustomSkillBudgetForLevel(playerChar.XP.Level)
		used, err := inventory.PriceAndValidate(cs, budget)
		if err != nil {
			sendReply(ctx, b, chatID, types.Message{Content: "Błąd walidacji: " + err.Error()})
			return
		}
		playerChar.Inventory.CustomSkills[cs.UUID] = &inventory.CustomSkillInfo{
			CD:    0,
			Skill: cs,
		}
		sendReply(ctx, b, chatID, types.Message{Content: fmt.Sprintf("Zaimportowano umiejętność <b>%s</b> (%d/%d pkt)!", cs.Name, used, budget)})

	case "craft":
		sendReply(ctx, b, chatID, World.BuildCraftMessage(playerChar, ""))

	case "furia":
		sendReply(ctx, b, chatID, World.BuildFuryMessage(playerChar, ""))

	case "skill":
		sendReply(ctx, b, chatID, types.Message{
			Content: fmt.Sprintf("Zarządzanie umiejętnościami (dostępne punkty: %d):", playerChar.GetAvailableSkillActions()),
			Buttons: []types.Button{
				{Label: "Pokaż", CustomID: "sk/show", Style: types.ButtonPrimary},
				{Label: "Odblokuj", CustomID: "sk/unlock", Style: types.ButtonPrimary},
				{Label: "Ulepsz", CustomID: "sk/upgrade", Style: types.ButtonPrimary},
			},
		})

	case "plecak":
		fields := make([]types.Field, 0, len(playerChar.Inventory.Items)+1)
		for _, item := range playerChar.Inventory.Items {
			if !item.Hidden {
				fields = append(fields, types.Field{Title: item.Name, Description: item.Description})
			}
		}
		fields = append(fields, types.Field{Title: "Złoto", Description: strconv.Itoa(playerChar.Inventory.Gold)})
		sendReply(ctx, b, chatID, types.Message{
			Embeds: []types.Embed{{
				Title:  "Plecak",
				Fields: fields,
			}},
		})
	}
}

func handleCallback(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery) {
	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: cq.ID})

	if cq.Message.Message == nil {
		return
	}
	chatID := cq.Message.Message.Chat.ID
	msgID := cq.Message.Message.ID
	tgUID := strconv.FormatInt(cq.From.ID, 10)

	dataStr := decodeCallback(cq.Data)
	if dataStr == "noop" {
		return
	}

	if strings.HasPrefix(dataStr, "chc/") {
		rest := strings.TrimPrefix(dataStr, "chc/")
		parts := strings.SplitN(rest, ":", 2)
		if len(parts) != 2 {
			return
		}
		cb, ok := World.Choices[parts[0]]
		if !ok {
			return
		}
		msg, after := cb(parts[1])
		delete(World.Choices, parts[0])
		editReply(ctx, b, chatID, msgID, msg)
		if after != nil {
			go after()
		}
		return
	}

	if dataStr == "utils|wait" {
		if pl := World.GetPlayerByPlatform(types.PlatformTelegram, tgUID); pl != nil {
			pl.Meta.WaitToHeal = true
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Powiadomię Cię, gdy osiągniesz 100% HP!"})
		}
		return
	}

	if strings.HasPrefix(dataStr, "sk/") || strings.HasPrefix(dataStr, "su|") || strings.HasPrefix(dataStr, "sup|") {
		handleSkillCallback(ctx, b, chatID, msgID, tgUID, dataStr)
		return
	}

	if strings.HasPrefix(dataStr, "shop/") {
		handleShopCallback(ctx, b, chatID, msgID, tgUID, dataStr)
		return
	}

	if strings.HasPrefix(dataStr, "f/") {
		handleFightCallback(ctx, b, chatID, msgID, tgUID, dataStr)
	}
}

func handleShopCallback(ctx context.Context, b *bot.Bot, chatID int64, msgID int, tgUID string, dataStr string) {
	segments := strings.Split(dataStr, "/")
	if len(segments) < 4 {
		return
	}

	switch segments[1] {
	case "show":
		page, _ := strconv.Atoi(segments[2])
		store := data.Shops[uuid.MustParse(segments[3])]
		if store == nil {
			return
		}

		pageStart := (page - 1) * 5
		pageEnd := min(page*5, len(store.Stock))
		pageStock := store.Stock[pageStart:pageEnd]

		fields := make([]types.Field, 0, len(pageStock))
		buttons := make([]types.Button, 0, len(pageStock)+2)
		for idx, stock := range pageStock {
			itemName := data.Items[stock.Item].Name
			fields = append(fields, types.Field{Title: itemName, Description: fmt.Sprintf("Cena: %d", stock.Count)})
			buttons = append(buttons, types.Button{
				Label:    "Kup: " + itemName,
				CustomID: fmt.Sprintf("shop/buy/%s/%d", segments[3], pageStart+idx),
			})
		}
		if page > 1 {
			buttons = append(buttons, types.Button{Label: "◀ Poprzednia", CustomID: fmt.Sprintf("shop/show/%d/%s", page-1, segments[3])})
		}
		if pageEnd < len(store.Stock) {
			buttons = append(buttons, types.Button{Label: "Następna ▶", CustomID: fmt.Sprintf("shop/show/%d/%s", page+1, segments[3])})
		}

		editReply(ctx, b, chatID, msgID, types.Message{
			Embeds: []types.Embed{{
				Title:  "Sklep: " + store.Name,
				Fields: fields,
				Footer: fmt.Sprintf("Strona %d/%d", page, (len(store.Stock)/5)+1),
			}},
			Buttons: buttons,
		})

	case "buy":
		pl := World.GetPlayerByPlatform(types.PlatformTelegram, tgUID)
		if pl == nil {
			return
		}
		store := data.Shops[uuid.MustParse(segments[2])]
		idx, _ := strconv.Atoi(segments[3])
		if store == nil || idx < 0 || idx >= len(store.Stock) {
			return
		}
		stockItem := store.Stock[idx]
		if pl.Inventory.Gold < stockItem.Count {
			sendReply(ctx, b, chatID, types.Message{Content: "Za mało pieniędzy"})
			return
		}
		pl.Inventory.Gold -= stockItem.Count
		item := data.Items[stockItem.Item]
		item.Count = 1
		pl.Inventory.AddItem(&item)
		sendReply(ctx, b, chatID, types.Message{Content: "Zakupiono: " + item.Name})
	}
}

func handleFightCallback(ctx context.Context, b *bot.Bot, chatID int64, msgID int, tgUID string, dataStr string) {
	segments := strings.Split(dataStr, "/")
	if len(segments) < 3 {
		return
	}
	if segments[2] != tgUID {
		return
	}

	pl := World.GetPlayerByPlatform(types.PlatformTelegram, tgUID)
	if pl == nil || pl.Meta.FightInstance == nil {
		return
	}
	fight, exists := World.Fights[*pl.Meta.FightInstance]
	if !exists {
		return
	}

	switch segments[1] {
	case "escape":
		editReply(ctx, b, chatID, msgID, types.Message{Content: "Ucieczka!"})
		fight.PlayerActions <- types.Action{Event: types.ACTION_RUN, Source: pl.GetUUID()}

	case "defend":
		editReply(ctx, b, chatID, msgID, types.Message{Content: "Obrona!"})
		fight.PlayerActions <- types.Action{Event: types.ACTION_DEFEND, Source: pl.GetUUID()}

	case "attack":
		enemies := fight.GetEnemiesFor(pl.GetUUID())
		if len(enemies) == 1 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Zaatakowano!"})
			fight.PlayerActions <- types.Action{Event: types.ACTION_ATTACK, Source: pl.GetUUID(), Target: enemies[0].GetUUID()}
			return
		}
		menuID := uuid.NewString()[:8]
		opts := make([]types.SelectOption, 0, len(enemies))
		for _, e := range enemies {
			opts = append(opts, types.SelectOption{Label: e.GetName(), Value: e.GetUUID().String()})
		}
		World.Choices[menuID] = func(val string) (types.Message, func()) {
			targetUUID := uuid.MustParse(val)
			return types.Message{Content: "Zaatakowano!"}, func() {
				fight.PlayerActions <- types.Action{Event: types.ACTION_ATTACK, Source: pl.GetUUID(), Target: targetUUID}
			}
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Content: "Wybierz cel:",
			Selects: []types.SelectMenu{{CustomId: "chc/" + menuID, Options: opts}},
		})

	case "skill":
		opts := make([]types.SelectOption, 0)
		for _, sk := range pl.Inventory.LevelSkills {
			if pl.CanUseSkill(sk.Skill) && sk.Skill.CanUse(pl, fight) {
				opts = append(opts, types.SelectOption{Label: sk.Skill.GetName(), Value: fmt.Sprintf("l|%d", sk.Skill.GetLevel())})
			}
		}
		for _, cs := range pl.Inventory.CustomSkills {
			if pl.CanUseSkill(cs.Skill) {
				opts = append(opts, types.SelectOption{Label: "✨ " + cs.Skill.GetName(), Value: "c|" + cs.Skill.UUID.String()})
			}
		}
		if pl.Meta.Fury != nil {
			for _, fs := range pl.Meta.Fury.GetSkills() {
				if fs.GetTrigger().Type == types.TRIGGER_ACTIVE && pl.CanUseSkill(fs) {
					opts = append(opts, types.SelectOption{Label: "🔥 " + fs.GetName(), Value: "c|" + fs.GetUUID().String()})
				}
			}
		}
		if len(opts) == 0 {
			sendReply(ctx, b, chatID, types.Message{Content: "Brak dostępnych umiejętności"})
			return
		}
		menuID := uuid.NewString()[:8]
		World.Choices[menuID] = func(selected string) (types.Message, func()) {
			parts := strings.Split(selected, "|")
			isForLevel := parts[0] == "l"
			var lvl int
			var customUUID uuid.UUID
			var trigger types.Trigger

			if isForLevel {
				parsedLvl, err := strconv.Atoi(parts[1])
				if err != nil {
					return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
				}
				skillObj, ok := pl.Inventory.LevelSkills[parsedLvl]
				if !ok {
					return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
				}
				lvl = parsedLvl
				trigger = skillObj.Skill.GetUpgradableTrigger(skillObj.Upgrades)
			} else {
				parsedID, err := uuid.Parse(parts[1])
				if err != nil {
					return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
				}
				cs, ok := pl.Inventory.CustomSkills[parsedID]
				if !ok {
					return types.Message{Content: "Wystąpił nieoczekiwany błąd"}, nil
				}
				customUUID = parsedID
				trigger = cs.Skill.GetTrigger()
			}

			if trigger.Target == nil || trigger.Target.Target == types.TARGET_SELF {
				skipTurn := trigger.Flags&types.FLAG_INSTANT_SKILL == 0
				return types.Message{Content: "Użyto umiejętności!"}, func() {
					fight.PlayerActions <- types.Action{
						Event:       types.ACTION_SKILL,
						Source:      pl.GetUUID(),
						ConsumeTurn: &skipTurn,
						Meta:        types.ActionSkillMeta{IsForLevel: isForLevel, Lvl: lvl, SkillUuid: customUUID},
					}
				}
			}

			var targets []types.Entity
			if trigger.Target.Target&types.TARGET_SELF != 0 {
				targets = append(targets, pl)
			}
			if trigger.Target.Target&types.TARGET_ENEMY != 0 {
				targets = append(targets, fight.GetEnemiesFor(pl.GetUUID())...)
			}
			if trigger.Target.Target&types.TARGET_ALLY != 0 {
				targets = append(targets, fight.GetAlliesFor(pl.GetUUID())...)
			}
			if len(targets) == 0 {
				return types.Message{Content: "Brak celów"}, nil
			}

			if trigger.Target.MaxTargets < 0 || trigger.Target.MaxTargets >= len(targets) {
				targetUUIDs := make([]uuid.UUID, len(targets))
				for i, t := range targets {
					targetUUIDs[i] = t.GetUUID()
				}
				skipTurn := trigger.Flags&types.FLAG_INSTANT_SKILL == 0
				return types.Message{Content: "Użyto umiejętności!"}, func() {
					fight.PlayerActions <- types.Action{
						Event:       types.ACTION_SKILL,
						Source:      pl.GetUUID(),
						Target:      pl.GetUUID(),
						ConsumeTurn: &skipTurn,
						Meta:        types.ActionSkillMeta{IsForLevel: isForLevel, Lvl: lvl, SkillUuid: customUUID, Targets: targetUUIDs},
					}
				}
			}

			deepID := uuid.NewString()[:8]
			tOpts := make([]types.SelectOption, 0, len(targets))
			for _, t := range targets {
				tOpts = append(tOpts, types.SelectOption{Label: t.GetName(), Value: t.GetUUID().String()})
			}
			World.Choices[deepID] = func(tVal string) (types.Message, func()) {
				skipTurn := trigger.Flags&types.FLAG_INSTANT_SKILL == 0
				return types.Message{Content: "Użyto umiejętności!"}, func() {
					fight.PlayerActions <- types.Action{
						Event:       types.ACTION_SKILL,
						Source:      pl.GetUUID(),
						Target:      pl.GetUUID(),
						ConsumeTurn: &skipTurn,
						Meta:        types.ActionSkillMeta{IsForLevel: isForLevel, Lvl: lvl, SkillUuid: customUUID, Targets: []uuid.UUID{uuid.MustParse(tVal)}},
					}
				}
			}
			return types.Message{
				Content: "Wybierz cel umiejętności:",
				Selects: []types.SelectMenu{{CustomId: "chc/" + deepID, Options: tOpts}},
			}, nil
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Content: "Wybierz umiejętność:",
			Selects: []types.SelectMenu{{CustomId: "chc/" + menuID, Options: opts}},
		})

	case "item":
		opts := make([]types.SelectOption, 0)
		for _, it := range pl.Inventory.Items {
			if it.Consume && it.Count > 0 && !it.Hidden {
				opts = append(opts, types.SelectOption{Label: it.Name, Value: it.UUID.String()})
			}
		}
		if len(opts) == 0 {
			sendReply(ctx, b, chatID, types.Message{Content: "Brak przedmiotów do użycia"})
			return
		}
		menuID := uuid.NewString()[:8]
		World.Choices[menuID] = func(itemID string) (types.Message, func()) {
			return types.Message{Content: "Użyto przedmiotu!"}, func() {
				fight.PlayerActions <- types.Action{
					Event:  types.ACTION_ITEM,
					Source: pl.GetUUID(),
					Target: pl.GetUUID(),
					Meta:   types.ActionItemMeta{Item: uuid.MustParse(itemID)},
				}
			}
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Content: "Wybierz przedmiot:",
			Selects: []types.SelectMenu{{CustomId: "chc/" + menuID, Options: opts}},
		})
	}
}

func handleSkillCallback(ctx context.Context, b *bot.Bot, chatID int64, msgID int, tgUID string, dataStr string) {
	pl := World.GetPlayerByPlatform(types.PlatformTelegram, tgUID)
	if pl == nil {
		return
	}

	if strings.HasPrefix(dataStr, "su|") {
		parts := strings.Split(dataStr, "|")
		if len(parts) != 4 {
			return
		}
		pathInt, _ := strconv.Atoi(parts[1])
		lvl, _ := strconv.Atoi(parts[2])
		choice, _ := strconv.Atoi(parts[3])

		err := pl.UnlockSkill(types.SkillPath(pathInt), lvl, choice)
		if err == nil {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Odblokowano umiejętność!"})
			return
		}

		msgText := "Nieznany błąd (odblokowanie umiejętności)"
		switch err.Error() {
		case "PLAYER_LVL_TOO_LOW":
			msgText = "Nie masz wystarczającego poziomu"
		case "SKILL_ALREADY_UNLOCKED":
			msgText = "Umiejętność jest już odblokowana"
		case "SKILL_NOT_FOUND":
			msgText = "Nie znaleziono umiejętności"
		}
		editReply(ctx, b, chatID, msgID, types.Message{Content: msgText})
		return
	}

	if strings.HasPrefix(dataStr, "sup|") {
		parts := strings.Split(dataStr, "|")
		if len(parts) != 3 {
			return
		}
		lvl, _ := strconv.Atoi(parts[1])
		upgrade, _ := strconv.Atoi(parts[2])

		err := pl.UpgradeSkill(lvl, upgrade)
		if err == nil {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Odblokowano ulepszenie!"})
			return
		}

		msgText := "Nieznany błąd (ulepszenie umiejętności)"
		switch err.Error() {
		case "INVALID_UPGRADE":
			msgText = "Nieprawidłowe ulepszenie"
		case "SKILL_NOT_FOUND":
			msgText = "Nie znaleziono umiejętności"
		case "UPGRADE_ALREADY_UNLOCKED":
			msgText = "Ulepszenie zostało już odblokowane"
		case "NO_ACTIONS_AVAILABLE":
			msgText = "Wszystkie akcje zostały już wykorzystane"
		}
		editReply(ctx, b, chatID, msgID, types.Message{Content: msgText})
		return
	}

	switch {
	case strings.HasPrefix(dataStr, "craft/"):
		if msg, ok := World.HandleCraftAction(pl, dataStr); ok {
			editReply(ctx, b, chatID, msgID, msg)
		}

	case strings.HasPrefix(dataStr, "fury/"):
		if msg, ok := World.HandleFuryAction(pl, dataStr); ok {
			editReply(ctx, b, chatID, msgID, msg)
		}

	case dataStr == "sk/show":
		if len(pl.Inventory.LevelSkills) == 0 && len(pl.Inventory.CustomSkills) == 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Brak odblokowanych umiejętności."})
			return
		}
		lvls := make([]int, 0, len(pl.Inventory.LevelSkills))
		for lvl := range pl.Inventory.LevelSkills {
			lvls = append(lvls, lvl)
		}
		slices.Sort(lvls)

		fields := make([]types.Field, 0, len(lvls)+len(pl.Inventory.CustomSkills))
		for _, lvl := range lvls {
			info := pl.Inventory.LevelSkills[lvl]
			name := info.Skill.GetName()
			if types.HasFlag(info.Skill.GetTrigger().Flags, types.FLAG_INSTANT_SKILL) {
				name = "⚡ " + name
			}
			if types.HasFlag(info.Skill.GetTrigger().Flags, types.FLAG_IGNORE_CC) {
				name = "[Anty-CC] " + name
			}
			if cd := info.Skill.GetCooldown(info.Upgrades); cd != 0 {
				name = fmt.Sprintf("%s (CD:%d)", name, cd)
			}
			fields = append(fields, types.Field{
				Title:       fmt.Sprintf("Lvl %d — %s", lvl, name),
				Description: fmt.Sprintf("`%s`\n%s", inventory.FormatSkillMetaHeader(info.Skill, info.Upgrades), info.Skill.GetUpgradableDescription(info.Upgrades)),
			})
		}
		for _, cs := range pl.Inventory.CustomSkills {
			fields = append(fields, types.Field{
				Title:       fmt.Sprintf("✨ %s (CD:%d, Mana:%d)", cs.Skill.Name, cs.Skill.CD, cs.Skill.Cost),
				Description: cs.Skill.Description,
			})
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Embeds: []types.Embed{{Title: "Twoje umiejętności", Fields: fields}},
		})

	case dataStr == "sk/unlock":
		if pl.GetAvailableSkillActions() <= 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Posiadasz za mało punktów akcji"})
			return
		}
		buttons := make([]types.Button, 0)
		for lvl := 1; lvl <= pl.XP.Level; lvl++ {
			if _, unlocked := pl.Inventory.LevelSkills[lvl]; unlocked {
				continue
			}
			hasAny := false
			for _, tree := range inventory.AVAILABLE_SKILLS {
				if len(tree[lvl]) > 0 {
					hasAny = true
					break
				}
			}
			if hasAny {
				buttons = append(buttons, types.Button{
					Label:    fmt.Sprintf("Lvl %d", lvl),
					CustomID: fmt.Sprintf("sk/unlock/%d", lvl),
				})
			}
		}
		if len(buttons) == 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Brak dostępnych umiejętności do odblokowania."})
			return
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Content: "Wybierz poziom umiejętności do odblokowania:",
			Buttons: buttons,
		})

	case strings.HasPrefix(dataStr, "sk/unlock/"):
		lvl, _ := strconv.Atoi(strings.TrimPrefix(dataStr, "sk/unlock/"))
		if _, exists := pl.Inventory.LevelSkills[lvl]; exists {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Odblokowano już umiejętność na tym poziomie"})
			return
		}

		fields := make([]types.Field, 0)
		buttons := make([]types.Button, 0)

		if lvl%10 == 0 {
			path := pl.GetSkillPath()
			for idx, skill := range inventory.AVAILABLE_SKILLS[path][lvl] {
				fields = append(fields, types.Field{
					Title:       fmt.Sprintf("[%d] %s", idx+1, skill.GetName()),
					Description: fmt.Sprintf("`%s`\n%s", inventory.FormatSkillMetaHeader(skill, 0), skill.GetDescription()),
				})
				buttons = append(buttons, types.Button{
					Label:    fmt.Sprintf("[%d] %s", idx+1, skill.GetName()),
					CustomID: fmt.Sprintf("su|%d|%d|%d", path, lvl, idx),
				})
			}
		} else {
			for _, skillTree := range inventory.AVAILABLE_SKILLS {
				skills, exists := skillTree[lvl]
				if !exists {
					continue
				}
				for idx, skill := range skills {
					var upg strings.Builder
					for _, u := range skill.GetUpgrades() {
						upg.WriteString("\n- " + u.Description)
					}
					fields = append(fields, types.Field{
						Title:       skill.GetName(),
						Description: fmt.Sprintf("`%s`\n%s\nUlepszenia:%s", inventory.FormatSkillMetaHeader(skill, 0), skill.GetDescription(), upg.String()),
					})
					buttons = append(buttons, types.Button{
						Label:    skill.GetName(),
						CustomID: fmt.Sprintf("su|%d|%d|%d", skill.GetPath(), skill.GetLevel(), idx),
					})
				}
			}
		}

		if len(buttons) == 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Nie znaleziono umiejętności dla tego poziomu"})
			return
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Embeds:  []types.Embed{{Title: fmt.Sprintf("Odblokuj umiejętność (Lvl %d)", lvl), Fields: fields}},
			Buttons: buttons,
		})

	case dataStr == "sk/upgrade":
		if pl.GetAvailableSkillActions() <= 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Posiadasz za mało punktów akcji"})
			return
		}
		lvls := make([]int, 0, len(pl.Inventory.LevelSkills))
		for lvl := range pl.Inventory.LevelSkills {
			if len(availableSkillUpgrades(pl, lvl)) > 0 {
				lvls = append(lvls, lvl)
			}
		}
		slices.Sort(lvls)
		if len(lvls) == 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Brak dostępnych ulepszeń."})
			return
		}
		buttons := make([]types.Button, 0, len(lvls))
		for _, lvl := range lvls {
			buttons = append(buttons, types.Button{
				Label:    fmt.Sprintf("Lvl %d: %s", lvl, pl.Inventory.LevelSkills[lvl].Skill.GetName()),
				CustomID: fmt.Sprintf("sk/upgrade/%d", lvl),
			})
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Content: "Wybierz umiejętność do ulepszenia:",
			Buttons: buttons,
		})

	case strings.HasPrefix(dataStr, "sk/upgrade/"):
		lvl, _ := strconv.Atoi(strings.TrimPrefix(dataStr, "sk/upgrade/"))
		availableUpgrades := availableSkillUpgrades(pl, lvl)
		if len(availableUpgrades) == 0 {
			editReply(ctx, b, chatID, msgID, types.Message{Content: "Nie masz dostępnych ulepszeń"})
			return
		}
		fields := make([]types.Field, 0, len(availableUpgrades))
		buttons := make([]types.Button, 0, len(availableUpgrades))
		for idx, upgrade := range availableUpgrades {
			fields = append(fields, types.Field{
				Title:       fmt.Sprintf("Ulepszenie %d", idx+1),
				Description: upgrade.Description,
			})
			buttons = append(buttons, types.Button{
				Label:    fmt.Sprintf("Ulepsz %d", idx+1),
				CustomID: fmt.Sprintf("sup|%d|%d", lvl, idx),
			})
		}
		editReply(ctx, b, chatID, msgID, types.Message{
			Embeds:  []types.Embed{{Title: fmt.Sprintf("Ulepsz umiejętność (Lvl %d)", lvl), Fields: fields}},
			Buttons: buttons,
		})
	}
}

func availableSkillUpgrades(pl *player.Player, lvl int) []types.PlayerSkillUpgrade {
	skillInfo, exists := pl.Inventory.LevelSkills[lvl]
	if !exists {
		return nil
	}
	upgrades := skillInfo.Skill.GetUpgrades()
	available := make([]types.PlayerSkillUpgrade, 0, len(upgrades))
	for idx, upgrade := range upgrades {
		if !inventory.HasUpgrade(skillInfo.Upgrades, idx+1) {
			available = append(available, upgrade)
		}
	}
	return available
}
