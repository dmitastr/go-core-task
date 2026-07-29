package main

import (
	"fmt"
	"sync"
)

func mergeChannels(channels ...<-chan int) <-chan int {
	chOut := make(chan int)

	var wg sync.WaitGroup
	wg.Add(len(channels))

	for _, channel := range channels {
		go func(ch <-chan int) {
			defer wg.Done()
			for v := range ch {
				chOut <- v
			}
		}(channel)
	}

	go func() {
		wg.Wait()
		close(chOut)
	}()

	return chOut
}

func asChan(nums ...int) <-chan int {
	chOut := make(chan int)
	go func() {
		defer close(chOut)
		for _, num := range nums {
			chOut <- num
		}
	}()

	return chOut
}

func main() {
	a := asChan(0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	b := asChan(10, 11, 12, 13, 14, 15, 16, 17, 18, 19)
	c := asChan(20, 21, 22, 23, 24, 25, 26, 27, 28, 29)
	for v := range mergeChannels(a, b, c) {
		fmt.Println(v)
	}
}
