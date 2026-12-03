package day3

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day3",
	Short: "day3",
	Long:  "day3",
	Run: func(cmd *cobra.Command, args []string) {
		execute(cmd.Parent().Name(), cmd.Name())
	},
}

func execute(parent, command string) {
	content, err := os.ReadFile(fmt.Sprintf("cmd/year%s/%s/input1.txt", parent, command))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result := Part1(string(content))
	fmt.Println("Part 1 result: ", result)

	content, err = os.ReadFile(fmt.Sprintf("cmd/year%s/%s/input2.txt", parent, command))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result = Part2(string(content))
	fmt.Println("Part 2 result: ", result)
}

func newGrid(input string) [][]string {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	h := len(lines)
	w := len(lines[0])
	grid := make([][]string, h)

	for i := range h {
		grid[i] = make([]string, w)
		for j := range w {
			grid[i][j] = string(lines[i][j])
		}
	}

	return grid
}

func countSquares(grid [][]string, allowRotation bool) int {
	squares := 0

	for y := range len(grid) {
		for x := range len(grid[0]) {
			for d := 1; d < len(grid[0])-x && d < len(grid)-y; d++ {
				orientations := 1
				if allowRotation {
					orientations = d
				}

				for k := range orientations {
					top := grid[y][x+k]
					right := grid[y+k][x+d]
					bottom := grid[y+d][x+d-k]
					left := grid[y+d-k][x]

					if top == "#" && right == "#" && bottom == "#" && left == "#" {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func Part1(input string) int {
	grid := newGrid(input)

	return countSquares(grid, false)
}

func Part2(input string) int {
	grid := newGrid(input)

	return countSquares(grid, true)
}
