package day05

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
)

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{Name: "part1/example", Input: "[9] [*9] [/2] [1->9] [oct] [bksp]", Part: part1, Want: "4268"},
		{Name: "part2/example", Input: "[9] [*9] [/2] [1->9] [oct] [bksp]", Part: part2, Want: "35332647"},
	})
}
