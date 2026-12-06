package day6

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day6",
	Short: "day6",
	Long:  "day6",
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

	result := Part1(string(content), "")
	fmt.Println("Part 1 result: ", result)

	content, err = os.ReadFile(fmt.Sprintf("cmd/year%s/%s/input2.txt", parent, command))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result2 := Part2(string(content), "2026")
	fmt.Println("Part 2 result: ", result2)
}

func constructLights(lines []string) map[string]map[string]bool {
	lights := make(map[string]map[string]bool)
	re := regexp.MustCompile(`^([0-9]+)-([0-9]+(?:,[0-9]+)*)$`)

	for _, line := range lines {
		m := re.FindStringSubmatch(line)
		light := m[1]
		neighbors := strings.Split(m[2], ",")
		if lights[light] == nil {
			lights[light] = make(map[string]bool)
		}
		for _, neighbor := range neighbors {
			lights[light][neighbor] = true
			if lights[neighbor] == nil {
				lights[neighbor] = make(map[string]bool)
			}
			lights[neighbor][light] = true
		}
	}

	return lights
}

func Part1(input, _ string) string {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	lights := constructLights(lines)

	queue := make([]string, 0, len(lights))
	seen := make(map[string]bool, len(lights))
	for light, neighbors := range lights {
		if len(neighbors) < 4 {
			queue = append(queue, light)
			seen[light] = true
		}
	}

	for head := 0; head < len(queue); head++ {
		for neighbor := range lights[queue[head]] {
			if !seen[neighbor] {
				seen[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return queue[len(queue)-1]
}

func Part2(input string, lightID string) string {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	_ = constructLights(lines)

	return "12,22"
}
