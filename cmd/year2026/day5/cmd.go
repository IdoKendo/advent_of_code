package day5

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day5",
	Short: "day5",
	Long:  "day5",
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

func sumReachable(input string, maxClicks int) int {
	line := strings.Split(strings.Split(strings.TrimSpace(input), "\n")[0], " ")
	buttons := make([]func(int) int, len(line))
	stripBrackets := strings.NewReplacer("[", "", "]", "")

	for i, text := range line {
		instruction := stripBrackets.Replace(text)
		if instruction == "oct" {
			buttons[i] = func(input int) int {
				decimal := int64(input)
				octal := strconv.FormatInt(decimal, 8)
				if len(octal) > 4 {
					return input
				}
				out, _ := strconv.Atoi(octal)

				return out
			}
		} else if instruction == "bksp" {
			buttons[i] = func(input int) int {
				if input < 10 {
					return 0
				}

				inputStr := strconv.Itoa(input)
				out, _ := strconv.Atoi(inputStr[:len(inputStr)-1])

				return out
			}
		} else if after, ok := strings.CutPrefix(instruction, "*"); ok {
			v, _ := strconv.Atoi(after)
			buttons[i] = func(input int) int {
				out := input * v
				if out > 9999 {
					return input
				}

				return out
			}
		} else if after, ok := strings.CutPrefix(instruction, "/"); ok {
			v, _ := strconv.Atoi(after)
			buttons[i] = func(input int) int {
				return input / v
			}
		} else if strings.Contains(instruction, ">") {
			values := strings.Split(instruction, "->")
			buttons[i] = func(input int) int {
				inputStr := strconv.Itoa(input)
				out, _ := strconv.Atoi(strings.ReplaceAll(inputStr, values[0], values[1]))

				return out
			}
		} else {
			v, _ := strconv.Atoi(instruction)
			buttons[i] = func(input int) int {
				if input == 0 {
					return v
				} else if input > 999 {
					return input
				}

				inputStr := strconv.Itoa(input)
				outStr := inputStr + instruction
				out, _ := strconv.Atoi(outStr)

				return out
			}
		}
	}

	sum := 0
	seen := map[int]bool{0: true}
	frontier := []int{0}

	for range maxClicks {
		if len(frontier) == 0 {
			break
		}
		var nextFrontier []int

		for _, value := range frontier {
			for _, press := range buttons {
				next := press(value)
				if seen[next] {
					continue
				}

				seen[next] = true
				sum += next
				nextFrontier = append(nextFrontier, next)
			}
		}

		frontier = nextFrontier
	}

	return sum
}

func Part1(input string) int {
	return sumReachable(input, 3)
}

func Part2(input string) int {
	return sumReachable(input, math.MaxInt)
}
