package main

import (
	"context"
	"os"
	"os/signal"
	"sao/data"
	"sao/discord"
	"sao/telegram"
	"sao/types"
	"sao/world"
	"syscall"
)

func main() {
	world := world.CreateWorld()

	err := world.LoadBackup()

	if err != nil {
		panic(err)
	}

	go world.StartClock()

	discord.World = &world
	telegram.World = &world

	go func() {
		for msg := range world.MessageChannel {
			switch msg.Platform {
			case types.PlatformDiscord:
				discord.Outbound <- msg
			case types.PlatformTelegram:
				telegram.Outbound <- msg
			}
		}
	}()

	go discord.StartClient()

	if data.Config.TelegramToken != "" {
		go telegram.StartClient(context.Background(), data.Config.TelegramToken)
	}

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
}
