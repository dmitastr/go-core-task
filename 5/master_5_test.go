package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceIntersection(t *testing.T) {
	tests := []struct {
		name   string
		a, b   []int
		exists bool
		output []int
	}{
		{
			name:   "intersection exists",
			a:      []int{1, 2, 3},
			b:      []int{1, 2},
			exists: true,
			output: []int{1, 2},
		},
		{
			name:   "intersection does not exist",
			a:      []int{1, 2, 3},
			b:      []int{5, 6},
			exists: false,
			output: []int{},
		},
		{
			name:   "nil first slice",
			a:      []int{},
			b:      []int{5, 6},
			exists: false,
			output: []int{},
		},
		{
			name:   "nil second slice",
			a:      []int{5, 6},
			b:      []int{},
			exists: false,
			output: []int{},
		},
		{
			name:   "nil both",
			a:      []int{},
			b:      []int{},
			exists: false,
			output: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, result := sliceIntersection(tt.a, tt.b)
			assert.Equal(t, tt.exists, ok)
			assert.Equal(t, tt.output, result)
		})
	}
}
