package day3_test

import (
	"os"
	"testing"

	"github.com/idokendo/aoc/cmd/year2026/day3"
	"github.com/stretchr/testify/assert"
)

func TestParts(t *testing.T) {
	tests := []struct {
		want  int
		input string
		fn    func(string) int
	}{
		{
			want:  1,
			input: "test01.txt",
			fn:    day3.Part1,
		},
		{
			want:  1,
			input: "test02.txt",
			fn:    day3.Part1,
		},
		{
			want:  1,
			input: "test03.txt",
			fn:    day3.Part1,
		},
		{
			want:  1,
			input: "test04.txt",
			fn:    day3.Part1,
		},
		{
			want:  2,
			input: "test05.txt",
			fn:    day3.Part1,
		},
		{
			want:  2,
			input: "test06.txt",
			fn:    day3.Part1,
		},
		{
			want:  2,
			input: "test07.txt",
			fn:    day3.Part1,
		},
		{
			want:  2,
			input: "test08.txt",
			fn:    day3.Part1,
		},
		{
			want:  5,
			input: "test09.txt",
			fn:    day3.Part1,
		},
		{
			want:  30,
			input: "test10.txt",
			fn:    day3.Part1,
		},
		{
			want:  1,
			input: "test11.txt",
			fn:    day3.Part2,
		},
		{
			want:  1,
			input: "test12.txt",
			fn:    day3.Part2,
		},
		{
			want:  1,
			input: "test13.txt",
			fn:    day3.Part2,
		},
		{
			want:  1,
			input: "test14.txt",
			fn:    day3.Part2,
		},
		{
			want:  6,
			input: "test15.txt",
			fn:    day3.Part2,
		},
		{
			want:  6,
			input: "test16.txt",
			fn:    day3.Part2,
		},
		{
			want:  5,
			input: "test17.txt",
			fn:    day3.Part2,
		},
		{
			want:  196,
			input: "test18.txt",
			fn:    day3.Part2,
		},
	}

	for _, tt := range tests {
		content, err := os.ReadFile(tt.input)
		assert.NoError(t, err)
		got := tt.fn(string(content))
		assert.Equal(t, tt.want, got)
	}
}
