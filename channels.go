package main

import (
	"fmt"
)

// Channels are the pipes that connect concurrent goroutines.
// We can send values into channles from one goroutine and receive those
// values into another goroutine.

func channel() {
	// unbuffered channel -> By default they are unbuffered
	ch := make(chan string)

	go func() { ch <- "ping" }()

	msg := <-ch
	fmt.Printf("Received message %s", msg)
	println()

	// Buffered channel
	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	go ping(pings, "passed message")
	go pong(pings, pongs)
	println(<-pongs)

}

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}
