package main

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrintType(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{
			name:  "int",
			value: 42,
			want:  "int",
		},
		{
			name:  "string",
			value: "hello",
			want:  "string",
		},
		{
			name:  "bool",
			value: true,
			want:  "bool",
		},
		{
			name:  "slice",
			value: []int{1, 2},
			want:  "[]int",
		},
		{
			name:  "nil",
			value: nil,
			want:  "<nil>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := printType(tt.value)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestIntToString(t *testing.T) {
	tests := []struct {
		name  string
		value int
		want  string
	}{
		{
			name:  "decimal",
			value: 1,
			want:  "1",
		},
		{
			name:  "octal",
			value: 010,
			want:  "8",
		},
		{
			name:  "hex",
			value: 0x10,
			want:  "16",
		},
		{
			name:  "binary",
			value: 0b10,
			want:  "2",
		},
		{
			name:  "negative",
			value: -1,
			want:  "-1",
		},
		{
			name:  "zero",
			value: 0,
			want:  "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intToString(tt.value)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestFloatToString(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{
			name:  "positive",
			value: 1.1,
			want:  "1.1",
		},
		{
			name:  "negative",
			value: -1.5,
			want:  "-1.5",
		},
		{
			name:  "zero",
			value: 0,
			want:  "0",
		},
		{
			name:  "decimal",
			value: 1.0,
			want:  "1",
		},
		{
			name:  "small",
			value: 0.000001,
			want:  strconv.FormatFloat(0.000001, 'g', -1, 64),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := floatToString(tt.value)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestBoolToString(t *testing.T) {
	tests := []struct {
		name string
		val  bool
		want string
	}{
		{"true", true, "true"},
		{"false", false, "false"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := boolToString(tt.val)
			if got != tt.want {
				t.Errorf("boolToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestComplexToString(t *testing.T) {
	tests := []struct {
		name string
		num  complex64
		want string
	}{
		{
			name: "positive",
			num:  complex(1, 2),
			want: strconv.FormatComplex(complex128(complex(1, 2)), 'g', -1, 64),
		},
		{
			name: "negative",
			num:  complex(-3, -4),
			want: strconv.FormatComplex(complex128(complex(-3, -4)), 'g', -1, 64),
		},
		{
			name: "zero",
			num:  0,
			want: "(0+0i)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := complexToString(tt.num)
			if got != tt.want {
				t.Errorf("complexToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestJoinStrings(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "multiple",
			args: []string{"hello", "world"},
			want: "hello world",
		},
		{
			name: "single",
			args: []string{"hello"},
			want: "hello",
		},
		{
			name: "empty",
			args: []string{},
			want: "",
		},
		{
			name: "contains empty",
			args: []string{"hello", "", "world"},
			want: "hello  world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := joinStrings(tt.args...)
			if got != tt.want {
				t.Errorf("joinStrings() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStrToRunes(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want []rune
	}{
		{
			name: "ascii",
			str:  "hello",
			want: []rune{'h', 'e', 'l', 'l', 'o'},
		},
		{
			name: "unicode",
			str:  "Привет",
			want: []rune{'П', 'р', 'и', 'в', 'е', 'т'},
		},
		{
			name: "emoji",
			str:  "🙂",
			want: []rune{'🙂'},
		},
		{
			name: "empty",
			str:  "",
			want: []rune{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strToRunes(tt.str)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("strToRunes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHash(t *testing.T) {
	tests := []struct {
		name  string
		runes []rune
		salt  string
	}{
		{
			name:  "ascii",
			runes: []rune("hello"),
			salt:  "salt",
		},
		{
			name:  "unicode",
			runes: []rune("Привет"),
			salt:  "секрет",
		},
		{
			name:  "empty",
			runes: []rune{},
			salt:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := sha256.New()
			h.Write([]byte(string(tt.runes) + tt.salt))
			want := hex.EncodeToString(h.Sum(nil))

			got := hash(tt.runes, tt.salt)

			if got != want {
				t.Errorf("hash() = %q, want %q", got, want)
			}

			if len(got) != sha256.Size*2 {
				t.Errorf("hash length = %d, want %d", len(got), sha256.Size*2)
			}
		})
	}
}
