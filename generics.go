package main

import (
	"fmt"
	"iter"
)

type node[T any] struct {
	next *node[T]
	val  T
}

func createNode[T any](val T) *node[T] {
	return &node[T]{
		val: val,
	}
}

type list[T any] struct {
	head, tail *node[T]
}

func NewList[T any]() *list[T] {
	return &list[T]{}
}

func (l *list[T]) Add(val T) {
	newNode := createNode[T](val)

	if l.tail == nil {
		// First element in the list
		l.head = newNode
		l.tail = l.head
	} else {
		l.tail.next = newNode
		l.tail = l.tail.next
	}
}

func (l *list[T]) printElements() {
	for itr := l.head; itr != nil; itr = itr.next {
		fmt.Print(itr.val, " -> ")
	}
}

func (l *list[T]) toSlice() []T {
	var elms []T

	for e := l.head; e != nil; e = e.next {
		elms = append(elms, e.val)
	}

	return elms
}

// comparable
func SliceFind[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if s[i] == v {
			return i
		}
	}

	return -1
}

// Iterators : Go version 1.23+
func (l *list[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {

		for e := l.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

func generics() {
	l := NewList[int]()

	for i := range 10 {
		l.Add(i)
	}

	// l.printElements()

	// We can iterate using range because l.All() returns iter.Seq[T]
	for e := range l.All() {
		fmt.Print(e, "-> ")
	}

	println()
	printEndLine()

	elms := l.toSlice()
	fmt.Println(SliceFind(elms, 3))
}
