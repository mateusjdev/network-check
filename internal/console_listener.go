package internal

import "fmt"

type consoleListener struct {
	Level LogLevel
}

func NewConsoleListener(level LogLevel) MessageListener {
	return consoleListener{
		Level: level,
	}
}

func (listener consoleListener) Notify(mensagem string) {
	fmt.Println(mensagem)
}

func (listener consoleListener) GetLogLevel() LogLevel {
	return listener.Level
}
