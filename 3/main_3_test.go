package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringIntMap_AddAndGet(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value int
	}{
		{"positive value", "one", 1},
		{"zero value", "zero", 0},
		{"negative value", "minus", -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newStringIntMap()

			m.Add(tt.key, tt.value)

			got, ok := m.Get(tt.key)
			if !ok {
				t.Fatal("expected key to exist")
			}

			assert.Equal(t, tt.value, got)
		})
	}
}

func TestStringIntMap_Get(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(*StringIntMap)
		key    string
		want   int
		wantOK bool
	}{
		{
			name: "existing key",
			setup: func(m *StringIntMap) {
				m.Add("one", 1)
			},
			key:    "one",
			want:   1,
			wantOK: true,
		},
		{
			name:   "missing key",
			setup:  func(m *StringIntMap) {},
			key:    "missing",
			want:   0,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newStringIntMap()
			tt.setup(m)

			got, ok := m.Get(tt.key)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestStringIntMap_Remove(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*StringIntMap)
		key   string
	}{
		{
			name: "existing key",
			setup: func(m *StringIntMap) {
				m.Add("one", 1)
			},
			key: "one",
		},
		{
			name:  "missing key",
			setup: func(m *StringIntMap) {},
			key:   "missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newStringIntMap()
			tt.setup(m)
			m.Remove(tt.key)

			_, ok := m.Get(tt.key)
			assert.Equal(t, false, ok)
		})
	}
}

func TestStringIntMap_Copy(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*StringIntMap)
	}{
		{
			name:  "empty map",
			setup: func(m *StringIntMap) {},
		},
		{
			name: "filled map",
			setup: func(m *StringIntMap) {
				m.Add("one", 1)
				m.Add("two", 2)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := newStringIntMap()
			tt.setup(original)

			copyMap := original.Copy()

			if copyMap == original {
				t.Fatal("Copy() returned same pointer")
			}

			if !reflect.DeepEqual(original.m, copyMap.m) {
				t.Fatalf("maps are not equal\noriginal=%v\ncopy=%v",
					original.m, copyMap.m)
			}

			// Изменение копии не должно менять оригинал.
			copyMap.Add("new", 100)

			if original.Exists("new") {
				t.Error("changing copy affected original")
			}

			// Изменение оригинала не должно менять копию.
			original.Add("orig", 200)

			if copyMap.Exists("orig") {
				t.Error("changing original affected copy")
			}
		})
	}
}
