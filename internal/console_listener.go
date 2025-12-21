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

func (listener consoleListener) Notify(mensagem string) error {
	fmt.Println(mensagem)
	return nil
}

func (listener consoleListener) GetLogLevel() LogLevel {
	return listener.Level
}
