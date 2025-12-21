package internal

import "fmt"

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
		return "[EMERG]"
	case 1:
		return "[ALERT]"
	case 2:
		return "[CRIT]"
	case 3:
		return "[ERROR]"
	case 4:
		return "[WARN]"
	case 5:
		return "[NOTICE]"
	case 6:
		return "[INFO]"
	case 7:
		return "[DEBUG]"
	default:
		return "[!]"
	}
}

type Message struct {
	level   LogLevel
	message string
}

type MessageListener interface {
	Notify(mensagem string) error
	GetLogLevel() LogLevel
}

// TODO: Criar uma queue de verdade + utilizar channels
var messages = []Message{}
var listeners = []MessageListener{}

var silent = false

func Dispatch() {
	if len(listeners) == 0 && !silent {
		fmt.Println("Nenhum listener cadastrado, utilizando console()")
		listeners = append(listeners, NewConsoleListener(InformationalLevel))
	}
	for _, msg := range messages {
		for _, listener := range listeners {
			if msg.level <= listener.GetLogLevel() {
				fmsg := fmt.Sprintf("%s %s", EmojiForLevel(msg.level), msg.message)
				err := listener.Notify(fmsg)
				if err != nil {
					fallback("ERROR: Failed to log")
					fallback(fmsg)
				}
			}
		}
	}
	messages = nil
}

func AddMessageListener(listener MessageListener) {
	listeners = append(listeners, listener)
}

// TODO: Use default listener (console)
// Check if message already was logged to terminal/console
func fallback(mensagem string) {
	fmt.Println(mensagem)
}

func Alert(mensagem string) {
	messages = append(messages, Message{
		level:   AlertLevel,
		message: mensagem,
	})
	Dispatch()
}

func InfoNoDispatch(mensagem string) {
	messages = append(messages, Message{
		level:   InformationalLevel,
		message: mensagem,
	})
}

func Info(mensagem string) {
	messages = append(messages, Message{
		level:   InformationalLevel,
		message: mensagem,
	})
	Dispatch()
}

func Error(mensagem string) {
	messages = append(messages, Message{
		level:   ErrorLevel,
		message: mensagem,
	})
	Dispatch()
}
