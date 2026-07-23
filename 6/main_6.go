package main

import (
	"fmt"
	"math/rand"
)

func randomGenerator(max, limit int, chOut chan int) {
	defer close(chOut)
	for range limit {
		chOut <- rand.Intn(max)
	}
}

func main() {
	ch := make(chan int)

	go randomGenerator(10, 10, ch)

	for n := range ch {
		fmt.Println("Получено:", n)
	}
}
