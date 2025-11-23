package internal

import "fmt"

type MessageQueue struct {
	messages []string
}

func (mq *MessageQueue) Dispatch() {
	for _, msg := range mq.messages {
		fmt.Println("🔔", msg)
	}
	mq.messages = nil
}

func (mq *MessageQueue) Notify(msg string) {
	mq.messages = append(mq.messages, msg)
	mq.Dispatch()
}
