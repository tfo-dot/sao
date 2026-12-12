package discord

import (
	"sao/types"
	"time"

	"github.com/disgoorg/disgo/discord"
)

func renderEmbed(e types.Embed) discord.Embed {
	embed := discord.NewEmbed()

	if e.Title != "" {
		embed = embed.WithTitle(e.Title)
	}
	if e.Description != "" {
		embed = embed.WithDescription(e.Description)
	}
	if e.Author != "" {
		embed = embed.WithAuthorName(e.Author)
	}
	if e.Footer != "" {
		embed = embed.WithFooterText(e.Footer)
	}

	for _, f := range e.Fields {
		embed = embed.AddField(f.Title, f.Description, f.Inline)
	}

	return embed
}

func renderComponents(msg types.Message) []discord.LayoutComponent {
	components := make([]discord.LayoutComponent, 0)

	if len(msg.Buttons) > 0 {
		for i := 0; i < len(msg.Buttons); i += 5 {
			end := min(i+5, len(msg.Buttons))
			row := make([]discord.InteractiveComponent, 0, end-i)

			for _, b := range msg.Buttons[i:end] {
				var btn discord.ButtonComponent
				switch b.Style {
				case types.ButtonSecondary:
					btn = discord.NewSecondaryButton(b.Label, b.CustomID)
				case types.ButtonDanger:
					btn = discord.NewDangerButton(b.Label, b.CustomID)
				default:
					btn = discord.NewPrimaryButton(b.Label, b.CustomID)
				}
				if b.Disabled {
					btn = btn.WithDisabled(true)
				}
				row = append(row, btn)
			}

			components = append(components, discord.NewActionRow(row...))
		}
	}

	for _, s := range msg.Selects {
		options := make([]discord.StringSelectMenuOption, 0, len(s.Options))
		for _, opt := range s.Options {
			o := discord.NewStringSelectMenuOption(opt.Label, opt.Value)
			if opt.Description != "" {
				o = o.WithDescription(opt.Description)
			}
			options = append(options, o)
		}

		maxValues := s.MaxValues
		if maxValues <= 0 {
			maxValues = 1
		}

		menu := discord.NewStringSelectMenu(s.CustomId, s.Placeholder).
			WithMaxValues(maxValues).
			AddOptions(options...)

		components = append(components, discord.NewActionRow(menu))
	}

	return components
}

// RenderMessageCreate translates a platform-agnostic types.Message into a Discord MessageCreate.
func RenderMessageCreate(msg types.Message) discord.MessageCreate {
	out := discord.NewMessageCreate()

	if msg.Content != "" {
		out = out.WithContent(msg.Content)
	}

	if len(msg.Embeds) > 0 {
		embeds := make([]discord.Embed, 0, len(msg.Embeds))
		for _, e := range msg.Embeds {
			embeds = append(embeds, renderEmbed(e))
		}
		out = out.WithEmbeds(embeds...)
	}

	if components := renderComponents(msg); len(components) > 0 {
		out = out.WithComponents(components...)
	}

	return out
}

// RenderMessageUpdate translates a platform-agnostic types.Message into a Discord MessageUpdate.
func RenderMessageUpdate(msg types.Message) discord.MessageUpdate {
	out := discord.NewMessageUpdate().WithContent(msg.Content)

	if len(msg.Embeds) > 0 {
		embeds := make([]discord.Embed, 0, len(msg.Embeds))
		for _, e := range msg.Embeds {
			embeds = append(embeds, renderEmbed(e))
		}
		out = out.WithEmbeds(embeds...)
	} else {
		out = out.ClearEmbeds()
	}

	if components := renderComponents(msg); len(components) > 0 {
		out = out.WithComponents(components...)
	} else {
		out = out.ClearComponents()
	}

	return out
}

var Outbound = make(chan types.OutbundMessage, 50)

func worldMessageListener() {
	bufferManager := NewMessageBufferManager(500 * time.Millisecond)

	for msg := range Outbound {
		bufferManager.Add(DiscordMessageStruct{
			ChannelID:      msg.ChannelId,
			MessageContent: RenderMessageCreate(msg.Message),
			DM:             msg.DM,
		})
	}
}
