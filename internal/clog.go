package internal

import "fmt"

var LevelEmojis = []string{
	"💀",  // 0 Emergency
	"🚨",  // 1 Alert
	"🔥",  // 2 Critical
	"❌",  // 3 Error
	"⚠️", // 4 Warning
	"🔔",  // 5 Notice
	"ℹ️", // 6 Informational
	"🐛",  // 7 Debug
}

type LogLevel int

const (
	EmergencyLevel LogLevel = iota
	AlertLevel
	CriticalLevel
	ErrorLevel
	WarningLevel
	NoticeLevel
	InformationalLevel
	DebugLevel
)

func EmojiForLevel(logLevel LogLevel) string {
	switch logLevel {
	case 0:
		return "💀"
	case 1:
		return "🚨"
	case 2:
		return "🔥"
	case 3:
		return "❌"
	case 4:
		return "⚠️"
	case 5:
		return "🔔"
	case 6:
		return "ℹ️"
	case 7:
		return "🐛"
	default:
		return "❓"
	}
}

type Message struct {
	level   LogLevel
	message string
}

type MessageListener interface {
	Notify(mensagem string)
	GetLogLevel() LogLevel
}

// TODO: Criar uma queue de verdade
var messages = []Message{}
var listeners = []MessageListener{}

var silent = false

func dispatch() {
	if len(listeners) == 0 && !silent {
		fmt.Println("Nenhum listener cadastrado, utilizando console()")
		listeners = append(listeners, NewConsoleListener(InformationalLevel))
	}
	for _, msg := range messages {
		for _, listener := range listeners {
			if msg.level <= listener.GetLogLevel() {
				listener.Notify(fmt.Sprintf("%s  %s", EmojiForLevel(msg.level), msg.message))
			}
		}
	}
	messages = nil
}

func AddMessageListener(listener MessageListener) {
	listeners = append(listeners, listener)
}

// Alertas devem ser enviados ao usuário final
func Alert(mensagem string) {
	messages = append(messages, Message{
		level:   AlertLevel,
		message: mensagem,
	})
}

// Informações devem ser enviadas apenas para o logger
func Info(mensagem string) {
	messages = append(messages, Message{
		level:   InformationalLevel,
		message: mensagem,
	})
	dispatch()
}

func Error(mensagem string) {
	messages = append(messages, Message{
		level:   ErrorLevel,
		message: mensagem,
	})
	dispatch()
}
