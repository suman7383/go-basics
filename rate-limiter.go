package main

import (
	"fmt"
	"time"
)

// Bursty rate-limiter
// Allows for 3 short bursts of requests.
func ratelimit() {
	burstyLimiter := make(chan time.Time, 3)

	for range 3 {
		burstyLimiter <- time.Now()
	}

	go func() {
		for t := range time.Tick(200 * time.Millisecond) {
			burstyLimiter <- t
		}
	}()

	requests := make(chan int, 5)
	for i := range 5 {
		requests <- i
	}
	close(requests)

	for req := range requests {
		<-burstyLimiter
		fmt.Println("request", req, time.Now())
	}

}
