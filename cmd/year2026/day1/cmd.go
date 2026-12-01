package day1

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day1",
	Short: "day1",
	Long:  "day1",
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

func rankItems(lines []string) []string {
	occurrences := make(map[string]int)
	for _, line := range lines {
		occurrences[line] += 1
	}

	items := make([]string, 0, len(occurrences))
	for occurrence := range occurrences {
		items = append(items, occurrence)
	}
	slices.SortFunc(items, func(a, b string) int {
		return occurrences[b] - occurrences[a]
	})

	return items
}

func Part1(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	items := rankItems(lines)
	total := 1
	for _, item := range items[:3] {
		value, _ := strconv.Atoi(item)
		total *= value
	}

	return total
}

func Part2(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	items := rankItems(lines)
	total := 1
	for _, item := range items[len(items)-3:] {
		value, _ := strconv.Atoi(item)
		total *= value
	}

	return total
}
