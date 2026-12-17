package world

import (
	"fmt"
	"sao/data"
	"sao/player"
	"sao/types"
	"sao/world/fury"
	"sort"
	"strconv"
	"strings"
)

func (w *World) BuildCraftMessage(p *player.Player, status string) types.Message {
	fields := make([]types.Field, 0, len(data.CraftRecipes))
	buttons := make([]types.Button, 0, len(data.CraftRecipes))

	for _, item := range data.CraftRecipes {
		ingText, canCraft := FormatRecipeIngredients(p, item)
		cnt := max(1, item.RecipeCount)
		fields = append(fields, types.Field{
			Title:       fmt.Sprintf("%s x%d", item.Name, cnt),
			Description: ingText,
		})
		buttons = append(buttons, types.Button{
			Label:    "Wykuj: " + item.Name,
			CustomID: "craft/" + item.UUID.String(),
			Style:    types.ButtonPrimary,
			Disabled: !canCraft,
		})
	}

	desc := "Wybierz przedmiot do wykucia z zebranych materiałów:"
	if status != "" {
		desc = status + "\n\n" + desc
	}

	return types.Message{
		Embeds: []types.Embed{{
			Title:       "Kuźnia i Crafting",
			Description: desc,
			Fields:      fields,
		}},
		Buttons: buttons,
	}
}

func (w *World) HandleCraftAction(p *player.Player, customID string) (types.Message, bool) {
	if !strings.HasPrefix(customID, "craft/") {
		return types.Message{}, false
	}
	recipeID := strings.TrimPrefix(customID, "craft/")
	msg, _ := w.CraftItem(p, recipeID)
	return w.BuildCraftMessage(p, msg), true
}

func (w *World) BuildFuryMessage(p *player.Player, status string) types.Message {
	if p.Meta.Fury == nil {
		ids := fury.ListStarterIDs()
		fields := make([]types.Field, 0, len(ids))
		buttons := make([]types.Button, 0, len(ids))

		for _, id := range ids {
			f, ok := fury.NewFuryByID(id, &p.Meta.OwnUUID)
			if !ok {
				continue
			}
			fields = append(fields, types.Field{
				Title:       fmt.Sprintf("%s (%s | %s)", f.Name, f.Order, f.Class),
				Description: f.Description,
			})
			buttons = append(buttons, types.Button{
				Label:    "Pakt: " + f.Name,
				CustomID: "fury/pick/" + id,
				Style:    types.ButtonPrimary,
			})
		}

		desc := "Nie masz jeszcze Furii. Możesz zawrzeć **permanentny** pakt z jedną ze startowych Furii (1 na postać):"
		if status != "" {
			desc = status + "\n\n" + desc
		}
		return types.Message{
			Embeds: []types.Embed{{
				Title:       "Furie — Wybór Paktu",
				Description: desc,
				Fields:      fields,
			}},
			Buttons: buttons,
		}
	}

	f := p.Meta.Fury
	tierName := ""
	if f.CurrentTier > 0 && f.CurrentTier <= len(f.Tiers) {
		tierName = f.Tiers[f.CurrentTier-1].Name
	}

	stats := f.GetStats()
	statNames := make([]string, 0, len(stats))
	for st, val := range stats {
		if val == 0 {
			continue
		}
		label := types.StatToString[st]
		if label == "" {
			label = fmt.Sprintf("Stat#%d", st)
		}
		statNames = append(statNames, fmt.Sprintf("%s: +%d", label, val))
	}
	sort.Strings(statNames)
	statsText := "Brak"
	if len(statNames) > 0 {
		statsText = strings.Join(statNames, ", ")
	}

	fields := []types.Field{
		{
			Title:       fmt.Sprintf("Tier %d/%d — %s", f.CurrentTier, fury.MaxTiers, tierName),
			Description: fmt.Sprintf("Poziom: **%d/%d** | XP: **%d/%d**\nZakon: %s | Klasa: %s", f.XP.LVL, f.MaxLevelForCurrentTier(), f.XP.XP, f.NextLvlXPGauge(), f.Order, f.Class),
		},
		{
			Title:       "Bonusy statystyk",
			Description: statsText,
		},
	}

	buttons := make([]types.Button, 0)

	if varTier := f.NeedsVariantChoice(); varTier != nil {
		var varLines []string
		for idx, v := range varTier.Variants {
			varLines = append(varLines, fmt.Sprintf("• **%s** — %s", v.Name, v.Description))
			buttons = append(buttons, types.Button{
				Label:    v.Name,
				CustomID: fmt.Sprintf("fury/var/%d/%d", varTier.Tier, idx),
				Style:    types.ButtonPrimary,
			})
		}
		fields = append(fields, types.Field{
			Title:       fmt.Sprintf("Wybierz wariant (Tier %d)", varTier.Tier),
			Description: strings.Join(varLines, "\n"),
		})
	}

	if next := f.NextTier(); next != nil {
		reqParts := make([]string, 0, len(next.RequiredItems)+1)
		reqLvl := f.MaxLevelForCurrentTier()
		canUpgrade := f.XP.LVL >= reqLvl
		reqParts = append(reqParts, fmt.Sprintf("Poziom Furii (%d/%d)", f.XP.LVL, reqLvl))

		itemNames := make([]string, 0, len(next.RequiredItems))
		for name := range next.RequiredItems {
			itemNames = append(itemNames, name)
		}
		sort.Strings(itemNames)
		for _, name := range itemNames {
			need := next.RequiredItems[name]
			have := p.Inventory.CountItemByName(name)
			if have < need {
				canUpgrade = false
			}
			reqParts = append(reqParts, fmt.Sprintf("%s (%d/%d)", name, have, need))
		}
		fields = append(fields, types.Field{
			Title:       fmt.Sprintf("Awans na Tier %d — %s", next.Tier, next.Name),
			Description: strings.Join(reqParts, "\n"),
		})
		buttons = append(buttons, types.Button{
			Label:    fmt.Sprintf("Awansuj na Tier %d", next.Tier),
			CustomID: "fury/upgrade",
			Style:    types.ButtonPrimary,
			Disabled: !canUpgrade,
		})
	}

	desc := f.Description
	if status != "" {
		desc = status + "\n\n" + desc
	}

	return types.Message{
		Embeds: []types.Embed{{
			Title:       "Furia: " + f.Name,
			Description: desc,
			Fields:      fields,
		}},
		Buttons: buttons,
	}
}

func (w *World) HandleFuryAction(p *player.Player, customID string) (types.Message, bool) {
	switch {
	case strings.HasPrefix(customID, "fury/pick/"):
		if p.Meta.Fury != nil {
			return w.BuildFuryMessage(p, "Masz już przypisaną Furię!"), true
		}
		id := strings.TrimPrefix(customID, "fury/pick/")
		f, ok := fury.NewFuryByID(id, &p.Meta.OwnUUID)
		if !ok {
			return w.BuildFuryMessage(p, "Nie znaleziono Furii."), true
		}
		p.Meta.Fury = f
		return w.BuildFuryMessage(p, fmt.Sprintf("✨ Zawarto pakt z **%s**!", f.Name)), true

	case customID == "fury/upgrade":
		msg, _ := p.UpgradeFuryTier()
		return w.BuildFuryMessage(p, msg), true

	case strings.HasPrefix(customID, "fury/var/"):
		if p.Meta.Fury == nil {
			return w.BuildFuryMessage(p, "Nie masz Furii."), true
		}
		parts := strings.Split(strings.TrimPrefix(customID, "fury/var/"), "/")
		if len(parts) != 2 {
			return w.BuildFuryMessage(p, "Nieprawidłowy wybór wariantu."), true
		}
		tierNum, _ := strconv.Atoi(parts[0])
		idx, _ := strconv.Atoi(parts[1])
		if p.Meta.Fury.SelectVariant(tierNum, idx) {
			return w.BuildFuryMessage(p, "✅ Wybrano wariant Furii!"), true
		}
		return w.BuildFuryMessage(p, "Nie można wybrać tego wariantu."), true
	}

	return types.Message{}, false
}
