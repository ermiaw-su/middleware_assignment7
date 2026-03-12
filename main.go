package main

import (
	"fmt"
	"sync"
	"time"
)

var tickets = 1
var wg sync.WaitGroup

func buyTicket(name string) {
	defer wg.Done()

	if tickets > 0 {
		fmt.Println(name, "is trying to buy the ticket")

		time.Sleep(100 * time.Millisecond)

		tickets = tickets - 1
		fmt.Println(name, "successfully bought the ticket")
	} else {
		fmt.Println(name, "failed to buy ticket")
	}
}

func main() {

	names := []string{"Nopan", "Fabio", "Lilo"}

	for _, name := range names {
		wg.Add(1)
		go buyTicket(name)
	}

	wg.Wait()

	fmt.Println("Tickets left:", tickets)
}