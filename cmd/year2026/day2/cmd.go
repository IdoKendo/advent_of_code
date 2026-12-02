package day2

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day2",
	Short: "day2",
	Long:  "day2",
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

var waypoints = []string{"r", "o", "y", "g", "b", "v"}

func countSteps(instructions []string) int {
	pos := 0
	steps := 0
	for _, instruction := range instructions {
		pos++
		if pos >= len(waypoints) {
			pos = 0
		}
		steps++
		for waypoints[pos] != instruction {
			pos++
			if pos >= len(waypoints) {
				pos = 0
			}
			steps++
		}
	}

	return steps
}

func Part1(input string) int {
	instructions := strings.Split(strings.TrimSpace(input), "")
	return countSteps(instructions)
}

func Part2(input string) int {
	instructions := strings.Split(strings.TrimSpace(input), "")

	rank := make(map[string]int, len(waypoints))
	for i, waypoint := range waypoints {
		rank[waypoint] = (len(waypoints) - i) % len(waypoints)
	}

	slices.SortFunc(instructions, func(a, b string) int {
		return rank[a] - rank[b]
	})

	return countSteps(instructions)
}
