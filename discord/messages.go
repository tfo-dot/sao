package discord

import "github.com/disgoorg/disgo/discord"

var noCharMessage = discord.
	NewMessageCreate().
	WithContent("Nie znaleziono postaci...").
	WithEphemeral(true)

var fightNotYoursMessage = discord.
	NewMessageCreate().
	WithContent("To nie twoja walka...").
	WithEphemeral(true)

var fightAlreadyEndedMessage = discord.
	NewMessageCreate().
	WithContent("Walka zakończona").
	WithEphemeral(true)

var notYourTurnMessage = discord.
	NewMessageCreate().
	WithContent("Nie twoja tura!").
	WithEphemeral(true)

var transactionArleadyAccepted = discord.
	NewMessageCreate().
	WithContent("Transakcja już została zaakceptowana").
	WithEphemeral(true)

var noTransaction = discord.
	NewMessageCreate().
	WithContent("Transakcja nie istnieje").
	WithEphemeral(true)

var alreadyInParty = discord.
	NewMessageCreate().
	WithContent("Jesteś już w party").
	WithEphemeral(true)

var unknownError = discord.
	NewMessageCreate().
	WithContent("Wystapił nieoczekiwany błąd").
	WithEphemeral(true)

var messageUpdateClearComponents = discord.NewMessageUpdate().ClearComponents()

var helpMessage = discord.NewMessageCreate().
	AddEmbeds(
		discord.NewEmbed().
			WithTitle("SAO - Pomoc").
			WithDescription("Witaj w świecie SAO! Poniżej znajdziesz podstawowe komendy potrzebne do gry:").
			AddField(
				"Jak zacząć",
				"1. Użyj `/create nazwa:<imię>`, aby stworzyć postać.\n"+
					"2. Sprawdź swoją postać i obecną lokację przez `/info`.\n"+
					"3. Przenieś się do innej strefy przez `/travel` (miasta mają sklepy, strefy poza miastem — przeciwników).\n"+
					"4. Użyj `/szukaj` poza miastem, aby rozpocząć walkę, lub `/sklep pokaż` w mieście, aby zrobić zakupy.",
				false,
			).
			AddField(
				"Postać i umiejętności",
				"`/create` — utwórz swoją postać\n"+
					"`/info` — statystyki, HP, lokacja i status postaci\n"+
					"`/plecak pokaż` — ekwipunek i używanie/zakładanie przedmiotów\n"+
					"`/skill pokaż` — lista odblokowanych umiejętności\n"+
					"`/skill odblokuj` / `/skill ulepsz` — odblokuj lub ulepsz umiejętność za poziom",
				false,
			).
			AddField(
				"Świat i walka",
				"`/mapa` — podgląd dostępnych pięter i lokacji\n"+
					"`/travel` — podróż na wybrane piętro i lokację\n"+
					"`/szukaj` — szukaj przeciwników w aktualnej lokacji (poza miastem)\n"+
					"`/sklep pokaż` — pokaż sklepy dostępne w aktualnej lokacji",
				false,
			).
			AddField(
				"Party",
				"`/party pokaż` — podgląd drużyny\n"+
					"`/party zapros` / `/party wyrzuć` / `/party opuść` — zarządzanie składem\n"+
					"`/party zmień` — zmiana roli (Lider, DPS, Support, Tank)\n"+
					"`/party rozwiąż` — rozwiązanie drużyny",
				false,
			).
			AddField(
				"Statystyki",
				"`AD` — obrażenia fizyczne | `AP` — moc umiejętności\n"+
					"`DEF` — pancerz (redukcja fiz.) | `MR` — odporność na magię\n"+
					"`SPD` — szybkość (częstość tur) | `AGL` — zwinność i uniki\n"+
					"`HP` / `MP` — zdrowie / mana | `Wampiryzm` — leczenie z obrażeń",
				false,
			),
	).
	WithEphemeral(true)
