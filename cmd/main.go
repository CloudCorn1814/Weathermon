package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"

	"Weathermon/internal/fetch"
	"Weathermon/internal/formatter"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("TELEGRAM_APITOKEN"))
	if err != nil {
		panic(err)
	}

	bot.Debug = true

	updateConfig := tgbotapi.NewUpdate(0)
	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}
		if update.Message.Text == "/start" {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Приветик! Хорошоего вам дня! Жду вашу геолокацию!")
			bot.Send(msg)
			continue
		}
		if update.Message.Location == nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, отправьте корректную геолокацию! Без неё я ничего не вижу...")
			bot.Send(msg)
			continue
		}

		wth, err := fetch.WeatherQuery(update.Message.Location.Latitude, update.Message.Location.Longitude)
		if err != nil {
			log.Printf("fetch error: %s", err)
			continue
		}

		formatResponse := formatter.WrapResponse(wth)

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, formatResponse)

		bot.Send(msg)
	}
}
