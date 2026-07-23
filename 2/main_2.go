package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

func main() {
	n := 10
	originalSlice := generateSlice(n, 1000)
	evens := sliceExample(originalSlice)
	added := addElements(originalSlice, -1)
	copied := copySlice(originalSlice)

	removed, err := removeElement(originalSlice, n-2)
	if err != nil {
		panic(err)
	}

	originalSlice[0] = -1

	fmt.Println("originalSlice:", originalSlice)
	fmt.Println("evens:", evens)
	fmt.Println("added:", added)
	fmt.Println("copied:", copied)
	fmt.Println("removed:", removed)
}

func generateSlice(n int, limit int) []int {
	if n < 0 {
		return nil
	}
	s := make([]int, n)
	for i := range n {
		s[i] = rand.IntN(limit)
	}

	return s
}

func sliceExample(s []int) []int {
	evens := make([]int, 0)
	for _, v := range s {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	return evens
}

func addElements(s []int, num int) []int {
	s = append(s, num)
	return s
}

func copySlice(s []int) []int {
	c := make([]int, len(s))
	copy(c, s)
	return c
}

func removeElement(s []int, i int) ([]int, error) {
	s = copySlice(s)
	if i < 0 || i >= len(s) {
		return nil, errors.New("element not found")
	}
	s = append(s[:i], s[i+1:]...)
	return s, nil
}
