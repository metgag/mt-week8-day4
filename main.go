package main

import (
	"fmt"
	"strings"
	"sync"

	task1 "github.com/metgag/mt-empat/internals/task_1"
	task2 "github.com/metgag/mt-empat/internals/task_2"
	task3 "github.com/metgag/mt-empat/internals/task_3"
)

func main() {
	var wg sync.WaitGroup

	var routines []func() = []func(){
		task1.Bath, task1.Coffee, task1.Breakfast, task1.Bed,
	}

	wg.Add(1)
	go task1.Routine(routines, &wg)
	wg.Wait()

	fmt.Printf("%s\n\n", strings.Repeat("=", 64))

	var listMsg []task2.Message = []task2.Message{
		task2.NewMessage("andi", "matikan keran"),
		task2.NewMessage("ibu", "beli kecap"),
		task2.NewMessage("kakak", "servis motor"),
	}
	msgChan := make(chan task2.Message)

	wg.Add(1)

	go task2.Blackboard(msgChan, &wg)

	for _, v := range listMsg {
		task2.SendMessage(msgChan, v)
	}

	close(msgChan)
	wg.Wait()

	fmt.Printf("%s\n\n", strings.Repeat("=", 64))

	var mu sync.Mutex
	var kontrakan []string = []string{
		"andi", "bayu", "cecep", "dani", "erwin",
	}

	wg.Add(1)
	go task3.Microwave(kontrakan, &wg, &mu)

	wg.Wait()
}
