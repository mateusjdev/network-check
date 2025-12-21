package internal

import (
	"gopkg.in/telebot.v3"
)

type telegramListener struct {
	Level  LogLevel
	bot    *telebot.Bot
	chatId int64
}

func NewTelegramListener(level LogLevel, token string, chatId int64) (MessageListener, error) {
	pref := telebot.Settings{
		Token: token,
	}
	// TODO: If error, try again (connection reset by peer)
	bot, err := telebot.NewBot(pref)
	if err != nil {
		return nil, err
	}
	return telegramListener{
		Level:  level,
		bot:    bot,
		chatId: chatId,
	}, nil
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
