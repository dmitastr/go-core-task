package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceDifference(t *testing.T) {
	tests := []struct {
		name       string
		a, b, want []string
	}{
		{
			name: "no intersection",
			a:    []string{"1", "2"},
			want: []string{"1", "2"},
			b:    []string{"3", "4"},
		},
		{
			name: "intersection exist",
			a:    []string{"1", "2"},
			b:    []string{"2", "4"},
			want: []string{"1"},
		},
		{
			name: "zero a",
			a:    []string{},
			b:    []string{"2", "4"},
			want: []string{},
		},
		{
			name: "zero both",
			a:    []string{},
			b:    []string{},
			want: []string{},
		},
		{
			name: "zero b",
			a:    []string{"1", "2"},
			b:    []string{},
			want: []string{"1", "2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sliceDifference(tt.a, tt.b)
			assert.Equal(t, tt.want, got)
		})
	}
}
