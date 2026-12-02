package day2_test

import (
	"os"
	"testing"

	"github.com/idokendo/aoc/cmd/year2026/day2"
	"github.com/stretchr/testify/assert"
)

func TestParts(t *testing.T) {
	tests := []struct {
		want  int
		input string
		fn    func(string) int
	}{
		{
			want:  11,
			input: "test1.txt",
			fn:    day2.Part1,
		},
		{
			want:  30,
			input: "test2.txt",
			fn:    day2.Part1,
		},
		{
			want:  35,
			input: "test3.txt",
			fn:    day2.Part1,
		},
		{
			want:  16,
			input: "test4.txt",
			fn:    day2.Part1,
		},
		{
			want:  32,
			input: "test5.txt",
			fn:    day2.Part2,
		},
		{
			want:  33,
			input: "test6.txt",
			fn:    day2.Part2,
		},
		{
			want:  55,
			input: "test7.txt",
			fn:    day2.Part2,
		},
		{
			want:  103,
			input: "test8.txt",
			fn:    day2.Part2,
		},
	}

	for _, tt := range tests {
		content, err := os.ReadFile(tt.input)
		assert.NoError(t, err)
		got := tt.fn(string(content))
		assert.Equal(t, tt.want, got)
	}
}
