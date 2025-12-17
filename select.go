package main

import "time"

func selectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go run(ch1, 1, "one")
	go run(ch2, 2, "two")

	for range 2 {
		select {
		case msg1 := <-ch1:
			println("received: ", msg1)
		case msg2 := <-ch2:
			println("received: ", msg2)
		}
	}

	ch3 := make(chan string, 1)
	go run(ch3, 2, "result 3")

	select {
	case res := <-ch3:
		println(res)
	case <-time.After(2 * time.Second):
		println("timeout")
	}
}

func run(ch chan<- string, t time.Duration, msg string) {
	time.Sleep(t * time.Second)
	ch <- msg
}
