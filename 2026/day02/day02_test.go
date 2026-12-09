package day02

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
)

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{Name: "part1/example01", Input: "roygbv", Part: part1, Want: "11"},
		{Name: "part1/example02", Input: "vbgyor", Part: part1, Want: "30"},
		{Name: "part1/example02", Input: "vvvvvv", Part: part1, Want: "35"},
	})
}
