package day01

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
)

var testInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{Name: "part1/example", Input: testInput, Part: part1, Want: "186276"},
		{Name: "part2/example", Input: testInput, Part: part2, Want: "193050"},
	})
}
