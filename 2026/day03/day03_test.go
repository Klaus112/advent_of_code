package day03

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
)

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{
			Name: "part1/example01",
			Input: `#...#
.....
.....
.....
#...#`,
			Part: part1,
			Want: "1",
		},
		{
			Name: "part1/example02",
			Input: `.#..#
.....
.....
.#..#
.....`,
			Part: part1,
			Want: "1",
		},
		{
			Name: "part1/example03",
			Input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			Part: part1,
			Want: "5",
		},
		{
			Name: "part1/example04",
			Input: `#####
#####
#####
#####
#####`,
			Part: part1,
			Want: "30",
		},
		{
			Name: "part2/example01",
			Input: `.#...
....#
.....
#....
...#.`,
			Part: part2,
			Want: "1",
		},
		{
			Name: "part2/example02",
			Input: `..#..
.....
#...#
.....
..#..`,
			Part: part2,
			Want: "1",
		},
		{
			Name: "part2/example03",
			Input: `....#..
.......
#......
.......
......#
.......
..#....`,
			Part: part2,
			Want: "1",
		},
		{
			Name: "part2/example04",
			Input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			Part: part2,
			Want: "5",
		},
		{
			Name: "part2/example05",
			Input: `#######
#######
#######
#######
#######
#######
#######`,
			Part: part2,
			Want: "196",
		},
	})
}
