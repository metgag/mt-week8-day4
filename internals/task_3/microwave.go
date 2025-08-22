package task3

import (
	"fmt"
	"log"
	"sync"
	"time"
)

func busy(curr string, comrades []string, index int, mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()

	fmt.Printf("%s is using microwave\n", curr)
	for i := index + 1; i < len(comrades); i++ {
		fmt.Printf("%s, ", comrades[i])
	}
	if index < len(comrades)-1 {
		fmt.Println("is waiting...")
	}
	time.Sleep(2 * time.Second)

	log.Printf("%s finished...\n", curr)
	if index < len(comrades)-1 {
		fmt.Println()
	}
}

func Microwave(comrades []string, wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()

	for i, v := range comrades {
		busy(v, comrades, i, mu)
	}
}
