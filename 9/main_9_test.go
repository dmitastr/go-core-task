package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConvertNumber(t *testing.T) {
	tests := []struct {
		name   string
		input  uint8
		output float64
	}{
		{"zero", 0, 0},
		{"positive", 10, 1000},
		{"max", 255, 255 * 255 * 255},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := convertNumber(test.input)
			assert.Equal(t, test.output, got)
		})
	}
}

func TestPipelineEmptyInput(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	close(in)
	go Pipeline(in, out)

	select {
	case v, ok := <-out:
		if ok {
			t.Fatalf("expected out to be closed with no values, got value %v", v)
		}
	case <-time.After(time.Second):
		t.Fatal("out channel did not close in time")
	}
}

func TestPipelineNormalInput(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	go writeNumbers(in, []uint8{1, 2, 3})
	go Pipeline(in, out)

	var count int
	for range out {
		count++
	}
	assert.Equal(t, 3, count)
	select {
	case v, ok := <-out:
		if ok {
			t.Fatalf("expected out to be closed with no values, got value %v", v)
		}
	case <-time.After(time.Second):
		t.Fatal("out channel did not close in time")
	}
}
