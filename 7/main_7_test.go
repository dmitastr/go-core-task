package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsChan(t *testing.T) {
	tests := []struct {
		name  string
		input []int
	}{
		{"nonempty input", []int{1, 2, 3}},
		{"empty input", []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := asChan(tt.input...)
			var count int
			for range ch {
				count++
			}
			assert.Equal(t, count, len(tt.input))
		})
	}
}

func TestMergeChannels(t *testing.T) {
	tests := []struct {
		name        string
		input       [][]int
		expectedLen int
	}{
		{"one chan", [][]int{{1, 2, 3}}, 3},
		{"many channels", [][]int{{1, 2, 3}, {1, 2, 3}}, 6},
		{"zero channels", [][]int{{}}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chans := make([]<-chan int, len(tt.input))
			for i := range chans {
				chans[i] = asChan(tt.input[i]...)
			}
			ch := mergeChannels(chans...)
			var count int
			for range ch {
				count++
			}
			assert.Equal(t, count, tt.expectedLen)
		})
	}
}
