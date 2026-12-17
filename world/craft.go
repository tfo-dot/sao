package world

import (
	"fmt"
	"sao/data"
	"sao/player"
	"sao/types"
	"strings"
)

func FormatRecipeIngredients(p *player.Player, item types.PlayerItem) (string, bool) {
	canCraft := true
	parts := make([]string, 0, len(item.Recipe))
	for _, ing := range item.Recipe {
		have := p.Inventory.CountItemByName(ing.ItemName)
		if have < ing.Count {
			canCraft = false
		}
		parts = append(parts, fmt.Sprintf("%s (%d/%d)", ing.ItemName, have, ing.Count))
	}
	return strings.Join(parts, ", "), canCraft
}

func (w *World) CraftItem(p *player.Player, itemUUID string) (string, bool) {
	for _, baseItem := range data.CraftRecipes {
		if baseItem.UUID.String() != itemUUID {
			continue
		}
		for _, ing := range baseItem.Recipe {
			if p.Inventory.CountItemByName(ing.ItemName) < ing.Count {
				return fmt.Sprintf("Brakuje materiałów: %s (masz %d/%d).", ing.ItemName, p.Inventory.CountItemByName(ing.ItemName), ing.Count), false
			}
		}
		for _, ing := range baseItem.Recipe {
			p.Inventory.ConsumeItemByName(ing.ItemName, ing.Count)
		}
		newItem := baseItem
		newItem.Count = max(1, baseItem.RecipeCount)
		p.Inventory.AddItem(&newItem)
		return fmt.Sprintf("🔨 Wykuto: **%s x%d**!", baseItem.Name, newItem.Count), true
	}
	return "Nieznana receptura.", false
}
