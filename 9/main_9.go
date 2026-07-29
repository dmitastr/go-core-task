package main

import (
	"fmt"
	"math"
)

func writeNumbers(chanIn chan<- uint8, numbers []uint8) {
	defer close(chanIn)
	for _, n := range numbers {
		chanIn <- n
	}
}

func convertNumber(num uint8) float64 {
	return math.Pow(float64(num), 3)
}

func Pipeline(chanIn chan uint8, chanOut chan float64) {
	defer close(chanOut)
	for val := range chanIn {
		chanOut <- convertNumber(val)
	}
}

func main() {
	chanIn := make(chan uint8)
	chanOut := make(chan float64)

	nums := make([]uint8, 10)
	for i := range nums {
		nums[i] = uint8(i)
	}

	go Pipeline(chanIn, chanOut)
	go writeNumbers(chanIn, nums)

	for value := range chanOut {
		fmt.Println(value)
	}
}
