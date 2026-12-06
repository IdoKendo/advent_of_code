package year2026

import (
	"fmt"
	"os"

	"github.com/idokendo/aoc/cmd/year2026/day1"
	"github.com/idokendo/aoc/cmd/year2026/day2"
	"github.com/idokendo/aoc/cmd/year2026/day3"
	"github.com/idokendo/aoc/cmd/year2026/day4"
	"github.com/idokendo/aoc/cmd/year2026/day5"
	"github.com/idokendo/aoc/cmd/year2026/day6"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "2026",
	Short: "2026",
	Long:  "2026",
}

func execute() {
	if err := Cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	Cmd.AddCommand(day1.Cmd)
	Cmd.AddCommand(day2.Cmd)
	Cmd.AddCommand(day3.Cmd)
	Cmd.AddCommand(day4.Cmd)
	Cmd.AddCommand(day5.Cmd)
	Cmd.AddCommand(day6.Cmd)
}
