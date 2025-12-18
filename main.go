package main

import (
	"fmt"
)

func main() {
	// b := [...]int{100, 3: 400, 500}
	// fmt.Println(b)

	// twoD := make([][]int, 3)

	// for i := range 3 {
	// 	innerLen := i + 1
	// 	twoD[i] = make([]int, innerLen)

	// 	for j := range innerLen {
	// 		twoD[i][j] = i + j
	// 	}
	// }

	// fmt.Println("2d: ", twoD)

	// // Map
	// m := make(map[string]int)

	// m["1"] = 1
	// m["2"] = 2

	// if v, ok := m["1"]; ok {
	// 	fmt.Println(v)
	// }

	// const s = "สวัสดี"

	// println("Len:", len(s))

	// for i := 0; i < len(s); i++ {
	// 	fmt.Printf("%x ", s[i])
	// }
	// println()

	// println("Rune count: ", utf8.RuneCountInString(s))

	// for idx, runeValue := range s {
	// 	fmt.Printf("%#U starts at %d\n", runeValue, idx)
	// }

	// println("\nUsing DecodeRuneInString")
	// for i, w := 0, 0; i < len(s); i += w {
	// 	runeValue, width := utf8.DecodeRuneInString(s[i:])
	// 	fmt.Printf("%#U starts at %d\n", runeValue, i)
	// 	w = width

	// 	examineRune(runeValue)
	// }

	// printEndLine()

	// intr()

	// printEndLine()

	// enum()

	// printEndLine()

	// generics()

	// channel()

	// selectExample()

	// ratelimit()

	// atomicExample()

	// mutexExample()

	// statefulGoroutine()

	// sorting()

	// recoverExample()

	// stringFunctions()

	// stringFormating()

	// jsonExample()

	// timeExample()

	// random()

	// numberParsing()

	// urlParsing()

	// readingFiles()

	// writingFiles()

	// lineFilters()

	filePaths()
}

func printEndLine() {
	fmt.Println("-----------------------------")
}

func examineRune(r rune) {
	if r == 't' {
		println("found tee")
	} else if r == 'ส' {
		println("found so sua")
	}
}
