package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateSlice(t *testing.T) {
	limit := 100
	tests := []struct {
		name        string
		n           int
		expectedLen int
	}{
		{
			name:        "positive",
			n:           10,
			expectedLen: 10,
		},
		{
			name:        "zero",
			n:           0,
			expectedLen: 0,
		},
		{
			name:        "negative",
			n:           -10,
			expectedLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := generateSlice(tt.n, limit)
			assert.Equal(t, tt.expectedLen, len(s))
		})
	}
}

func TestGenerateSlice_Unique(t *testing.T) {
	var notEqual int

	limit := 1000
	n := 100

	s1 := generateSlice(n, limit)
	s2 := generateSlice(n, limit)

	for i := range n {
		if s1[i] != s2[i] {
			notEqual++
		}
	}

	assert.Greater(t, notEqual, 0)
}

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "even exist",
			input:    []int{10, 11},
			expected: []int{10},
		},
		{
			name:     "no even",
			input:    []int{9, 11},
			expected: []int{},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sliceExample(tt.input)
			assert.Equal(t, tt.expected, s)
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		n     int
	}{
		{
			name:  "success",
			input: []int{1},
			n:     10,
		},
		{
			name:  "empty slice",
			input: []int{},
			n:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := addElements(tt.input, tt.n)
			assert.Equal(t, len(tt.input)+1, len(s))
			assert.Equal(t, tt.n, s[len(s)-1])

			if len(tt.input) > 0 {
				tt.input[0] = -1
				assert.NotEqual(t, tt.input[0], s[0])
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name  string
		input []int
	}{
		{
			name:  "success",
			input: []int{1, 2},
		},
		{
			name:  "empty slice",
			input: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := copySlice(tt.input)
			assert.Equal(t, len(tt.input), len(s))
			assert.Equal(t, tt.input, s)

			if len(tt.input) > 0 {
				tt.input[0] = -1
				assert.NotEqual(t, tt.input[0], s[0])
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name    string
		input   []int
		i       int
		want    []int
		wantErr bool
	}{
		{
			name:    "success",
			input:   []int{1, 2},
			i:       1,
			want:    []int{1},
			wantErr: false,
		},
		{
			name:    "empty slice",
			input:   []int{},
			i:       1,
			wantErr: true,
		},
		{
			name:    "ivalid index",
			input:   []int{},
			i:       -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := removeElement(tt.input, tt.i)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.input), len(s)+1)
				tt.input[0] = -1
				assert.NotEqual(t, tt.input[0], s[0])
			}
		})
	}
}
