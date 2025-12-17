package main

import "fmt"

func mayPanic() {
	panic("a problem occured")
}

func recoverExample() {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	mayPanic()
	fmt.Println("After mayPanic()")
}
