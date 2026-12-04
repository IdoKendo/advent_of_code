package day4

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "day4",
	Short: "day4",
	Long:  "day4",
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

func fits(barcode string, k int) bool {
	slots := make([]byte, k)

	for i := 0; i < len(barcode); i++ {
		color := barcode[i]
		if color == '?' {
			continue
		}

		slot := i % k
		if slots[slot] != 0 && slots[slot] != color {
			return false
		}

		slots[slot] = color
	}

	return true
}

func Part1(input string) int {
	barcodes := strings.Split(strings.TrimSpace(input), "\n")
	sum := 0

	for _, barcode := range barcodes {
		for k := 1; k <= len(barcode); k++ {
			if fits(barcode, k) {
				sum += k
				break
			}
		}
	}

	return sum
}

func Part2(input string) int {
	barcode := strings.Join(strings.Fields(input), "")

	for k := 1; k <= len(barcode); k++ {
		if fits(barcode, k) {
			return k
		}
	}

	panic("invalid input")
}
