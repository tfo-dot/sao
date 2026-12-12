package main

import (
	"os"
	"os/signal"
	"sao/discord"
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

	go func() {
		for msg := range world.MessageChannel {
			switch msg.Platform {
			case types.PlatformDiscord:
				discord.Outbound <- msg
			}
		}
	}()

	go discord.StartClient()

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
}
