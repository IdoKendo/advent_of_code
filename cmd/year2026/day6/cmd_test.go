package day6_test

import (
	"os"
	"testing"

	"github.com/idokendo/aoc/cmd/year2026/day6"
	"github.com/stretchr/testify/assert"
)

func TestParts(t *testing.T) {
	tests := []struct {
		want  string
		input string
		light string
		fn    func(string, string) string
	}{
		{
			want:  "6",
			light: "",
			input: "test1.txt",
			fn:    day6.Part1,
		},
		{
			want:  "12,22",
			light: "7",
			input: "test2.txt",
			fn:    day6.Part2,
		},
	}

	for _, tt := range tests {
		content, err := os.ReadFile(tt.input)
		assert.NoError(t, err)
		got := tt.fn(string(content), tt.light)
		assert.Equal(t, tt.want, got)
	}
}
