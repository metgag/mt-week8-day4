package task1

import (
	"fmt"
	"log"
	"sync"
	"time"
)

func Coffee() {
	fmt.Println("mulai membuat kopi")
	time.Sleep(time.Second)

	log.Println("selesai membuat kopi...")
}

func Breakfast() {
	fmt.Println("mulai sarapan")
	time.Sleep(time.Second)

	log.Println("sarapan selesai...")
}

func Bed() {
	fmt.Println("merapikan kasur")
	time.Sleep(2 * time.Second)

	log.Println("selesai merapikan...")
}

func Bath() {
	fmt.Println("mulai mandi")
	time.Sleep(2 * time.Second)

	log.Println("mandi selesai...")
}

func Routine(routines []func(), wg *sync.WaitGroup) {
	defer wg.Done()

	for _, routine := range routines {
		routine()
	}

	log.Println("berangkat kerja...")
}
