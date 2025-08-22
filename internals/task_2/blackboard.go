package task2

import (
	"fmt"
	"sync"
)

type Message struct {
	Person  string
	Message string
}

func NewMessage(person, msg string) Message {
	return Message{Person: person, Message: msg}
}

func SendMessage(channel chan Message, m Message) {
	// time.Sleep(500 * time.Millisecond)
	channel <- m
}

func Blackboard(channel chan Message, wg *sync.WaitGroup) {
	defer wg.Done()

	for m := range channel {
		fmt.Printf("pesan dari %s, %s\n", m.Person, m.Message)
	}
}
