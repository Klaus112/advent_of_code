package day06

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
)

const testInput = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{Name: "part1/example", Input: testInput, Part: part1, Want: "6"},
		{Name: "part2/example", Input: "[9] [*9] [/2] [1->9] [oct] [bksp]", Part: part2, Want: "35332647"},
	})
}
