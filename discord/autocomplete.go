package discord

import (
	"sao/data"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
)

func AutocompleteHandler(event *events.AutocompleteInteractionCreate) {
	switch event.Data.CommandName {
	case "travel":
		focused := event.Data.Focused()
		query := strings.ToLower(focused.String())
		choices := make([]discord.AutocompleteChoice, 0)
		playerChar := World.GetPlayer(event.User().ID.String())

		isFloorUnlocked := func(floorName string) bool {
			floor, ok := data.FloorMap[floorName]
			if !ok {
				return false
			}
			if playerChar != nil {
				return playerChar.Meta.HasFloorUnlocked(floor)
			}
			return floor.Unlocked
		}

		switch focused.Name {
		case "piętro":
			for _, floor := range data.FloorMap {
				if !isFloorUnlocked(floor.Name) {
					continue
				}
				if strings.Contains(strings.ToLower(floor.Name), query) {
					choices = append(choices, discord.AutocompleteChoiceString{
						Name:  floor.Name,
						Value: floor.Name,
					})
				}
				if len(choices) == 25 {
					break
				}
			}
		case "lokacja":
			selectedFloor, hasFloor := event.Data.OptString("piętro")

			for _, floor := range data.FloorMap {
				if !isFloorUnlocked(floor.Name) {
					continue
				}
				if hasFloor && selectedFloor != "" && floor.Name != selectedFloor {
					continue
				}
				for _, loc := range floor.Locations {
					if !loc.Unlocked {
						continue
					}
					if strings.Contains(strings.ToLower(loc.Name), query) {
						choices = append(choices, discord.AutocompleteChoiceString{
							Name:  loc.Name,
							Value: loc.Name,
						})
					}
					if len(choices) == 25 {
						break
					}
				}
				if len(choices) == 25 {
					break
				}
			}
		}

		event.AutocompleteResult(choices)
	}
}
