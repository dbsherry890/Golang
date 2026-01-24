package main

import (
	"fmt"
	"time"
)

func f(from string, messages chan<- string) {
	for i := range 8 {
		messages <- fmt.Sprintf("%v : %d", from, i)
	}
	close(messages)
}

func main() {

	messages := make(chan string, 2)

	go f("goroutine", messages)

	for item := range messages {
		fmt.Println(item)
	}

	time.Sleep(time.Second)
	fmt.Println("done")
}
