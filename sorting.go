package main

import (
	"cmp"
	"fmt"
	"slices"
)

func sorting() {
	f := []string{"peach", "banana", "kiwi"}
	f2 := slices.Clone(f)

	// sorting alphabetically
	slices.Sort(f)
	fmt.Println(f)

	// custom sorting logic
	lenComp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(f2, lenComp)
	fmt.Println(f2)
}
