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
		{Name: "part2/example01", Input: "rybryb", Part: part2, Want: "32"},
		{Name: "part2/example02", Input: "groovyyoyo", Part: part2, Want: "55"},
		{Name: "part2/example03", Input: "roygbvroygbvroygbv", Part: part2, Want: "103"},
	})
}
