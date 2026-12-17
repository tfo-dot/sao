package discord

import "github.com/disgoorg/disgo/discord"

var DISCORD_COMMANDS = []discord.ApplicationCommandCreate{
	discord.SlashCommandCreate{
		Name:        "pomoc",
		Description: "Pokaż listę komend i jak zacząć",
	},
	discord.SlashCommandCreate{
		Name:        "mapa",
		Description: "Pokaż dostępne piętra i lokacje",
	},
	discord.SlashCommandCreate{
		Name:        "craft",
		Description: "Kuźnia — wykuj relikty i materiały dla Furii",
	},
	discord.SlashCommandCreate{
		Name:        "furia",
		Description: "Zarządzaj swoją Furią, Tierami i wariantami",
	},
	discord.SlashCommandCreate{
		Name:        "link",
		Description: "Połącz konto Discord z Telegramem",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionString{
				Name:        "kod",
				Description: "Kod wygenerowany na Telegramie",
				Required:    false,
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "travel",
		Description: "Podróżuj do wybranej lokacji",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionString{
				Name:         "piętro",
				Description:  "Piętro docelowe",
				Required:     true,
				Autocomplete: true,
			},
			discord.ApplicationCommandOptionString{
				Name:         "lokacja",
				Description:  "Lokacja docelowa",
				Required:     true,
				Autocomplete: true,
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "create",
		Description: "Stwórz postać",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionString{
				Name:        "nazwa",
				Description: "Nazwa postaci",
				Required:    true,
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "info",
		Description: "Informacje o postaci",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionUser{
				Name:        "gracz",
				Description: "Gracz",
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "skill",
		Description: "Zarządzaj umiejętnościami",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{
				Name:        "pokaż",
				Description: "Pokaż umiejętności",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionUser{
						Name:        "gracz",
						Description: "Gracz",
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "odblokuj",
				Description: "Odblokuj umiejętność",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionInt{
						Name:        "lvl",
						Description: "Umiejętność którego chcesz odblokować",
						Required:    true,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "ulepsz",
				Description: "Ulepsz umiejętność",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionInt{
						Name:        "lvl",
						Description: "Umiejętność którą chcesz ulepszyć",
						Required:    true,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "import",
				Description: "Importuj własną umiejętność z kreatora",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionString{
						Name:        "kod",
						Description: "Kod umiejętności (SAO1:...)",
						Required:    true,
					},
				},
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "plecak",
		Description: "Zarządzaj ekwipunkiem",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{
				Name:        "pokaż",
				Description: "Pokaż ekwipunek",
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "szukaj",
		Description: "Szukaj zajęcia",
	},
	discord.SlashCommandCreate{
		Name:        "party",
		Description: "Zarządzaj party",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{
				Name:        "pokaż",
				Description: "Pokaż party",
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "zapros",
				Description: "Zaproś do party",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionUser{
						Name:        "gracz",
						Description: "Gracz",
						Required:    true,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "wyrzuć",
				Description: "Wyrzuć z party",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionUser{
						Name:        "gracz",
						Description: "Gracz",
						Required:    true,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "opuść",
				Description: "Opuść party",
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "zmień",
				Description: "Zmień rolę",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionUser{
						Name:        "gracz",
						Description: "Gracz",
						Required:    true,
					},
					discord.ApplicationCommandOptionString{
						Name:        "rola",
						Description: "Rola",
						Required:    true,
						Choices: []discord.ApplicationCommandOptionChoiceString{
							{
								Name:  "Lider",
								Value: "Lider",
							},
							{
								Name:  "DPS",
								Value: "DPS",
							},
							{
								Name:  "Support",
								Value: "Support",
							},
							{
								Name:  "Tank",
								Value: "Tank",
							},
						},
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "rozwiąż",
				Description: "Rozwiąż party",
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "sklep",
		Description: "Zarządzaj sklepami",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{
				Name:        "pokaż",
				Description: "Pokazuje sklepy w danej lokalizacji",
			},
		},
	},
}

func MessageContent(content string, ephemeral bool) discord.MessageCreate {
	return discord.NewMessageCreate().WithContent(content).WithEphemeral(ephemeral)
}

func MessageEmbed(embeds ...discord.Embed) discord.MessageCreate {
	return discord.NewMessageCreate().AddEmbeds(embeds...)
}

type LevelField struct {
	Level int
	Field discord.EmbedField
}
