package data

import (
	"encoding/json"
	"os"
)

var Config AppConfig = ReadConfig()

type AppConfig struct {
	Token            string
	TelegramToken    string
	Owner            string
	BackupLocation   string
	GameDataLocation string
	Emote            string
	//Should be changed to remove the use for log channel
	LogChannelID     string
}

func ReadConfig() AppConfig {
	rawConfig, err := os.ReadFile("config.json")

	if err != nil {
		panic(err)
	}

	var config AppConfig

	err = json.Unmarshal(rawConfig, &config)

	if err != nil {
		panic(err)
	}

	return config
}
