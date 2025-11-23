package internal

import (
	"time"

	"gopkg.in/telebot.v3"
)

type telegramListener struct {
	Level  LogLevel
	bot    *telebot.Bot
	chatId int64
}

func NewTelegramListener(level LogLevel, token string, chatId int64) MessageListener {
	pref := telebot.Settings{
		Token: token,
		Poller: &telebot.LongPoller{
			Timeout: 10 * time.Second,
			Limit:   3,
		},
	}
	bot, err := telebot.NewBot(pref)
	if err != nil {
		panic(err)
	}
	return telegramListener{
		Level:  level,
		bot:    bot,
		chatId: chatId,
	}
}

func (listener telegramListener) Notify(mensagem string) {
	chat, err := listener.bot.ChatByID(listener.chatId)
	if err != nil {
		panic(err)
	}
	listener.bot.Send(chat, mensagem)
}

func (listener telegramListener) GetLogLevel() LogLevel {
	return listener.Level
}
