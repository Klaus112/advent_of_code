package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/klaus112/advent_of_code/2026/day01"
	"github.com/klaus112/advent_of_code/aoc"
)

var solutions = []aoc.Solution{
	day01.Solution,
}

func main() {
	day := "2026/01"
	solution, ok := get(day)
	if !ok {
		panic(fmt.Errorf("no solution for day %s'", day))
	}

	fileName := aoc.InputPath(day)
	f, err := os.Open(fileName)
	if err != nil {
		panic(fmt.Errorf("could not open file %s: %w", fileName, err))
	}
	defer f.Close()

	var res string

	part := 1
	switch part {
	case 1:
		res, err = solution.Part1(f)
	case 2:
		res, err = solution.Part2(f)
	default:
		panic(errors.New("There are only two parts for advent of code"))
	}

	if err != nil {
		panic(fmt.Errorf("failed to compute solution: %w", err))
	}

	fmt.Printf("The solution is: %s\n", res)
}

func get(key string) (aoc.Solution, bool) {
	for _, s := range solutions {
		if key == s.Key() {
			return s, true
		}
	}

	return aoc.Solution{}, false
}
